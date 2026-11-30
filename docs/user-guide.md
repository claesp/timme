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
| `5` | Entries table. |
| `2` or `c` | Shared customers. |
| `3` or `p` | Shared projects. |
| `4` or `s` | Your defaults. |

Shortcuts apply when no form or cell editor has focus.
If no form, cell editor, or confirmation modal is open, press `q` to disconnect.
Press Ctrl+C to disconnect from any view or form.

F6 also switches panes while a form or cell editor is open.
Timme retains your changes while focus moves to the menu.
Save or cancel the current edit before you open a different view.

Ctrl+Tab also switches panes if the terminal sends that key to Timme.
Some terminals reserve Ctrl+Tab for their own tabs or send it as plain Tab.
Plain Tab moves between fields without changing panes.

Use a terminal with at least 60 columns and 20 rows.
An 80-column terminal with 24 rows shows more entry details.
The footer shows controls for the focused pane.

## Ghostty and OpenSSH

Ghostty binds Ctrl+Tab to its own next-tab action by default.
That action consumes the key before OpenSSH receives it.
Use F6 in Timme without changing Ghostty.

To use Ctrl+Tab, load the [Timme key bindings](ghostty-timme.conf) when you start a Ghostty terminal.
Run this command from the repository directory on your Linux computer:

```sh
ghostty --config-file="$(pwd)/docs/ghostty-timme.conf" -e ssh -t -p 23234 alice@localhost
```

Replace `alice@localhost` with your SSH username and server address.
This command does not edit your normal Ghostty configuration files.
The additional file sends Ctrl+Tab and Ctrl+Shift+Tab to Timme.

The mappings use Ghostty's documented [custom key bindings](https://ghostty.org/docs/config/keybind) and [CSI action](https://ghostty.org/docs/config/keybind/reference#csi).

## Calendar

The calendar starts on Monday.
The calendar marks the selected day with brackets and a cyan highlight.
An asterisk marks a day that contains recorded time.
The calendar shows the total recorded time for the month and selected day.
The month controls are separate keys: `[` for previous and `]` for next.
The `/` key has no navigation action.

| Key | Action |
| --- | --- |
| Left or Right | Select the previous or next day. |
| Up or Down | Select the same weekday in the previous or next week. |
| `[` or Page Up | Select the previous month. |
| `]` or Page Down | Select the next month. |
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
Use `[` or Page Up for the previous month.
Use `]` or Page Down for the next month.
The help shows each month key separately.

| Key | Action |
| --- | --- |
| Left or Right | Select the previous or next column. |
| Up or Down | Select the previous or next row. |
| Home or End | Select the first or last row. |
| Tab or Shift+Tab | Select the next or previous field in the row. |
| Enter | Edit the selected cell. |
| `a` | Add a draft row after the selected row. |
| Ctrl+S | Save the selected draft row. |
| Esc | Ask to discard the draft when no cell editor is open. |
| `d` or Delete | Ask to delete the selected row. |
| `[` or Page Up | Show the previous month. |
| `]` or Page Down | Show the next month. |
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
For a Project cell, use Left or Right to select a project.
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
Up and Down also move between form fields.
If you select the Project field, use Left or Right to change the project.
Type directly into the Start, End, or Comment field.
Press Enter from any field to save the form.
Select Cancel and press Enter to close the form without saving.
Press Esc to cancel the form directly.

If a value is invalid, Timme keeps the form open and shows an error.
If another session changes the entry, Timme rejects your outdated edit.
Press Esc to leave the form.
Press `r` to read the current entry.
Open the entry again before you edit it.

## Delete confirmation

Every entry deletion opens a centered confirmation modal.
A modal is a dialog that blocks the underlying view.
Draft deletion and draft discard use the same confirmation flow.
The modal shows the date, interval, and project for the selected row.
Cancel has focus when the modal opens.

1. Press `d` or Delete to request deletion.
2. Press Tab, Shift+Tab, Left, or Right to select a button.
3. Select Delete or Discard to accept the request.
4. Press Enter to act on the selected button.

Press Enter on Cancel to keep the row.
Press Esc or `n` to cancel directly.
Press `y` to accept the deletion directly.
The modal blocks pane switching and other entry actions.


## Shared records

All users see the same customers and projects.
Any authenticated user can add either record type.
Customer names must be unique without regard to ASCII letter case.
Project names must be unique within their customer under the same rule.
Names can contain up to 120 characters.

In Customers, press `a` to add a customer.
Select a customer with Up or Down.
Press Enter to add a project under that customer.
In Projects, press `a` to add a project.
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
Use Tab or Shift+Tab to select the Project field.
Use Left or Right to select a project or None.
Press Enter to save your defaults.
Changes to defaults do not change existing entries.

The server timezone controls the initial calendar date.
Recorded times are local clock values without timezone conversion.
Durations use the difference between the recorded clock values.
