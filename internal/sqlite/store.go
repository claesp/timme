// Package sqlite stores shared catalogs and private user records in SQLite.
package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pressly/goose/v3"
	driver "modernc.org/sqlite"

	"timme/internal/app"
	"timme/internal/domain"
)

//go:embed migrations/*.sql
var migrations embed.FS

const developmentSchemaVersion = 1

// ErrIncompatibleSchema marks a development database that requires recreation.
var ErrIncompatibleSchema = errors.New("database schema is incompatible with this development version: remove the database file and restart to create an empty database")

type Store struct{ db *sql.DB }

var _ app.Repository = (*Store)(nil)

// Open creates a private database file and applies embedded migrations before returning.
func Open(ctx context.Context, path string) (*Store, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("database path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absolute), 0700); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	f, err := os.OpenFile(absolute, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, fmt.Errorf("create database file: %w", err)
	}
	if err := f.Close(); err != nil {
		return nil, fmt.Errorf("close database file: %w", err)
	}
	u := url.URL{Scheme: "file", Path: absolute}
	q := u.Query()
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "busy_timeout(5000)")
	u.RawQuery = q.Encode()
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(5 * time.Minute)
	if err := initialize(ctx, db); err != nil {
		return nil, errors.Join(fmt.Errorf("initialize database %s: %w", absolute, err), db.Close())
	}
	return &Store{db: db}, nil
}

func initialize(ctx context.Context, db *sql.DB) error {
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	if err := checkDevelopmentSchema(ctx, db); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, "PRAGMA journal_mode=WAL"); err != nil {
		return fmt.Errorf("enable wal: %w", err)
	}
	migrationFS, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrationFS)
	if err != nil {
		return fmt.Errorf("prepare migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	return nil
}

func checkDevelopmentSchema(ctx context.Context, db *sql.DB) error {
	var revision int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&revision); err != nil {
		return translate(err)
	}
	var exists bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sqlite_schema
		WHERE type='table' AND name IN ('customer', 'project', 'entry', 'defaults', 'goose_db_version'))`).Scan(&exists); err != nil {
		return translate(err)
	}
	if (exists && revision != developmentSchemaVersion) || (!exists && revision != 0) {
		return ErrIncompatibleSchema
	}
	return nil
}

// Close releases the database pool after all sessions stop.
func (s *Store) Close() error { return s.db.Close() }

func translate(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	var e *driver.Error
	if errors.As(err, &e) {
		switch e.Code() {
		case 2067:
			if strings.Contains(e.Error(), ".reference_id") {
				return domain.ErrDuplicateReferenceID
			}
			return domain.ErrDuplicate
		case 787:
			return domain.ErrNotFound
		}
	}
	return fmt.Errorf("database operation: %w", err)
}

// Customers returns the shared catalog ordered by name.
func (s *Store) Customers(ctx context.Context) (_ []domain.Customer, resultErr error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name, reference_id FROM customer ORDER BY name COLLATE NOCASE, id")
	if err != nil {
		return nil, translate(err)
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()
	var result []domain.Customer
	for rows.Next() {
		var c domain.Customer
		if err := rows.Scan(&c.ID, &c.Name, &c.ReferenceID); err != nil {
			return nil, translate(err)
		}
		result = append(result, c)
	}
	return result, translate(rows.Err())
}

// AddCustomer returns ErrDuplicate when the shared name already exists.
func (s *Store) AddCustomer(ctx context.Context, name, referenceID string) error {
	if referenceID == "" {
		id, err := domain.NewReferenceID()
		if err != nil {
			return err
		}
		referenceID = id
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO customer(name, reference_id) VALUES(?, ?)", name, referenceID)
	return translate(err)
}

// UpdateCustomer retains projects and their entry and defaults references.
func (s *Store) UpdateCustomer(ctx context.Context, c domain.Customer) error {
	result, err := s.db.ExecContext(ctx, "UPDATE customer SET name=?, reference_id=? WHERE id=?", c.Name, c.ReferenceID, c.ID)
	if err != nil {
		return translate(err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// DeleteCustomer relies on the foreign key to protect projects atomically.
func (s *Store) DeleteCustomer(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM customer WHERE id=?", id)
	if isForeignKeyError(err) {
		return domain.ErrCustomerHasProjects
	}
	return deletedCatalogRecord(result, err)
}

// Projects joins customer names to distinguish projects in the shared catalog.
func (s *Store) Projects(ctx context.Context) (_ []domain.Project, resultErr error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.id, p.customer_id, c.name, p.name, p.reference_id
		FROM project p JOIN customer c ON c.id=p.customer_id ORDER BY c.name COLLATE NOCASE, p.name COLLATE NOCASE, p.id`)
	if err != nil {
		return nil, translate(err)
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()
	var result []domain.Project
	for rows.Next() {
		var p domain.Project
		if err := rows.Scan(&p.ID, &p.CustomerID, &p.CustomerName, &p.Name, &p.ReferenceID); err != nil {
			return nil, translate(err)
		}
		result = append(result, p)
	}
	return result, translate(rows.Err())
}

