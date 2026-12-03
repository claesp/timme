# User guide

Use a terminal with at least 60 columns and 20 rows.
Timme starts with the full-screen Workspace menu.
Each menu or content view fills the screen.
Menu numbers appear in lavender badges.
The selected item has a full-row highlight and `>`/`<` markers that remain visible without color.
The footer shows its controls.

Menus and content stay centered as the terminal size changes.
Calendar and Projects use the full available width.
Other content uses at most 112 columns.
Tables use the available height.
Shorter terminals show menu items with less vertical spacing.

| Key in Workspace | View |
| --- | --- |
| `1` | Calendar |
| `2` | Entries |
| `3` or `c` | Customers |
| `4` or `p` | Projects |
| `5` or `s` | Settings |
| `6` | Reports |

Up/Down selects a menu item.
Enter opens the selected item.
Its number opens it directly.
Settings and Reports each open another full-screen menu.
Esc returns from content to its parent menu.
Esc from Settings or Reports returns to Workspace.
Esc at Workspace leaves the menu open.
Numbers typed in forms remain field input.
Press `r` to refresh saved records.

Tab selects the next field or button.
Shift+Tab selects the previous one.
Press `q` outside an edit or modal to disconnect.
Ctrl+C disconnects from any view.

Esc cancels an open dropdown, cell editor, form, or confirmation dialog.
Saving or canceling a Settings form returns to the Settings menu.
Other forms and cell editors remain on their content screen after cancellation.
In Entries, Esc outside cell editing requests confirmation before discarding an unsaved draft.
After those edits close, another Esc returns to the parent menu.

## Quick navigator

Press F6 to open a text field at the top center of the screen.
Type a menu path.
Press Enter to open the selected match.
Paths always start at Workspace, regardless of the current screen.
Dots separate choices in successive menus.

Matching menu options appear below the field as you type.
An empty field shows the Workspace options.
For example, `5.` shows `5.1 Entry defaults` and `5.2 User`.
Each match shows its full path.
If the path has no matches, the navigator shows a message.

The first match starts selected.
Up/Down selects another match without changing the field.
The selection stops at the first and last matches.
Enter opens the selected match, including when the field is empty or ends with a dot.

Tab completes the field with the selected path.
If the choice has a submenu, Tab also adds a dot and shows its choices.
Typing or completion selects the first new match.
Tab does nothing when no matches exist.
Matches do not change the current screen until you press Enter.

| Path | Destination |
| --- | --- |
| `1` | Calendar. |
| `5` | Settings menu. |
| `5.1` | Entry defaults form. |
| `5.2` | User form. |
| `6` | Reports menu. |
| `6.3` | Day report. |

If no matches exist, Enter reports an unknown option, malformed path, or missing submenu.
For example, `1.1` fails because Calendar has no submenu.
The current screen stays unchanged after an error.
Edit the path.
Press Enter to retry.

Esc or F6 closes the navigator and resumes the previous screen.
You can open the navigator during an edit, but a jump requires saving or canceling that edit first.
Closing the navigator preserves the current field and cursor.
Drafts require saving or confirmed discard before navigation.
The navigator does not open over a confirmation dialog.

## Calendar

The calendar starts on Monday.
Brackets and a cyan highlight mark the selected day.
An asterisk marks days with entries.
The view shows totals for the selected day and month.

The calendar stays on the left, and the selected day's entries stay on the right.
Extra width goes to the entries list.
Both areas keep their size when the number of entries or comment length changes.

Each entry uses one row, with Start, End, Duration, Project, and Comment columns.
The selected entry's position appears at the bottom of the list.
Use j/k to select entries and scroll the list.
Long project names and comments end with an ellipsis when they exceed the available width.

Tab or Shift+Tab switches focus between the calendar and its entries list.
A cyan border and a `>` before the panel heading mark the focused area.
Opening Calendar starts with the calendar focused.
In the entries list, Up/Down selects an entry without changing the date.
Enter edits that entry, or does nothing when the list is empty.
Saving or canceling an edit restores focus to that area.

The focused entries list highlights the selected row across the full width.
Compact lists use `Dur.` for the Duration heading.
The Project column shows the project name.
On narrow terminals, Shift+Left/Right scrolls the columns while the list has focus.
The `↔` beside the entry counter indicates that some columns need horizontal scrolling.

