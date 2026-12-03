# Server administration

For installation as a FreeBSD rc.d service, see [FreeBSD service](freebsd.md).

## Authentication

Timme accepts approved SSH public keys.
A file named `alice` in `data/authorized_keys` grants its listed keys access as username `alice`.
Timme usernames do not require operating system accounts.

Usernames contain 1–64 ASCII characters.
The first character must be a lowercase letter.
Other characters can include lowercase letters, digits, underscores, and hyphens.

Key files accept ordinary OpenSSH public keys, blank lines, and comments.
Each file has a 64 KiB limit.
Timme rejects malformed lines, key options, and certificates.
Keep key files and their directory writable only by the administrator.
Keep private keys on users' computers.

Timme reads the key file for each new authentication attempt.
Deleting a key blocks new connections without restarting the server.
Existing sessions continue until disconnection or timeout.
The idle timeout is 30 minutes.
The maximum session duration is 12 hours.

Do not reassign an existing username to another person.
That person receives access to its entries, defaults, and profile.
Changing keys or an editable user ID preserves ownership.

Timme accepts interactive terminal sessions and the [export command](exports.md).
Exports require SSH without a terminal, with `ssh -T`.
Timme rejects other remote commands, file transfers, and port forwarding.
Export database operations stop after 30 seconds or session cancellation.

## Idle operation

The SSH listener waits for connections.
Timme starts a terminal interface only when an authenticated user opens an interactive SSH session.
Closing the session stops its interface and renderer.
The Go runtime and database pool can still perform occasional maintenance without connected users.

On FreeBSD, `top` normally shows weighted CPU use in `WCPU`.
To inspect raw CPU use for each thread, replace `PID` with the Timme process ID:

```sh
top -CH -p PID
```

See the [FreeBSD top manual](https://man.freebsd.org/cgi/man.cgi?query=top&sektion=1) for these flags.

## Configuration

Precedence is command flag, environment variable, YAML file, then built-in default.
A requested YAML file must exist and contain valid YAML.

| Flag | Environment variable | Default |
| --- | --- | --- |
| `--config` | `TIMME_CONFIG` | No file |
| `--address` | `TIMME_ADDRESS` | `127.0.0.1:23234` |
| `--database` | `TIMME_DATABASE` | `data/timme.db` |
| `--host-key` | `TIMME_HOST_KEY` | `data/ssh_host_ed25519_key` |
| `--authorized-keys` | `TIMME_AUTHORIZED_KEYS` | `data/authorized_keys` |
| `--timezone` | `TIMME_TIMEZONE` | `UTC` |

Relative paths start from the process working directory.
Starting from the repository uses `data/`.
Starting from `bin/` uses `bin/data/`.
Use absolute paths to select the same files from either directory.

The authorized keys directory must exist before startup.
Timme creates missing database and host key directories with mode `0700`.
New database files use mode `0600`.
Existing files keep their permissions.

From the repository directory, use the [example configuration](timme.example.yaml):

```sh
./bin/timme serve --config docs/timme.example.yaml
```

Diagnostics go to standard error.
The `version` command writes its result to standard output.
Exit codes are `0` for success, `1` for runtime errors, and `2` for usage errors.

## Host key

Keep the SSH host key across restarts.
Timme creates an Ed25519 host key and its public key file when absent.
From the repository directory, show its fingerprint:

```sh
ssh-keygen -lf data/ssh_host_ed25519_key.pub
```

Compare the fingerprint with the SSH client prompt before accepting the host key.
Do not disable SSH host key verification.

## Shutdown and backup

Ctrl+C stops new connections and gives active sessions five seconds to close.
After that limit, Timme closes remaining sessions.
Saved entries persist immediately.
Unsaved edits do not survive disconnection.

SQLite WAL files hold recent database writes.
Copying only the database while Timme operates can omit records.
For a backup, use these steps from the repository directory:

1. Stop every Timme server that uses the database.
2. Wait for each process to exit.
3. Create a protected backup directory.

   ```sh
   mkdir -p backups
   chmod 700 backups
   ```

4. Copy the database.

   ```sh
   cp data/timme.db backups/timme.db
   ```

5. Copy the host key and approved key files to protected storage.
6. Restart Timme with its previous command.

Before restoring a database, stop every server that uses it.
Keep database files from the same backup together.

## Database upgrades

Timme applies pending schema migrations before accepting SSH connections.
A migration changes the database structure or its stored data.
Each migration commits its changes and history record in one transaction.
If a migration fails, that migration rolls back and startup stops.
Earlier successful migrations remain applied.

Release 1.0.0 upgrades the previous development database without deleting its records.
That baseline has `PRAGMA user_version=2` and Goose migration `1` applied.
Migration `2` adds Project Contact with an empty value for existing projects.
New databases receive both migrations.
Repeated startup applies each migration only once.

Unknown, newer, or inconsistent database versions fail before migration writes.
Older development formats do not receive an automatic conversion.
Use a compatible release or restore a protected backup.
Do not delete a database that contains records you need.

Before an upgrade:

1. Stop every Timme server that uses the database.
2. Back up the database, host key, and authorized keys as described above.
3. Install the new binary.
4. Start one server with its previous configuration.
5. Make sure that startup succeeds before allowing other server processes to start.

On FreeBSD, use `service timme stop` before replacing the binary and `service timme start` afterward.
Read `/var/log/timme.log` if startup fails.
Timme does not apply schema downgrades automatically.
To return to an earlier release, restore its backup with its matching binary.

## Database reset

A manual reset creates an empty database.
Resetting deletes every saved customer, project, entry, default, and profile.
The SSH host key and authorized keys remain.

For the default database, use these steps from the repository directory:

1. Stop every Timme server that uses the database.
2. Wait for each process to exit.
3. If you need the records, copy the database to backup storage.
4. Delete the database and its SQLite companion files.

   ```sh
   rm -f data/timme.db data/timme.db-wal data/timme.db-shm
   ```

5. Restart Timme with its previous command.

For a custom database location, replace all three paths before deleting the files.
Timme creates an empty database during startup.
