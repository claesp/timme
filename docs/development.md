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

`app.Repository` combines the customer, project, entry, and defaults interfaces.
The application defines this boundary where it consumes database operations.
Another adapter can implement these interfaces without changing the terminal interface.
The `Store.Close` method belongs to startup code and stays outside the application interface.

Each SSH session receives an application service with the authenticated username.
Customer and project operations use shared tables.
Entry and defaults operations always include that username.
Entry updates and deletions also require the saved revision number.
A revision number identifies the version that the user last read.
Outdated writes return a conflict error instead of replacing newer work.

The interface uses Bubbles table, help, and text input components.
The entry table composes one table component per column.
This structure permits separate cell highlighting with synchronized row selection.
The application tracks column selection and draft rows outside those components.
A draft stores its values in session memory until the user saves it.
F6 changes pane focus without changing the current form or cell editor.
Ctrl+Tab provides the same action when the terminal forwards its encoded key.
Tab and Shift+Tab traverse fields and buttons within the content pane.
Bubbles supplies the input, table, help, and key components.
Lip Gloss supplies the button frames, colors, and confirmation overlay.

New entries suggest the latest recorded end time for their day.
The interface keeps the configured end time and selects End if the interval needs adjustment.
A shared helper supplies these values to calendar forms and table drafts.
Deletion modals capture the record and revision when the request starts.
Cancel receives initial focus, and the modal blocks actions in the underlying panes.

Bubble Tea v1 exposes unsupported terminal sequences through formatted messages.
The keyboard adapter recognizes modified Tab sequences before ordinary key handling.
It accepts CSI-u and xterm modifyOtherKeys encodings.
The [kitty protocol](https://sw.kovidgoyal.net/kitty/keyboard-protocol) and [xterm modified keys](https://invisible-island.net/xterm/modified-keys.html) define these encodings.
Ghostty consumes Ctrl+Tab for terminal tab navigation under its default key bindings.
The optional `docs/ghostty-timme.conf` file sends that key to the SSH client.
F6 requires no modified Tab encoding.
Month help names `[` and `]` separately to avoid confusion with a slash key.


## SQLite behavior

The SQLite adapter uses `database/sql` with the `modernc.org/sqlite` driver.
Queries use parameters for values from users.
Foreign keys protect customer and project references.
Indexes support entry queries by username and date.
SQLite's built-in `NOCASE` comparison ignores ASCII letter case only.
It does not treat every Unicode letter pair as equal.

Goose applies embedded SQL migrations during startup.
Migration files reside in `internal/sqlite/migrations`.
The first migration creates the initial schema.
Review schema changes before deployment.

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
- Entry creation, modified keys, table editing, and deletion through an SSH connection.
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
Exports, reports, customer renaming, and project deletion remain outside the current implementation.