| Key | Action |
| --- | --- |
| Left/Right | Select the previous/next day. |
| Up/Down | Move one week when the calendar has focus. Select an entry when the list has focus. |
| Tab or Shift+Tab | Switch focus between the calendar and entries list. |
| Shift+Left/Right | Scroll the columns when the entries list has focus. |
| Shift+Up or Page Up | Select the previous month. |
| Shift+Down or Page Down | Select the next month. |
| `t` or Home | Select today. |
| Enter | Edit the selected entry. Add one on an empty day when the calendar has focus. |
| `a` | Add an entry on the selected day. |
| `j`/`k` | Select the next/previous entry on that day. |
| `d` or Delete | Request deletion. |
| `v` | Open Entries. |

## Entry forms

Each entry belongs to a project and one day.
Times use 24-hour `HH:MM` format.
With a time interval selected in Settings, Left decreases a selected time and Right increases it.
This control applies to start and end times in entry forms, defaults, and table cell editors.
Off permits manual time entry.
With Off selected, use Tab to select Start or End.
Press Enter to highlight the current time for replacement.
Type the new time as `HH:MM`.
Enter does not save the form while a manual time has focus.
To keep the current time, press Tab without typing.
For individual corrections, use Left/Right and Backspace, or Ctrl+U to clear text before the cursor.
To save the form, select Save with Tab, then press Enter.
Steps preserve existing minutes and stop at `00:00` or `23:59` without changing the date.
The end must follow the start on the same day.
Overnight intervals and `24:00` are invalid.
Comments contain up to 1,000 characters on one line.

Your entries cannot overlap on the same day.
Adjacent intervals can share an end and start time.
Other users can record time during the same hours.
Durations include the full interval without automatic break deductions.

New entries use your default project, end time, and comment.
On an empty day, the start uses your default.
Otherwise, the start uses the latest loaded end time for that day, across all projects.
Press `r` before adding time recorded in another session.
If the suggested start reaches the default end, the form selects End for correction.

A valid new entry starts on Save.
Press Enter to save unchanged defaults.
If no default project exists, the form selects the first project.
Existing entry edits retain their recorded times.

Use Tab/Shift+Tab to select fields or buttons.
Ctrl+U deletes text before the cursor.
Enter saves when Save or a text field other than a manual time has focus.
Enter on Cancel, or Esc outside the project picker, cancels the form.

### Project picker

The field stays collapsed until selected and opened with Enter.
The list shows customer and project names without IDs.
It shows up to three choices and scrolls with the selection.
One or two choices use only that many rows.

| Key | Action while the picker is open |
| --- | --- |
| Up/Down | Select a project. |
| Enter | Apply the choice and close the picker. |
| Esc | Restore the previous choice and close the picker. |
| Tab/Shift+Tab | Apply the choice and move to another field. |

### Save errors

Invalid values keep the form open with an error message.
If another session changes the entry, Timme rejects the outdated revision.
Cancel the form.
Press `r` to refresh.
Open the entry again.

## Entries

Entries shows the selected month's records in date and start-time order.
The columns are Project, Start, End, Comment, and Date.
Date remains the rightmost column.

| Key | Action |
| --- | --- |
| Left/Right | Select a column. |
| Up/Down | Select a row. |
| Home/End | Select the first/last row. |
| Ctrl+F/Ctrl+B | Move forward/backward by the number of visible rows. |
| Tab/Shift+Tab | Select the next/previous field. |
| Enter | Edit the selected cell. |
| `a` | Add a draft after the selected row. |
| Ctrl+S | Save the selected draft. |
| Esc | Request draft discard outside cell editing. |
| `d` or Delete | Request deletion. |
| Shift+Up or Page Up | Select the previous month. |
| Shift+Down or Page Down | Select the next month. |
| `t` | Select the current month. |
| `v` | Return to Calendar. |

A draft is a row that Timme does not yet store.
It uses the defaults and suggested start time described above.
Its date matches the selected row, or the calendar day if the table is empty.
The Project column marks it with `+`.
Save or discard the draft before adding another row or changing months.

Enter opens the selected cell for editing.
With a time interval selected, time cells use Left/Right.
With Off selected, they use a text editor.
Project cells use the project picker.
Dates use `YYYY-MM-DD`.
Tab/Shift+Tab applies the value and edits the next/previous field in the same row.
Esc cancels the current cell edit.
For saved rows, Enter saves the complete entry.
For drafts, Enter applies the cell value and Ctrl+S saves the row.

If validation fails, Timme retains the draft or editor.
A saved entry stays selected after a date change moves it to another month.

## Customers, projects, and IDs

All users share customers and projects.
Any authenticated user can add, edit, or delete them.
Customer names are unique without regard to ASCII letter case.
Project names follow the same rule within their customer.
Names contain up to 120 characters.

