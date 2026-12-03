# Release notes

## 1.0.0 (December 3, 2026)

Timme 1.0.0 provides time reporting through a normal SSH client with approved public keys.
All users share customers and projects.
Entries, defaults, user settings, reports, and exports belong to the authenticated username.

- Calendar and Entries provide entry creation and editing.
- The F6 navigator opens views through numbered menu paths.
- Reports show year, month, day, project, and customer summaries.
- CSV and uppercase text exports write to standard output through SSH.
- FreeBSD builds include an rc.d service script and installation guide.
- Projects include an optional Contact field.

The server now applies versioned database upgrades at startup.
The first upgrade adds Contact while preserving records from the supported development schema.
Failed migrations roll back their changes.
Unknown or newer migration histories fail before database writes.
See [database upgrades](administration.md#database-upgrades) before installing this release.