// AddProject requires an existing customer through a database foreign key.
func (s *Store) AddProject(ctx context.Context, customerID int64, name, referenceID string) error {
	if referenceID == "" {
		id, err := domain.NewReferenceID()
		if err != nil {
			return err
		}
		referenceID = id
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO project(customer_id, name, reference_id) VALUES(?, ?, ?)", customerID, name, referenceID)
	return translate(err)
}

// UpdateProject keeps entry and defaults references attached to the same project.
func (s *Store) UpdateProject(ctx context.Context, p domain.Project) error {
	result, err := s.db.ExecContext(ctx, "UPDATE project SET customer_id=?, name=?, reference_id=? WHERE id=?", p.CustomerID, p.Name, p.ReferenceID, p.ID)
	if err != nil {
		return translate(err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// DeleteProject clears default selections only when the project can be deleted.
func (s *Store) DeleteProject(ctx context.Context, id int64) (resultErr error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return translate(err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			resultErr = errors.Join(resultErr, err)
		}
	}()
	// This first write acquires SQLite's write lock before deleting the project.
	if _, err := tx.ExecContext(ctx, "UPDATE defaults SET project_id=NULL WHERE project_id=?", id); err != nil {
		return translate(err)
	}
	result, err := tx.ExecContext(ctx, "DELETE FROM project WHERE id=?", id)
	if isForeignKeyError(err) {
		return domain.ErrProjectHasEntries
	}
	if err := deletedCatalogRecord(result, err); err != nil {
		return err
	}
	return translate(tx.Commit())
}

func isForeignKeyError(err error) bool {
	var sqliteError *driver.Error
	return errors.As(err, &sqliteError) && sqliteError.Code() == 787
}

func deletedCatalogRecord(result sql.Result, err error) error {
	if err != nil {
		return translate(err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Entries reads one user's records from the inclusive start to the exclusive end date.
func (s *Store) Entries(ctx context.Context, user, from, until string) (_ []domain.Entry, resultErr error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, project_id, date, start, end, comment, revision
		FROM entry WHERE username=? AND date>=? AND (?='' OR date<?) ORDER BY date, start, id`, user, from, until, until)
	if err != nil {
		return nil, translate(err)
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()
	var result []domain.Entry
	for rows.Next() {
		var e domain.Entry
		if err := rows.Scan(&e.ID, &e.ProjectID, &e.Date, &e.Start, &e.End, &e.Comment, &e.Revision); err != nil {
			return nil, translate(err)
		}
		result = append(result, e)
	}
	return result, translate(rows.Err())
}

// SaveEntry enforces ownership, revisions, and nonoverlapping intervals in one transaction.
func (s *Store) SaveEntry(ctx context.Context, user string, e domain.Entry) (resultErr error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return translate(err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			resultErr = errors.Join(resultErr, err)
		}
	}()
	// Acquire the SQLite write lock before checking overlap, including when a
	// second server process uses the same file.
	if _, err := tx.ExecContext(ctx, "UPDATE entry SET revision=revision WHERE id=? AND username=?", e.ID, user); err != nil {
		return translate(err)
	}
	if e.ID != 0 {
		var revision int64
		if err := tx.QueryRowContext(ctx, "SELECT revision FROM entry WHERE id=? AND username=?", e.ID, user).Scan(&revision); err != nil {
			return translate(err)
		}
		if revision != e.Revision {
			return domain.ErrConflict
		}
	}
	var overlap bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM entry
		WHERE username=? AND date=? AND id<>? AND start<? AND end>?)`, user, e.Date, e.ID, e.End, e.Start).Scan(&overlap); err != nil {
		return translate(err)
	}
	if overlap {
		return domain.ErrOverlap
	}
	if e.ID == 0 {
		_, err = tx.ExecContext(ctx, `INSERT INTO entry(username, project_id, date, start, end, comment)
			VALUES(?, ?, ?, ?, ?, ?)`, user, e.ProjectID, e.Date, e.Start, e.End, e.Comment)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE entry SET project_id=?, date=?, start=?, end=?, comment=?, revision=revision+1
			WHERE id=? AND username=? AND revision=?`, e.ProjectID, e.Date, e.Start, e.End, e.Comment, e.ID, user, e.Revision)
	}
	if err != nil {
		return translate(err)
	}
	return translate(tx.Commit())
}

// DeleteEntry removes only the owner's entry at the requested revision.
func (s *Store) DeleteEntry(ctx context.Context, user string, id, revision int64) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM entry WHERE id=? AND username=? AND revision=?", id, user, revision)
	if err != nil {
		return translate(err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}

// Defaults returns initial values when the user has no saved defaults.
func (s *Store) Defaults(ctx context.Context, user string) (domain.Defaults, error) {
	var d domain.Defaults
	err := s.db.QueryRowContext(ctx, "SELECT coalesce(project_id, 0), start, end, comment FROM defaults WHERE username=?", user).Scan(&d.ProjectID, &d.Start, &d.End, &d.Comment)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.InitialDefaults(), nil
	}
	return d, translate(err)
}

// SaveDefaults replaces only the named user's defaults.
func (s *Store) SaveDefaults(ctx context.Context, user string, d domain.Defaults) error {
	var projectID any
	if d.ProjectID != 0 {
		projectID = d.ProjectID
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO defaults(username, project_id, start, end, comment) VALUES(?, ?, ?, ?, ?)
		ON CONFLICT(username) DO UPDATE SET project_id=excluded.project_id, start=excluded.start, end=excluded.end, comment=excluded.comment`, user, projectID, d.Start, d.End, d.Comment)
	return translate(err)
}