Customers, projects, and users receive random four-character reference IDs.
A reference ID identifies a record without changing its database key or username.
IDs accept one to four letters A–Z or digits 0–9.
Saving converts lowercase letters to uppercase.
IDs are unique within each record type.
Editing an ID preserves existing references and ownership.

In Customers or Projects, press `a` to add a record.
Use Up/Down to select an existing record.
Press Enter to edit its name or ID.
Project forms also select a customer with Left/Right.
Use Tab to select the ID field.
Ctrl+U clears its current value.
Enter saves and Esc cancels.

Project forms also contain an optional Contact field.
It accepts up to 120 characters on one line, such as a name, email address, or phone number.
Saving trims leading and trailing spaces.
Clear the field to delete a saved contact.
Contacts belong to the shared project.

The Projects list shows contacts without opening a form.
Long names and contacts end with an ellipsis when they exceed their column width.

Changes reach other sessions when they change views or refresh with `r`.

## Deletion

Every deletion opens a modal, a dialog that blocks the underlying view.
Draft discard uses the same flow.
Cancel has focus first.

1. Press `d` or Delete to request deletion.
2. Use Tab, Shift+Tab, Left, or Right to select Delete or Discard.
3. Press Enter to accept the selected action.

Enter on Cancel, Esc, or `n` cancels.
The `y` key accepts deletion directly.
The modal blocks navigation and other actions.

A customer with projects cannot be deleted.
A project with any user's time entries cannot be deleted, regardless of date.
Deleting an empty project sets matching default projects to None.
Start times, end times, and comments in those defaults remain unchanged.

## Settings

Settings contains a separate menu with `1 Entry defaults` and `2 User`.
Workspace option `5` opens this full-screen menu with Entry defaults selected.

| Key | Action in the Settings menu |
| --- | --- |
| `1` | Edit Entry defaults. |
| `2` | Edit User. |
| Up/Down | Select a page. |
| Tab/Shift+Tab | Select the next/previous page. |
| Enter | Edit the selected page. |
| Esc | Return to Workspace. |

Selecting either item opens its edit form directly.
Saving, Esc, or the Cancel button returns to Settings with the same item selected.
Save errors keep the form open with its current values.
Esc in an open dropdown restores its previous choice and closes the dropdown.
Press Esc again to cancel the form.

Entry defaults contain a project, start, end, and comment.
Initial values are None, `08:00`, `17:00`, and an empty comment.
Defaults can use None before any projects exist.
Changing defaults does not change saved entries.

The User page contains your user ID, time interval, and fixed SSH username.
Only you can change your user ID and time interval.
Changes preserve your entries, defaults, and SSH identity.

The time interval defaults to Off for manual time entry.
The other choices are 10, 15, 30, or 45 minutes, and 1 hour.
It controls the Left/Right step for every start and end time editor.
Changing it does not round saved times.

To change the interval:

1. Select Settings (`5`) in Workspace.
2. Press `2` in the Settings menu to edit User.
3. Press Tab to select Interval.
4. Press Enter to open the dropdown list.
5. Use Up/Down to select a value.
6. Press Enter to close the list.
7. Press Tab to select Save.
8. Press Enter to save and return to Settings.

Esc in the dropdown restores the previous choice.
Tab or Shift+Tab closes the list and selects another field or button.
Esc outside the list cancels the form.

The server timezone selects the initial calendar date.
Recorded times are local clock values without timezone conversion.

## Reports

Reports show your own time, with a duration and entry count for each row.
Workspace option `6` opens the Reports menu.
Use Up/Down and Enter, or the report number, to open a report.
The header shows your user ID.
Project and customer rows also show their IDs.

| Menu item | Rows | Period |
| --- | --- | --- |
| `1` Year | One total. | Selected year. |
| `2` Month | Each month, including empty months. | Selected year. |
| `3` Day | Each day, including empty days. | Selected month. |
| `4` Project | Each project with time. | Selected year. |
| `5` Customer | Each customer with time. | Selected year. |

Esc returns to the Reports menu to select another report.
Esc from that menu returns to Workspace.
Shift+Up/Shift+Down selects the previous/next period.
Page Up/Page Down provides the same period controls.
Up/Down selects rows, and Home/End selects the first/last row.
Press `r` to refresh.

Reports initially use the year and month selected in Calendar.
The total includes rows outside the visible area.

To save entries as CSV or an uppercase text report, use the [SSH export command](exports.md).
