# Export entries

The SSH export command writes your entries to standard output.
Standard output is the data stream that `>` saves to a local file.
The command uses the same SSH key and username as the terminal interface.
It exports only that username's entries.

## Save a file

These examples use username `alice`, hostname `server`, and port `23234`.
Replace those values with your connection details.
Use `-T` to disable the SSH terminal.
Run the command from your local computer.

Save a month as CSV:

```sh
ssh -T -p 23234 alice@server 'export entries --period 2026-12 --format csv' > entries.csv
```

Save an uppercase text report:

```sh
ssh -T -p 23234 alice@server 'export entries --period 2026-12 --format text' > report.txt
```

The local shell creates or replaces the output file before SSH connects.
Errors go to standard error and leave the export file empty when selection fails.
An interrupted transfer can leave a partial file.
SSH returns `0` for success, `2` for invalid export arguments, and `1` for export failures.
SSH connection failures use the SSH client's exit code.

## Period and filters

Always supply the `--period` flag.
It accepts these calendar periods:

| Input | Selection |
| --- | --- |
| `2026` | All entries in 2026. |
| `2026-12` | All entries in December 2026. |
| `2026-12-01` | All entries on December 1, 2026. |

Years contain four digits, from `0001` through `9999`.
Months and days contain two digits.
Invalid dates return an error.
Recorded dates and times use their saved values without timezone conversion.

The `--format` flag accepts `csv` or `text`.
Its default is `csv`.
Use `--project` or `--customer` to restrict the selection.
The two filters are mutually exclusive.

Both filters accept a name or an editable ID.
ID matching ignores letter case and takes precedence over name matching.
Names use an exact match first, then a match that ignores letter case.
Unknown, empty, or ambiguous values return an error before any file data.
If multiple projects share a name, use the project ID.

For a customer name with spaces, use quotes inside the SSH command:

```sh
ssh -T -p 23234 alice@server 'export entries --period 2026-12 --customer "Acme Ltd"' > acme.csv
```

To select a project by ID:

```sh
ssh -T -p 23234 alice@server 'export entries --period 2026 --project P001 --format text' > project.txt
```

## CSV format

CSV uses UTF-8 and includes this header row:

```text
user_id,username,date,customer_id,customer,project_id,project,start,end,duration_minutes,comment
```

Each entry occupies one row, ordered by date, start time, and database key.
IDs are the editable user, customer, and project IDs.
Durations contain whole minutes without break deductions.
Text retains its saved letter case.
CSV quotes fields that contain commas or quotation marks.
An empty selection produces only the header row.

Spreadsheet applications can interpret text as formulas.
The exporter prefixes customer names, project names, and comments with an apostrophe when they start with `=`, `+`, `-`, or `@`.
This rule also applies after leading whitespace.

## Text format

The text report uses uppercase UTF-8, at most 80 columns, and at most 60 lines per page.
It uses CRLF line endings and form-feed characters between pages.
It contains no terminal colors or escape sequences.
The printer must support the text encoding and page controls.

Each page repeats the title, page number, period, user, filter, and column headings.
Each entry uses one row with its date, times, duration, customer name, project name, and comment.
Customer and project names use 15 columns each.
Comments use 19 columns.
The text report omits user, customer, and project IDs.
Long values end with `...` within the column width.
The exporter preserves complete Unicode characters when it shortens a value.
The report ends with entry, hour, and minute totals.
An empty selection produces `NO ENTRIES` and zero totals.
