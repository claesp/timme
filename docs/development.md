# Architecture and development

Timme uses small Go packages and passes dependencies through constructors.
The server runs the interface and stores the records.
A normal SSH client acts as the remote terminal.
There is no separate client binary or HTTP API.

## Packages

| Package | Responsibility |
| --- | --- |
| `cmd/timme` | Cobra commands, Viper configuration, process signals, and startup. |
| `internal/server` | Wish server, SSH policy, terminal sessions, and shutdown. |
| `internal/auth` | Username rules and approved public key files. |
| `internal/tui` | Menu and content panes, calendar, entry table, shared catalogs, and forms. |
| `internal/app` | Application rules and database interfaces. |
| `internal/domain` | Data types, input rules, and expected errors. |
| `internal/sqlite` | SQL queries, transactions, and Goose migrations. |

`app.Repository` combines the customer, project, entry, defaults, and user profile operations.
The application defines this boundary where it consumes database operations.
Another adapter can implement these interfaces without changing the terminal interface.
The `Store.Close` method belongs to startup code and stays outside the application interface.

Each SSH session receives an application service with the authenticated username.
Customer and project operations use shared tables.
Entry, defaults, profile, and report operations always include that username.
Entry updates and deletions also require the saved revision number.
A revision number identifies the version that the user last read.
Outdated writes return a conflict error instead of replacing newer work.

The interface uses Bubbles table, help, and text input components.
The entry table composes one table component per column.
This structure permits separate cell highlighting with synchronized row selection.
The application tracks column selection and draft rows outside those components.
A draft stores its values in session memory until the user saves it.
F6 changes pane focus without changing the current form or cell editor.
Tab and Shift+Tab traverse fields and buttons within the content pane.
Project fields stay collapsed until Enter opens the picker.
Enter applies a choice, and Esc restores the choice captured when the picker opened.
Bubbles supplies the input, table, help, and key components.
Lip Gloss supplies the button frames, colors, and confirmation overlay.

New entries suggest the latest recorded end time for their day.
The interface keeps the configured end time and selects End if the interval needs adjustment.
A shared helper supplies these values to calendar forms and table drafts.
Deletion modals capture the record and revision when the request starts.
Cancel receives initial focus, and the modal blocks actions in the underlying panes.

Shift+Up and Shift+Down change months or report periods.
Page Up and Page Down provide the same actions.

## SQLite behavior

The SQLite adapter uses `database/sql` with the `modernc.org/sqlite` driver.
Queries use parameters for values from users.
Foreign keys protect customer and project references.
Indexes support entry queries by username and date.
SQLite's built-in `NOCASE` comparison ignores ASCII letter case only.
It does not treat every Unicode letter pair as equal.

Goose provides the migration framework for future releases.
Migration files reside in `internal/sqlite/migrations`.
The initial migration creates the complete current schema on an empty database.
This development version includes no upgrade migrations or data conversion code.
A schema marker rejects older development databases before startup changes them.
Users must delete an incompatible database and create an empty one.

When upgrades become supported, add ordered Goose migrations and tests with existing records.
Keep released migration files unchanged once that upgrade policy starts.
The current development reset policy permits changes to the initial schema.
For incompatible development changes, increase the marker in the initial SQL and `developmentSchemaVersion`.

The connection pool contains one connection per server process.
WAL permits readers in other processes while a writer operates.
SQLite waits up to five seconds for a lock.
Entry writes acquire a write lock before they inspect overlapping intervals.
The same transaction saves the entry.
This sequence prevents two server processes from creating overlapping entries for one user.

The adapter stores dates as `YYYY-MM-DD` and times as `HH:MM`.
Entries use a start-inclusive, end-exclusive interval for overlap detection.
An interval includes its start and excludes its end.
Timme does not subtract breaks automatically.
Each recorded interval contributes its full duration.

The terminal interface applies ten-second limits to database operations.
SSH disconnection cancels that session's pending operations.
Forms keep their values after validation or database errors.
The server logs technical errors and shows a general message to the user.

## Build and tests

Use Go 1.26 or later.
Run these commands from the repository directory.

```sh
make build
make test
make integration
```

`make test` runs unit tests with the Go race detector.
The race detector finds concurrent access to shared memory.
`make integration` also runs SQLite and SSH integration tests.
The SSH tests use temporary keys and local TCP ports.
The tests never use the operator's SSH keys or database.

The tests cover these behaviors:

- SSH key approval, rejection, and revocation.
- Refusal of commands, subsystems, and port forwarding.
- Shared customers and projects across users.
- Private defaults and entries for each user.
- Entry overlap prevention across simultaneous database connections.
- Rejection of outdated edits and deletions.
- Calendar navigation, pane focus, form behavior, and terminal dimensions.
- Table navigation, draft rows, cell editing, and scrolling.
- Suggested start times, field traversal, and modal confirmation.
- Entry creation, F6 pane switching, table editing, and deletion through an SSH connection.
- Flag, environment variable, and file precedence.

Install golangci-lint v2 before you use `make lint`.
The repository defines its linters in `.golangci.yml`.
For a vulnerability scan, install `golang.org/x/vuln/cmd/govulncheck` first.

```sh
make lint
govulncheck ./...
```

To embed a release version, use the `main.version` variable:

```sh
go build -ldflags '-X main.version=0.1.0' -o bin/timme ./cmd/timme
```

The module name is `timme` because this repository has no remote URL.
If you publish the source, change the module name and local imports to the repository path.
Project edits retain the project ID and all entry and defaults references.
Customer edits retain the customer ID and all project references.

Catalog deletion uses the existing foreign keys to reject customers with projects and projects with entries.
The project deletion transaction clears matching default projects and then deletes the project.
If entries block deletion, the transaction rolls back the changes to defaults.
SQLite serializes these writes against concurrent project, entry, and defaults operations.

Reference IDs use separate text columns and keep internal numeric keys unchanged.
Initial IDs use random uppercase letters and digits.
The interface limits these fields to four characters.
User profiles remain keyed by authenticated username.
Changing a profile ID does not change record ownership.

The application service groups report entries by year, month, day, project, or customer.
Year, Month, Project, and Customer reports use a selected calendar year.
Day reports use a selected calendar month.
Database queries always include the authenticated username.
An empty exclusive date bound means no upper date limit for year 9999.

Exports remain outside the current implementation.
