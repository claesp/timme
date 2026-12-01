# Server administration

## SSH authentication

The server accepts approved SSH public keys only.
It does not accept passwords or anonymous connections.
Each key file name identifies one Timme username.
The server does not require a matching operating system account.

Usernames start with a lowercase ASCII letter.
Later characters can contain lowercase ASCII letters, digits, underscores, or hyphens.
A username can contain up to 64 characters.

The directory `data/authorized_keys` contains files such as `alice` and `bob`.
Each file contains the public keys that can authenticate as that user.
The file format accepts ordinary OpenSSH public key lines, blank lines, and comments.
A key file can contain at most 64 KiB.
Timme rejects key options, SSH certificates, and malformed lines.
These restrictions prevent Timme from ignoring authentication rules that it does not implement.

To add a user, copy that user's public key into a file with the chosen username.
Keep the directory and files writable only by the server administrator.
Keep private keys on the users' computers.

The server reads the key file on each new authentication attempt.
Key additions and removals need no server restart.
Removing a key prevents new connections.
Existing connections remain active until they disconnect or reach a timeout.
The idle timeout is 30 minutes.
The maximum connection duration is 12 hours.

Usernames own time entries, defaults, and user profiles.
Editable user IDs do not change SSH authentication or record ownership.
Do not assign an existing username to a different person.
The replacement person gains access to that username's saved records.
Key rotation for the same person preserves access to their records.

The SSH service accepts interactive terminal sessions only.
It rejects remote commands, file transfers, and port forwarding.
It provides no operating system shell.

## Server configuration

Command flags take precedence over environment variables.
Environment variables take precedence over the YAML file.
The YAML file takes precedence over built-in defaults.
An explicitly requested YAML file must exist and contain valid YAML.

| Flag | Environment variable | Default |
| --- | --- | --- |
| `--config` | `TIMME_CONFIG` | No file |
| `--address` | `TIMME_ADDRESS` | `127.0.0.1:23234` |
| `--database` | `TIMME_DATABASE` | `data/timme.db` |
| `--host-key` | `TIMME_HOST_KEY` | `data/ssh_host_ed25519_key` |
| `--authorized-keys` | `TIMME_AUTHORIZED_KEYS` | `data/authorized_keys` |
| `--timezone` | `TIMME_TIMEZONE` | `UTC` |

Paths are relative to the server process working directory unless they are absolute.
For example, the default database is `data/timme.db` from the process working directory.
Starting Timme from `bin/` uses `bin/data/timme.db` relative to the repository.
The executable location does not select the data directory.
Use absolute paths to keep one data location across startup directories.

The authorized keys directory must exist before startup.
Timme creates missing parent directories for the database and host key.
New database files use mode `0600`.
New parent directories use mode `0700`.
Existing files retain their permissions.

The [example YAML file](timme.example.yaml) contains all server values.
From the repository directory, start the server with this file:

```sh
./bin/timme serve --config docs/timme.example.yaml
```

The server sends diagnostics to standard error.
The `version` command sends its version to standard output.
Usage errors return exit code `2`.
Runtime errors return exit code `1`.
A successful shutdown returns exit code `0`.

## Host identity

The host key lets SSH clients recognize the server.
Keep the host key across restarts and deployments.
Wish creates an Ed25519 host key if the file does not exist.
Wish also creates the corresponding public key file.

On the server, show the host fingerprint with this command:

```sh
ssh-keygen -lf data/ssh_host_ed25519_key.pub
```

Compare this fingerprint with the SSH client prompt before you accept the host key.
Do not disable SSH host key verification.

## Shutdown and backups

Press Ctrl+C in the server terminal to stop the process.
The server stops accepting connections and allows five seconds for active connections to close.
After five seconds, the server closes remaining connections.
Each time entry saves immediately in its own database transaction.
Unsaved form changes do not survive disconnection.

SQLite uses WAL, a file that holds recent database writes.
Do not copy only the database file while the server operates.
That copy can omit recent entries.

Use this procedure for a backup from the repository directory:

1. Stop the Timme server.
2. Wait for the process to exit.
3. Create the backup directory.

   ```sh
   mkdir -p backups
   chmod 700 backups
   ```

4. Copy the database.

   ```sh
   cp data/timme.db backups/timme.db
   ```

5. Copy the host key and approved public key files to protected backup storage.
6. Restart the server with its previous command.

To restore the database, stop the server before you replace its database file.
Keep all database files from one backup together.


## Development database reset

This development version does not upgrade older databases.
If the schema is incompatible, startup stops and names the database file.
Timme leaves that file and its records unchanged.
Goose remains available as the migration framework for future releases.

The following reset deletes every saved customer, project, entry, default, and user profile.
It preserves the SSH host key and authorized keys.
For the default database, use this procedure from the repository directory:

1. Stop every Timme server that uses the database.
2. Wait for those processes to exit.
3. If you need the old records, copy the database to backup storage.
4. Delete the database and its SQLite companion files.

   ```sh
   rm -f data/timme.db data/timme.db-wal data/timme.db-shm
   ```

5. Restart the server with its previous command.

If you use a custom database path, replace all three paths before deleting the files.
The server creates a new empty database during startup.
