# Development

Timme uses constructor injection and small Go packages.
The SSH server runs the terminal interface and database operations.

| Package | Responsibility |
| --- | --- |
| `cmd/timme` | Commands, configuration, signals, and startup. |
| `internal/server` | Wish server, SSH sessions, and shutdown. |
| `internal/auth` | Username and public key approval. |
| `internal/tui` | Terminal views, forms, and keyboard input. |
| `internal/exporter` | SSH export command, CSV records, and uppercase printer reports. |
| `internal/app` | Application rules and repository interfaces. |
| `internal/domain` | Records and input validation. |
| `internal/sqlite` | SQL queries, transactions, and schema creation. |

## Data rules

`app.Repository` defines database operations.
Each session receives a service bound to its authenticated username.
All users share customer and project records.
Entries, defaults, profiles, reports, and exports use that username.
`Store.Close` belongs to process cleanup.

Reference IDs remain separate from database keys.
Editing an ID preserves references and ownership.
User profiles store the time interval in minutes.
Zero means Off and permits manual time input.
Entry updates and deletions require the revision that the session last read.
Outdated revisions return `ErrConflict`.

SQLite uses parameterized queries, foreign keys, and one pooled connection per server process.
The `NOCASE` comparison ignores ASCII letter case only.
WAL permits readers during writes.
The lock timeout is five seconds.
Entry writes acquire the write lock before inspecting overlapping intervals.

Customer deletion fails while projects reference it.
Project deletion fails while any user's entries reference it.
Deleting an empty project clears matching default projects in the same transaction.
A failed deletion rolls back those changes.

Dates use `YYYY-MM-DD` and times use `HH:MM`.
Intervals include the start and exclude the end.
Durations use the full interval without break deductions.
Reports group the authenticated user's entries by year, month, day, project, or customer.
An empty upper date bound includes every date from the lower bound onward.

## Schema and sessions

Goose applies the embedded initial SQL from `internal/sqlite/migrations` to empty databases.
A schema marker rejects incompatible databases before initialization changes them.
The current marker is `2`, which includes the per-user time interval.
For a schema reset, see [administration](administration.md#development-database-reset).

Bubble Tea handles input and database results in the session event loop.
Bubbles supplies tables, text inputs, and help.
Lip Gloss supplies colors, screen borders, buttons, and modals.
Workspace, Settings, Reports, and content each use a full screen.
Menu numbers belong to the visible menu.

F6 opens a separate text input over the current screen.
Matching options use the same menu hierarchy and update as the user types.
The navigator stores its selection separately from the input field.
Enter opens the selected match, or reports an invalid path when no matches exist.
Tab completes the selected path and adds a dot for submenus.
The navigator resolves a complete path against the menu hierarchy before changing views.

It blocks jumps while forms, cell edits, or drafts remain open.
Closing the navigator restores the previous editor's focus.
Window changes resize input fields and center the content within the screen border.
Calendar uses the full available width.
Other content has a 112-column limit.

Esc closes the current edit or returns to the parent menu.
Draft discard requires a confirmation dialog.

Drafts remain in session memory until saved.
Forms retain values after errors.
Database operations from the terminal interface stop after ten seconds or session cancellation.

SSH export sessions bypass Bubble Tea.
Their database operations use a 30-second timeout.
The export command resolves all filters before writing file data.
Its standard output contains the file, and its standard error contains diagnostics.

## Build and tests

Use Go 1.26 or newer.
From the repository directory:

```sh
make build
make test
make integration
```

`make test` uses the Go race detector.
`make integration` also tests SQLite and SSH with temporary databases, keys, and local TCP ports.
Tests do not use the operator's database or keys.

To build for FreeBSD amd64 from the repository directory, use:

```sh
make build-freebsd
```

The target creates `bin/timme-freebsd-amd64` without a C compiler.
To build for FreeBSD arm64, use:

```sh
make build-freebsd FREEBSD_GOARCH=arm64
```

This command creates `bin/timme-freebsd-arm64`.
For installation, see [FreeBSD service](freebsd.md).

With golangci-lint v2 installed, run:

```sh
make lint
```

The linter configuration is `.golangci.yml`.
With `golang.org/x/vuln/cmd/govulncheck` installed, scan dependencies with `govulncheck ./...`.
To set the version string, build with:

```sh
go build -ldflags '-X main.version=0.1.0' -o bin/timme ./cmd/timme
```
