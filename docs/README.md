# Timme

Timme is a Go server for consultant time reporting through SSH.
Users connect with a normal SSH client and use a terminal interface.
The client needs no separate Timme installation.

All users share customers and projects.
Every authenticated user can add, edit, or delete customers and projects.
Deletion requires confirmation and fails if dependent projects or time entries exist.
Each user keeps private time entries, entry defaults, and a user ID.
Reports summarize that user's recorded time.

## Start the server

Use Go 1.26 or later on the server.
The module selects Go 1.26.11 through the Go toolchain mechanism.
Go downloads that version if the server needs it.
The SQLite driver uses Go code and needs no C compiler.

The commands below assume that you work in the repository directory.
They also assume that your SSH public key exists at `~/.ssh/id_ed25519.pub` on this computer.

1. Create the directory for approved public keys.

   ```sh
   mkdir -p data/authorized_keys
   chmod 700 data data/authorized_keys
   ```

2. Copy your public key into a file named `alice`.

   ```sh
   cp ~/.ssh/id_ed25519.pub data/authorized_keys/alice
   chmod 600 data/authorized_keys/alice
   ```

3. Build the server.

   ```sh
   go build -o bin/timme ./cmd/timme
   ```

4. Start the server.

   ```sh
   ./bin/timme serve --timezone Europe/Stockholm
   ```

5. Open another terminal on the same computer.

6. Connect as `alice`.

   ```sh
   ssh -t -p 23234 alice@localhost
   ```

The server creates the SQLite database and a persistent SSH host key during startup.
The default address accepts connections from the local computer only.
For remote access, use `--address 0.0.0.0:23234` on the server.
Use the server hostname instead of `localhost` in the SSH command.

## Development databases

This version creates a new database with the current schema.
It does not upgrade older development databases.
If startup reports an incompatible schema, follow the [database reset procedure](administration.md#development-database-reset).
The reset deletes all saved records.

## First entry

1. Press `3` to open Customers.
2. Press `a` to add a customer.
3. Enter the customer name.
4. Press Enter to save the customer.
5. Press `4` to open Projects.
6. Press `a` to add a project.
7. Enter the project name.
8. Use Shift+Tab to select the Customer field.
9. Use Left or Right to select the customer.
10. Press Enter to save the project.
11. Press `5` to open Settings.
12. Press Enter to edit your defaults.
13. Use Tab or Shift+Tab to select each field that needs a change.
14. Press Enter on the Project field to open its picker.
15. Use Up or Down to select the project.
16. Press Enter to apply the choice.
17. Press Tab until Save has focus.
18. Press Enter to save your defaults.
19. Press `1` to open Calendar.
20. Use the arrow keys to select a day.
21. Press Enter to open a new entry with your defaults.
22. Press Enter to save the entry.

Press F6 to switch focus between the left menu and the right content pane.
Press `v` in Calendar to use the Entries table.
The table supports row insertion and cell editing.
Ctrl+F and Ctrl+B move by one visible page of rows.
Press `6` to open Reports.

## Documentation

- [User guide](user-guide.md) describes calendar controls and forms.
- [Server administration](administration.md) describes authentication, configuration, and backups.
- [Architecture and development](development.md) describes packages, persistence, and tests.

Exports are outside the current scope.
