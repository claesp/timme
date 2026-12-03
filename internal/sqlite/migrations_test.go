//go:build integration

package sqlite

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/pressly/goose/v3"

	"timme/internal/app"
	"timme/internal/domain"
)

func legacyDatabase(t *testing.T) (*sql.DB, string, fstest.MapFS) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	initial, err := migrations.ReadFile("migrations/00001_initial.sql")
	if err != nil {
		t.Fatal(err)
	}
	baseline := fstest.MapFS{"00001_initial.sql": {Data: initial}}
	provider, err := goose.NewProvider(
		goose.DialectSQLite3,
		db,
		baseline,
		goose.WithDisableGlobalRegistry(true),
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(t.Context()); err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(t.Context(), `
		INSERT INTO customer(id, name, reference_id) VALUES(1, 'Acme', 'C001');
		INSERT INTO project(id, customer_id, name, reference_id) VALUES(2, 1, 'Work', 'P001');
		INSERT INTO entry(id, username, project_id, date, start, end, comment, revision)
		VALUES(10, 'alice', 2, '2026-12-03', '08:00', '09:00', 'Alice record', 4),
		      (11, 'bob', 2, '2026-12-03', '08:00', '10:00', 'Bob record', 2);
		INSERT INTO defaults(username, project_id, start, end, comment)
		VALUES('alice', 2, '09:00', '17:00', 'Alice defaults');
		INSERT INTO user_profile(username, reference_id, time_interval)
		VALUES('alice', 'A001', 30), ('bob', 'B001', 0);`)
	if err != nil {
		t.Fatal(err)
	}
	return db, path, baseline
}

func TestMigrationPreservesExistingRecords(t *testing.T) {
	t.Parallel()
	db, path, _ := legacyDatabase(t)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	alice, bob := app.New(store, "alice"), app.New(store, "bob")
	customers, err := alice.Customers(t.Context())
	if err != nil || len(customers) != 1 || customers[0] != (domain.Customer{ID: 1, Name: "Acme", ReferenceID: "C001"}) {
		t.Fatalf("customer changed during migration: %+v %v", customers, err)
	}
	projects, err := bob.Projects(t.Context())
	wantProject := domain.Project{ID: 2, CustomerID: 1, CustomerName: "Acme", Name: "Work", ReferenceID: "P001"}
	if err != nil || len(projects) != 1 || projects[0] != wantProject {
		t.Fatalf("existing project must gain an empty contact: %+v %v", projects, err)
	}
	month := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name     string
		service  *app.Service
		id       int64
		revision int64
		end      string
		comment  string
	}{
		{name: "alice", service: alice, id: 10, revision: 4, end: "09:00", comment: "Alice record"},
		{name: "bob", service: bob, id: 11, revision: 2, end: "10:00", comment: "Bob record"},
	} {
		t.Run(test.name, func(t *testing.T) {
			entries, err := test.service.Entries(t.Context(), month)
			want := domain.Entry{
				ID: test.id, ProjectID: 2, Date: "2026-12-03", Start: "08:00",
				End: test.end, Comment: test.comment, Revision: test.revision,
			}
			if err != nil || len(entries) != 1 || entries[0] != want {
				t.Fatalf("entries must retain identity, revision, and ownership: %+v %v", entries, err)
			}
		})
	}
	defaults, err := alice.Defaults(t.Context())
	if err != nil || defaults != (domain.Defaults{ProjectID: 2, Start: "09:00", End: "17:00", Comment: "Alice defaults"}) {
		t.Fatalf("defaults changed during migration: %+v %v", defaults, err)
	}
	profile, err := alice.Profile(t.Context())
	if err != nil || profile != (domain.UserProfile{ID: "A001", TimeInterval: 30}) {
		t.Fatalf("profile changed during migration: %+v %v", profile, err)
	}
	project := projects[0]
	project.Contact = "Casey <casey@example.org>"
	if err := bob.UpdateProject(t.Context(), project); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	store = reopened
	projects, err = app.New(store, "alice").Projects(t.Context())
	if err != nil || len(projects) != 1 || projects[0].Contact != project.Contact {
		t.Fatalf("contact must persist and remain shared after reopening: %+v %v", projects, err)
	}
	var applied int
	err = store.db.QueryRowContext(t.Context(), "SELECT count(*) FROM goose_db_version WHERE version_id=2").Scan(&applied)
	if err != nil || applied != 1 {
		t.Fatalf("migration must apply exactly once: %d %v", applied, err)
	}
}

