# Timme

Timme is a Go application for consultant time reporting through SSH.
Users share customers and projects.
Time entries, defaults, user IDs, and reports belong to each authenticated username.

## Start

Use Go 1.26 or newer.
The module selects Go 1.26.11.
Run these commands from the repository directory.
The examples use the public key at `~/.ssh/id_ed25519.pub`.

1. Approve the key for username `alice`.

   ```sh
   mkdir -p data/authorized_keys
   chmod 700 data data/authorized_keys
   cp ~/.ssh/id_ed25519.pub data/authorized_keys/alice
   chmod 600 data/authorized_keys/alice
   ```

2. Build the server.

   ```sh
   go build -o bin/timme ./cmd/timme
   ```

3. Start the server.

   ```sh
   ./bin/timme serve --timezone Europe/Stockholm
   ```

4. In another terminal, connect through SSH.

   ```sh
   ssh -t -p 23234 alice@localhost
   ```

The server creates the database and SSH host key.
Its default address accepts local connections only.
For remote access, set `--address 0.0.0.0:23234` and replace `localhost` with the server hostname.

## Record time

1. Add a customer in Customers (`3`).
2. Add a project in Projects (`4`).
3. Set Entry defaults in Settings (`5`).
4. Select a day in Calendar (`1`).
5. Press Enter to open an entry.
6. Press Enter to save unchanged defaults.

Press F6 to switch panes.
Entries (`2`) provides cell editing and Ctrl+F/Ctrl+B paging.
Reports (`6`) summarizes your recorded time.

## Documentation

- [User guide](user-guide.md): controls, entries, shared records, Settings, and reports.
- [Exports](exports.md): save CSV files and uppercase text reports through SSH.
- [Administration](administration.md): authentication, configuration, backups, and database reset.
- [Development](development.md): package boundaries, storage rules, and tests.

Incompatible development databases require a [reset](administration.md#development-database-reset).
The reset deletes all saved records.
