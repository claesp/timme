# User guide

Timme shows the main menu in the left pane and the current view in the right pane.
The content pane has focus when a session starts.
Press F6 to switch focus between the panes.
The focused pane uses a cyan double border.
The other pane uses a gray rounded border.

In the menu pane, use Up or Down to select a view.
Press Enter to open the selected view and focus its content.
The menu also shows these shortcuts:

| Key | View |
| --- | --- |
| `1` | Calendar month grid. |
| `2` | Entries table. |
| `3` or `c` | Shared customers. |
| `4` or `p` | Shared projects. |
| `5` or `s` | Settings pages. |
| `6` | Reports. |

Shortcuts apply when no form or cell editor has focus.
If no form, cell editor, or confirmation modal is open, press `q` to disconnect.
Press Ctrl+C to disconnect from any view or form.

F6 also switches panes while a form or cell editor is open.
Timme retains your changes while focus moves to the menu.
Save or cancel the current edit before you open a different view.

Tab moves to the next field or button without changing panes.
Shift+Tab moves to the previous field or button.

Use a terminal with at least 60 columns and 20 rows.
An 80-column terminal with 24 rows shows more entry details.
The footer shows controls for the focused pane.

## Calendar

The calendar starts on Monday.
The calendar marks the selected day with brackets and a cyan highlight.
An asterisk marks a day that contains recorded time.
The calendar shows the total recorded time for the month and selected day.

Shift+Up selects the previous month.
Shift+Down selects the next month.
The `/` key has no navigation action.

| Key | Action |
| --- | --- |
| Left or Right | Select the previous or next day. |
| Up or Down | Select the same weekday in the previous or next week. |
| Shift+Up or Page Up | Select the previous month. |
| Shift+Down or Page Down | Select the next month. |
| `t` or Home | Select today. |
| Enter | Edit the selected entry, or create an entry if the day is empty. |
| `a` | Add another entry on the selected day. |
| `j` or `k` | Select the next or previous entry on the day. |
| `d` or Delete | Ask to delete the selected entry. |
| `r` | Read current records from the server database. |
| `v` | Switch to the Entries table. |

Multiple entries can use different projects on the same day.
Entries for one user cannot overlap on the same day.
Adjacent entries can share an end and start time.
For example, `08:00–12:00` and `12:00–16:00` are valid together.
Different users can record time during the same hours.

Timme uses 24-hour times in `HH:MM` format.
The end time must follow the start time on the same day.
The current format does not support overnight intervals or the time `24:00`.
Comments can contain up to 1,000 characters on one line.

## Entries table

Press `v` from Calendar to open the Entries table.
Press `v` again to return to the month grid.
The table shows entries for the selected month.
The columns are Project, Start, End, Comment, and Date.
Date stays in the rightmost column, including in narrow terminals.
Use Shift+Up or Page Up for the previous month.
Use Shift+Down or Page Down for the next month.
The help shows each month key separately.

| Key | Action |
| --- | --- |
| Left or Right | Select the previous or next column. |
| Up or Down | Select the previous or next row. |
| Home or End | Select the first or last row. |
| Ctrl+F | Move forward by the number of visible rows. |
| Ctrl+B | Move backward by the number of visible rows. |
| Tab or Shift+Tab | Select the next or previous field in the row. |
| Enter | Edit the selected cell. |
| `a` | Add a draft row after the selected row. |
| Ctrl+S | Save the selected draft row. |
| Esc | Ask to discard the draft when no cell editor is open. |
| `d` or Delete | Ask to delete the selected row. |
| Shift+Up or Page Up | Show the previous month. |
| Shift+Down or Page Down | Show the next month. |
| `t` | Show the current month. |
| `r` | Read current records from the server database. |
| `v` | Return to the Calendar month grid. |

A draft is a new row that Timme does not yet store.
Draft rows use your saved entry defaults and the suggested start time.
The Project column marks a draft row with `+`.
The draft date matches the selected row, or the selected calendar day if the table is empty.
The table identifies the selected column and shows its value below the rows.
The table scrolls to keep the selected row visible.

Press Enter to edit a cell.
The selected cell changes from cyan to green during editing.
For a Project cell, Enter opens the project picker.
Use Up or Down to select a project.
The picker shows up to three choices and scrolls with the selection.
With one or two choices, it uses only that many rows.
For another cell, type the value in the editor below the table.
Use `HH:MM` for times and `YYYY-MM-DD` for dates.
Press Ctrl+U to delete text before the cursor.
Press Tab to edit the next field in the same row.
Press Shift+Tab to edit the previous field.
Press Enter to apply the edited values.
Press Esc to cancel the current cell edit.

For a saved entry, Enter saves the complete entry after a cell change.
For a draft, Enter applies the cell value to the draft only.
Press Ctrl+S to save a draft after you finish its cells.
Ctrl+S can also save the draft directly from its cell editor.
If the suggested values match your work, press `a` and then Ctrl+S.

Timme validates the complete row before it saves the entry.
If validation fails, Timme retains the draft or cell editor and shows an error.
Save or discard a draft before you add another row or change months.
Saved rows use date and start time order.
Timme follows a saved entry if its new date moves it to another month.

## Entry forms

A new entry uses your saved project, end time, and comment.
If the day has no entries, the start time uses your saved default.
If the day has entries, the start time uses the latest end time on that day.
This rule includes entries under other projects.
The rule uses the entries currently loaded in your workspace.
Press `r` to refresh them after changes in another session.