func TestFailedMigrationRollsBackAndCanRetry(t *testing.T) {
	t.Parallel()
	db, _, baseline := legacyDatabase(t)
	baseline["00002_project_contact.sql"] = &fstest.MapFile{Data: []byte(`-- +goose Up
ALTER TABLE project ADD COLUMN contact TEXT NOT NULL DEFAULT '';
PRAGMA user_version=3;
UPDATE entry SET comment='must roll back';
INSERT INTO missing_table VALUES(1);
-- +goose Down
ALTER TABLE project DROP COLUMN contact;
`)}
	if err := migrate(t.Context(), db, baseline); err == nil {
		t.Fatal("an invalid migration must fail")
	}
	var contactColumns, revision, version, records int
	queries := []struct {
		query string
		value *int
		want  int
	}{
		{query: "SELECT count(*) FROM pragma_table_info('project') WHERE name='contact'", value: &contactColumns, want: 0},
		{query: "PRAGMA user_version", value: &revision, want: 2},
		{query: "SELECT max(version_id) FROM goose_db_version", value: &version, want: 1},
		{query: "SELECT count(*) FROM entry", value: &records, want: 2},
	}
	for _, query := range queries {
		if err := db.QueryRowContext(t.Context(), query.query).Scan(query.value); err != nil || *query.value != query.want {
			t.Fatalf("failed migration must roll back %q: %d %v", query.query, *query.value, err)
		}
	}
	var changed int
	err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM entry WHERE comment='must roll back'").Scan(&changed)
	if err != nil || changed != 0 {
		t.Fatalf("failed migration must roll back data writes: %d %v", changed, err)
	}
	contact, err := migrations.ReadFile("migrations/00002_project_contact.sql")
	if err != nil {
		t.Fatal(err)
	}
	baseline["00002_project_contact.sql"] = &fstest.MapFile{Data: contact}
	if err := migrate(t.Context(), db, baseline); err != nil {
		t.Fatalf("a corrected migration must retry successfully: %v", err)
	}
}

func TestUnsupportedMigrationHistoryIsRejectedWithoutWrites(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ name, change string }{
		{name: "newer migration", change: "INSERT INTO goose_db_version(version_id, is_applied) VALUES(999, 1)"},
		{name: "missing earlier migration", change: `DELETE FROM goose_db_version WHERE version_id=1;
			INSERT INTO goose_db_version(version_id,is_applied) VALUES(2,1); PRAGMA user_version=3`},
		{name: "unknown marker", change: "PRAGMA user_version=99"},
		{name: "inconsistent marker", change: "PRAGMA user_version=3"},
		{name: "missing history", change: "DROP TABLE goose_db_version"},
	} {
		t.Run(test.name, func(t *testing.T) {
			db, path, _ := legacyDatabase(t)
			if _, err := db.ExecContext(t.Context(), test.change); err != nil {
				t.Fatal(err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			store, err := Open(t.Context(), path)
			if store != nil {
				if err := store.Close(); err != nil {
					t.Error(err)
				}
			}
			if !errors.Is(err, ErrIncompatibleSchema) {
				t.Fatalf("unsupported schema must fail before migration: %v", err)
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatalf("rejected database must remain byte-for-byte unchanged: %v", err)
			}
		})
	}
}

func TestNewMigrationFileExtendsTheUpgradePath(t *testing.T) {
	t.Parallel()
	db, _, files := legacyDatabase(t)
	contact, err := migrations.ReadFile("migrations/00002_project_contact.sql")
	if err != nil {
		t.Fatal(err)
	}
	files["00002_project_contact.sql"] = &fstest.MapFile{Data: contact}
	if err := migrate(t.Context(), db, files); err != nil {
		t.Fatal(err)
	}
	files["00003_test.sql"] = &fstest.MapFile{Data: []byte(`-- +goose Up
ALTER TABLE project ADD COLUMN test_marker TEXT NOT NULL DEFAULT 'upgraded';
-- +goose Down
ALTER TABLE project DROP COLUMN test_marker;
`)}
	for range 2 {
		if err := migrate(t.Context(), db, files); err != nil {
			t.Fatalf("a new numbered file must extend the migration path: %v", err)
		}
	}
	var marker string
	err = db.QueryRowContext(t.Context(), "SELECT test_marker FROM project WHERE id=2").Scan(&marker)
	if err != nil || marker != "upgraded" {
		t.Fatalf("the added migration must apply to existing records: %q %v", marker, err)
	}
	if err := initialize(t.Context(), db); !errors.Is(err, ErrIncompatibleSchema) {
		t.Fatalf("a binary without the new migration must reject that database: %v", err)
	}
}
