# User guide

Timme uses four views: Calendar, Customers, Projects, and Settings.
Press `1`, `2`, `3`, or `4` to select a view.
Press Tab to move to the next view.
Press `q` to disconnect when no form is open.
Press Ctrl+C to disconnect from any view or form.

Use a terminal with at least 60 columns and 20 rows.
An 80-column terminal with 24 rows shows more entry details.

## Calendar

The calendar starts on Monday.
The calendar marks the selected day with `>` and brackets.
An asterisk marks a day that contains recorded time.
The calendar shows the total recorded time for the month and selected day.

| Key | Action |
| --- | --- |
| Left or Right | Select the previous or next day. |
| Up or Down | Select the same weekday in the previous or next week. |
| `[` or Page Up | Select the previous month. |
| `]` or Page Down | Select the next month. |
| `t` or Home | Select today. |
| Enter | Edit the selected entry, or create an entry if the day is empty. |
| `n` | Add another entry on the selected day. |
| `j` or `k` | Select the next or previous entry on the day. |
| `d` | Ask to delete the selected entry. |
| `r` | Read current records from the server database. |

Multiple entries can use different projects on the same day.
Entries for one user cannot overlap on the same day.
Adjacent entries can share an end and start time.
For example, `08:00–12:00` and `12:00–16:00` are valid together.
Different users can record time during the same hours.

Timme uses 24-hour times in `HH:MM` format.
The end time must follow the start time on the same day.
The current format does not support overnight intervals or the time `24:00`.
Comments can contain up to 1,000 characters on one line.

## Entry forms

A new entry uses your saved project, start time, end time, and comment.
If you did not select a default project, the form selects the first project.
The form selects Save first.
Press Enter to save the entry without changes.

Press Tab to select another field.
Press Shift+Tab to select the previous field.
If you select the Project field, use Left or Right to change the project.
Type directly into the Start, End, or Comment field.
Press Enter from any field to save the form.
Press Esc to cancel the form.

If a value is invalid, Timme keeps the form open and shows an error.
If another session changes the entry, Timme rejects your outdated edit.
Press Esc to leave the form.
Press `r` to read the current entry.
Open the entry again before you edit it.

Press `y` to accept a deletion request.
Press `n` or Esc to cancel the deletion request.

## Shared records

All users see the same customers and projects.
Any authenticated user can add either record type.
Customer names must be unique without regard to ASCII letter case.
Project names must be unique within their customer under the same rule.
Names can contain up to 120 characters.

In Customers, press `n` to add a customer.
Select a customer with Up or Down.
Press Enter to add a project under that customer.
In Projects, press `n` to add a project.
Use the Customer field to select the parent customer.

Existing sessions read shared records when they change views or press `r`.
Timme does not broadcast changes to open sessions.
The current interface does not rename or delete customers and projects.

## Your defaults

Settings apply only to your username.
The initial start time is `08:00`.
The initial end time is `17:00`.
The initial comment is empty.
The initial default project is None.

Press Enter in Settings to edit these values.
Use Tab to select the Project field.
Use Left or Right to select a project or None.
Press Enter to save your defaults.
Changes to defaults do not change existing entries.

The server timezone controls the initial calendar date.
Recorded times are local clock values without timezone conversion.
Durations use the difference between the recorded clock values.