If the suggested start reaches the default end, Timme selects the End field.
Enter a later end time before you save the new entry.
Existing entry edits keep their recorded times.

If you did not select a default project, the form selects the first project.
The form selects Save first when the suggested interval is valid.
Press Enter to save the entry without changes.

Press Tab to select the next field or button.
Press Shift+Tab to select the previous field or button.

The Project field shows one value until you open its picker.
If the Project field has focus, press Enter to open the picker.
Use Up or Down to select from up to three projects.
Press Enter to apply the choice and close the picker.
Press Esc to restore the previous choice and close the picker.
Tab or Shift+Tab applies the choice and moves to another field.

In other fields, Up and Down also move between fields.
Type directly into the Start, End, or Comment field.
If another field or Save has focus, press Enter to save the form.
Select Cancel and press Enter to close the form without saving.
Press Esc to cancel the form directly.

If a value is invalid, Timme keeps the form open and shows an error.
If another session changes the entry, Timme rejects your outdated edit.
Press Esc to leave the form.
Press `r` to read the current entry.
Open the entry again before you edit it.

## Delete confirmation

Every entry, customer, or project deletion opens a centered confirmation modal.
A modal is a dialog that blocks the underlying view.
Draft deletion and draft discard use the same confirmation flow.
For an entry, the modal shows the date, interval, and project.
For a customer or project, the modal shows the record name.
Cancel has focus when the modal opens.

1. Press `d` or Delete to request deletion.
2. Press Tab, Shift+Tab, Left, or Right to select a button.
3. Select Delete or Discard to accept the request.
4. Press Enter to act on the selected button.

Press Enter on Cancel to keep the record.
Press Esc or `n` to cancel directly.
Press `y` to accept the deletion directly.
The modal blocks pane switching and actions in the underlying view.

## Shared records

All users see the same customers and projects.
Any authenticated user can add, edit, or delete either record type.
Customer names must be unique without regard to ASCII letter case.
Project names must be unique within their customer under the same rule.
Names can contain up to 120 characters.

Customers, projects, and users receive a random four-character reference ID.
A reference ID identifies a record without changing its database key or SSH username.
New IDs use uppercase letters A–Z and digits 0–9.
You can edit an ID to contain one to four letters or digits.
Timme converts lowercase letters to uppercase when you save.
IDs must be unique within each record type.

Customer and project lists show an ID column.
Their add and edit forms contain an ID field.
Select that field with Tab, then use Ctrl+U to replace its current value.
Project pickers also show the project ID.

In Customers, press `a` to add a customer.
Select a customer with Up or Down.
Press Enter to edit the customer name or ID.
Press Enter to save, or Esc to cancel.
Customer edits apply to all users.
Projects keep their link to the customer.

In Projects, press `a` to add a project.
Select a project with Up or Down.
Press Enter to edit its name, ID, or customer.
Use the Customer field to select the parent customer.
Press Enter to save, or Esc to cancel.

Project edits apply to all users.
Existing entries and defaults keep their link to the project.

Existing sessions read shared records when they change views or press `r`.
Timme does not broadcast changes to open sessions.

In Customers or Projects, press `d` or Delete to request deletion.
The confirmation modal starts on Cancel.
Customer deletion fails if that customer has any projects.
Project deletion fails if that project has any time entries.
This rule includes every user and every date.
The modal explains a refused deletion.

If a deleted project appears in saved defaults, Timme changes that default project to None.
The saved start time, end time, and comment stay unchanged.
Deletion applies to the shared catalog for all users.

## Settings pages

Press `5` or `s` to open Settings.
Use Left, Right, Tab, or Shift+Tab to switch between Entry defaults and User.
Press Enter to edit the current page.
While a form is open, Tab and Shift+Tab move between its fields.
Save or cancel the form before switching pages.

The User page shows your user ID and SSH username.
You can change your user ID with up to four letters or digits.
This change keeps your SSH username, entries, and defaults unchanged.
Other users cannot edit your user ID.

## Your defaults

Settings apply only to your username.
The initial start time is `08:00`.
The initial end time is `17:00`.
The initial comment is empty.
The initial default project is None.

On the Entry defaults page in Settings, press Enter to edit these values.
Use Tab or Shift+Tab to select the Project field.
Press Enter to open the project picker.
Use Up or Down to select a project or None.
Press Enter to apply the choice.
Use Tab to leave the Project field before saving.
You can edit defaults before any projects exist.
Press Enter to save your defaults.
Changes to defaults do not change existing entries.

The server timezone controls the initial calendar date.
Recorded times are local clock values without timezone conversion.
Durations use the difference between the recorded clock values.


## Reports

Press `6` to open Reports.
Reports show your own recorded time only.
Each row contains a total duration and an entry count.
Project and customer rows also show their reference IDs.
The report header shows your user ID.

Use Left or Right to select a report type.
Use Shift+Up for the previous period.
Use Shift+Down for the next period.
Use Up or Down to select a row.
Use Home or End to select the first or last row.
Press `r` to refresh the records.

| Report | Summary | Period controls |
| --- | --- | --- |
| Year | One total for the selected year. | Previous or next year. |
| Month | One row for each month in the selected year. | Previous or next year. |
| Day | One row for each day in the selected month. | Previous or next month. |
| Project | One row for each project with recorded time. | Previous or next year. |
| Customer | One row for each customer with recorded time. | Previous or next year. |

Reports first use the year and month selected in Calendar or Entries.
Month and Day reports include periods with no recorded time.
The total below the table covers the complete report, including rows outside the visible area.
Durations include the full recorded intervals without automatic break deductions.
