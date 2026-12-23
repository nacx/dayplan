# Android task detail (rename, notes, subtasks, links, repeat, reminders)
Source: mobile roadmap feature 16 ("Notes, links, subtasks, series"); deferrals from android-today (nothing
expands), android-editing (rename), android-alarms (setting reminders) · Size: large · Format: full

## Problem
On the phone, a row shows that a task has notes, links, subtasks, a repeat cadence or a reminder, but none of
them can be opened or changed. The task can't be renamed, and subtasks can only be made by dragging existing
tasks. All of this needs the Mac today. The phone's core already holds the data and the planner API already
has every write. What's missing is a place on the phone to read and edit it.

## Goals
- A **task detail** that a tap on a row opens. It holds everything the action sheet holds today, plus the
  editors below, so no task edit needs the Mac.
- **Rename** the task.
- **Notes**: read rendered Markdown and edit the text, at Mac parity.
- **Subtasks**: list, add, rename, complete, reorder and delete them.
- **Links**: see the four link groups, add links with a search picker, unlink, and follow a link to the other
  task's detail.
- **Repeat**: make a task repeat with the Mac's six cadences, change the cadence, stop repeating.
- **Reminders**: set one with the Mac's presets or a custom date and time, change it, remove it. Setting one
  is the natural moment to ask for notification permission.
- Each edit shows on the next frame and survives a restart. It syncs like any other phone edit.
- The same TalkBack support and speed budgets as the rest of the app.

## Non-goals
- Editing one occurrence of a series apart from the rest ("this one only"). The core has no such rule, and a
  cadence change applies to the series, as on the Mac.
- Undo for anything except deletes (settled in android-editing): rename, notes, links, repeat and reminders
  get no snackbar.
- A link "reason" field. The reason a task is blocked stays its Blocked status note, set from the status
  list as today.
- New core rules or limits. Every rule (title length, notes size, cycles, nesting depth, cadences, reminder
  times) is the core's existing rule. The phone only reflects it.
- Rich-text editing of notes, or images and attachments in notes.
- Two levels of subtasks. There is still one level.
- E2E encryption (17), cloud worker (18), widget (dropped).

## Users & scenarios
One person using their own planner on a Mac and an Android phone (OnePlus Nord 4) that sync with each other.
- On the train, they open a task to read the meeting notes they wrote on the Mac, and tick two checklist
  items.
- They capture a task on the phone, then split it into three subtasks.
- They see the blocked glyph on a row, open the task, see what it's blocked by, and follow the link to the
  blocker.
- They set "Water plants" to repeat every 3 days, and add a reminder for tomorrow at 09:00.
- They fix a typo in a title.

## Behavior

### Opening and closing the detail
- **A tap on a row opens that task's detail.** This applies anywhere a row shows: Day, Week (agenda), and the
  list below an open month grid. A long-press released without moving opens it too (this replaces the action
  sheet). The status check and the subtask chevron keep their own actions. Swipes and drags are unchanged.
- The detail **replaces the action sheet**. Everything the sheet offered is in it: the 7 statuses (with the
  optional status note for Blocked, Feedback, Review and Follow-up), priority, "Move to day…" and Delete. Each
  behaves as it does in the sheet today.
- Its visual form (a sheet, an inline expansion, or a full screen) is a design choice made from the
  prototype. Whatever form, it opens with a single tap and needs no confirm or save button.
- **Back** (system back or gesture, or the detail's own close control) closes it. If it was reached by
  following a link, Back returns to the previous task's detail instead (see Links). While the keyboard is
  open, the first Back closes the keyboard, as Android does.
- A subtask row opens the subtask's own detail. It has no Subtasks or Repeat section, because subtasks can't
  have either.
- The list behind the detail stays as it was (same day or week, same scroll position). Edits made in the
  detail show in the list as soon as it is visible again.
- When the app returns to the foreground, an open detail stays open on its task. The view behind it follows
  the existing foreground rule (it shows today). A reminder notification tap closes any open detail and
  reveals the task as android-alarms does.

### Detail contents (top to bottom; the visual grouping is the design's)
1. Title (editable)
2. Status (7 statuses) and status note, priority
3. Notes
4. Subtasks (top-level tasks only)
5. Links
6. Repeat (top-level tasks only)
7. Reminder
8. Move to day… (unfinished tasks only), Delete

A completed task's detail shows every section. Its Repeat and Reminder sections are read-only, since the core
refuses those writes for done tasks. A cadence a completed task already has still shows, and so does a
reminder.

### Rename
- The title is an editable text field in the detail. The edit is saved when the field loses focus or Enter
  (IME Done) is pressed. It can't hold a newline: Enter saves instead.
- The title is trimmed. If the trimmed title is empty, the field reverts to the saved title and nothing is
  sent. The limit is the core's 1,000 characters (code points). The field stops input past that, so the
  core never refuses a length.
- The row shows the new title on the next frame.

### Notes
- When the detail opens, it shows the task's full notes **rendered as Markdown**, sanitised as on the Mac
  (headings, emphasis, lists, task-list checkboxes, code, quotes, links). A task with no notes shows an empty
  "Add notes" placeholder.
- **A tap on the rendered notes edits the raw text**: a multi-line field with the keyboard and the caret.
  **Edits save as you type** (autosave; no save button). Leaving the field (Back or a tap elsewhere in the
  detail) shows the rendered notes again.
- In the rendered notes:
  - A tap on a web link (http, https or mailto) opens it outside the app (browser or mail app). Other link
    schemes are not tappable.
  - A tap on a task-list checkbox toggles that line (`- [ ]` ↔ `- [x]`) and saves it, without entering edit
    mode.
- Clearing the notes leaves the task with no notes. The row's notes glyph goes away.
- The size limit is the core's 100,000 characters (code points). The field stops input past it.

### Subtasks (top-level tasks only)
- Lists the task's subtasks in their order. Each has the status check (the row's same tap cycle: To do → In
  progress → Done → back) and its title. Completed subtasks show according to the list's "show completed"
  choice, as in the day list.
- **A tap on a subtask's title renames it in place**, with the same rules as Rename.
- **"Add subtask"** sits at the end of the list. It is a line that takes a title: Enter adds the subtask at
  the end of the list and keeps the line open for the next one, and an empty line adds nothing. It is
  offered only when the parent isn't completed (the core's rule). Adding sets only the title, as the entry
  bar does.
- **A drag (long-press then move) reorders subtasks within the detail.** The landing spot is shown the same
  way as android-polish's list drag (the dragged item doesn't cover it). A drag can't take a subtask out of
  the parent, or into another task: that stays in the day list.
- **Deleting a subtask** is a swipe left on it, with the existing 8 s Undo snackbar. A swipe right toggles
  Done, as on a row.
- A subtask row in the detail also opens that subtask's own detail. Exactly how a tap on the title (rename)
  and opening are told apart is a design choice: for example, a chevron or an "open" control. Both must be
  possible.

### Links
- The links show in four groups, each listed only when it isn't empty: **Blocked by**, **Blocks**, **Depends
  on**, **Needed by**. Each link shows the other task's title, its status (completed ones dimmed), and its day
  when it differs from the shown day. An unfinished blocker (a Blocked by link to an unfinished task) is
  emphasised, as on the Mac.
- **Each link has an unlink control.** Unlinking removes the link at once, with no confirmation and no undo.
- **A tap on a link opens the other task's detail.** Back returns to the task it came from, one step per
  Back, through any chain followed.
- **"Add link"** opens a picker in place:
  - A switch picks the kind: **Blocked by** (default) or **Depends on**.
  - A search field filters by title across days, closest days first, at most 20 results. With an empty
    query it lists the shown day's tasks.
  - The task itself never appears, and neither do subtasks or completed tasks (amended at design: the
    core's and the Mac's candidate set; existing links to them still show in the groups). Candidates that would create a cycle show disabled, with a reason
    ("would create a loop").
  - Picking a candidate links it with the chosen kind, and the picker stays open for more. Picking one that
    is already linked unlinks it (Mac parity), and its entry shows whether it is linked. Picking an existing
    link of the other kind replaces it with the chosen kind (the core's rule).
  - Back or a close control closes the picker.
- The row's link and blocked glyphs follow the links on the next frame.

### Repeat (top-level tasks only)
- Shows the cadence in the app's existing text (as the row's `↻` label), or "Doesn't repeat".
- Editing offers the Mac's six kinds:
  - **Daily** and **Weekdays** apply at once.
  - **Weekly on…** takes weekday toggles (at least one).
  - **Every N days** takes N from 1 to 365.
  - **Every N weeks** takes N from 1 to 52.
  - **Monthly on day…** takes a day from 1 to 31.

  The last four need a Set (or Enter) to apply. Values outside the ranges can't be entered, or keep Set
  disabled.
- A repeating task opens with its cadence and values filled in, and offers **Stop repeating**, which stops
  the series (the core's rule).
- A cadence change applies to the series, as on the Mac.
- Not offered for subtasks. Read-only for completed tasks.

### Reminder
- Shows the reminder's full date and time ("Tue, 8 Dec at 09:00", 24 h, the phone's locale), or "No
  reminder".
- Setting or changing one offers:
  - **Presets**, each showing its time:
    - **In 1 hour**: now + 60 min, seconds dropped.
    - **Later today**: today at 18:00, offered only before 17:00.
    - **Tomorrow**: 09:00.
    - **Next week**: next Monday at 09:00, or 7 days ahead on a Monday.
  - **A custom date and time**: a month calendar and a 24-hour time, with −15/+15 min steps. The time
    starts at the current reminder's, or 09:00. **Set** applies it only when it is after the current
    minute. Otherwise Set is disabled and the editor says the time is in the past.
  - **Remove reminder**, when the task has one.
- A pick applies at once and closes the editor.
- **Permission.** When a reminder is set and the phone has never asked for notification permission
  (Android 13+), it asks then, in the foreground. If notifications are denied or off, the reminder is still
  saved (the Mac and other devices still notify), and the Reminder section shows the existing quiet note
  that reminders won't notify on this phone, with its Settings action. The android-alarms first-reminder
  prompt is not shown a second time.
- Setting, changing or removing a reminder re-arms the phone's wake-up as any reminder change does
  (android-alarms).
- Not offered for completed tasks (read-only).

### Delete from the detail
- Delete closes the detail and deletes the task (with its subtasks). The existing 8 s Undo snackbar shows.
  Undo brings it back as today.

### Saving, sync and conflicts
- Every edit in the detail appears on the next frame (optimistic), before the core confirms, as for the
  phone's existing edits. If the core refuses an edit, the detail and the list show the core's state and the
  existing quiet notice "Couldn't save: <reason>" (amended at design: the existing notice).
- While the detail is open, changes from sync (or from another part of the app) to the same task show live
  in every section **except a field being edited**. A title or notes field with the caret in it keeps the
  user's text. Their next save writes it, and the last write wins, as the core's sync does.
- If the task is deleted elsewhere while its detail is open, the detail closes and a quiet notice says
  "This task was deleted". If it is completed elsewhere, the detail stays open and its sections update (for
  example, Reminder becomes read-only).
- Following a link to a task that has been deleted closes nothing: the link simply no longer shows.

### TalkBack
- Each row's click action is labelled "Open details". The existing custom actions stay.
- Section names are headings: Notes, Subtasks, Links, Repeat, Reminder.
- Each link reads its group, title, status and day ("Blocked by: Buy paint, open, Thursday"). Its unlink
  control reads "Unlink <title>", and opening it reads "Open <title>".
- A subtask reads like a row, with custom actions for "Rename", "Delete", "Move up" and "Move down"
  (reordering without dragging).
- Rendered notes: links and checkboxes are focusable on their own. A checkbox reads its line text and
  checked state, and its action toggles it. "Edit notes" is an action on the notes block.
- Reminder presets read their label and time ("Tomorrow, 09:00"). The disabled Set states why.
- Candidates in the link picker that would create a cycle read as disabled, with the reason.

### Motion and speed
- With "Remove animations" on, the detail opens and closes with no animation, and following a link switches
  with no slide.
- **The detail shows within 100 ms of the tap**, with its notes rendered, for notes up to 10,000 characters,
  and within 300 ms at the 100,000-character limit. This uses ~1,000 tasks, on the benchmark build, measured
  end to end as AC-24 of android-calendar.
- **An edit in the detail shows on the next frame** (≤ 16.7 ms), timed in-app (EditTiming). This covers
  rename, a checkbox toggle, a subtask check, add or reorder, link or unlink, a repeat change, and a reminder
  set or clear.
- **Link search results show within 100 ms** of a keystroke with 10,000 tasks.
- Typing in the notes field keeps up with input: no dropped keystrokes, with the field's text never behind
  the IME at 100,000 characters.

## Acceptance criteria
- **AC-1** Tap opens the detail
  Given Day on today with task T, When T's row is tapped, Then T's detail shows its title, status, priority,
  notes, subtasks, links, repeat, reminder, "Move to day…" and Delete. When Back is pressed, Then the list
  shows again at the same scroll position. The same holds for a row in Week and for a long-press released
  without moving. Tapping the status check still cycles the status, and the chevron still collapses, without
  opening the detail.
- **AC-2** The detail does what the sheet did
  Given T's detail, When a status (Blocked with note "waiting on Ana"), a priority, "Move to day…" (to the
  24th) and Delete are used in turn (on fresh tasks), Then each has the same result the action sheet had
  (android-editing AC-5…AC-12 and android-calendar AC-18 hold through the detail). Delete closes the detail
  and Undo restores the task.
- **AC-3** Rename
  Given T titled "Buy pant", When the title is changed to "Buy paint" and Done is pressed, Then the row
  reads "Buy paint" at once and after a restart, and the Mac (another client) sees it. When the title is
  cleared and focus leaves, Then it reverts to "Buy paint" and nothing is saved. The field accepts at most
  1,000 characters and no newline.
- **AC-4** Notes are rendered
  Given T with notes "# Plan\n- [ ] call\n- [x] book\n**bold** [site](https://example.com)" set from another
  client, When T's detail opens, Then the notes show a heading, two checkboxes (one checked), bold text and a
  link, not the raw Markdown. A task with no notes shows "Add notes".
- **AC-5** Notes autosave
  Given T's detail, When the notes are tapped and "Line one" is typed, Then the field shows the raw text and
  the notes are saved without any save action: another client reads "Line one" while the field is still
  open, and after a restart. When the field is left, Then the rendered notes show. When the notes are
  cleared, Then the row's notes glyph disappears.
- **AC-6** Checkbox toggle and links in notes
  Given T's rendered notes with "- [ ] call", When the checkbox is tapped, Then the stored notes read
  "- [x] call" and the detail stays in rendered mode. When the "site" link is tapped, Then an intent to view
  https://example.com is sent outside the app. A `javascript:` or `file:` link is not tappable.
- **AC-7** Subtasks: add and rename
  Given top-level task P with no subtasks, When "Add subtask" gets "A", Enter, "B", Enter, Then P has
  subtasks A, B in that order, the line is still open, and the day list shows P with "0/2". When A's title
  is tapped and changed to "A1", Then the subtask reads "A1". Given a completed P, Then no "Add subtask" is
  offered.
- **AC-8** Subtasks: complete, reorder, delete
  Given P with subtasks A, B, C in its detail (completed tasks shown; amended at build: the detail's
  subtasks follow the list's "show completed" choice), When A's check is tapped twice, Then A is Done and P shows
  "1/3". When C is dragged above B, Then the order is A, C, B in the detail and in the day list. When B is
  swiped left, Then B is deleted and Undo restores it in place. A drag can't move a subtask outside P.
- **AC-9** Subtask detail
  Given P with subtask A, When A's row is tapped in the day list (or A is opened from P's detail), Then A's
  detail shows with no Subtasks and no Repeat section.
- **AC-10** Links are listed in their groups
  Given T blocked by unfinished U (Thursday), blocking V, depending on completed W, and needed by X, When T's
  detail opens, Then it shows Blocked by U (emphasised, "Thursday"), Blocks V, Depends on W (dimmed), and
  Needed by X. A task with no links shows no groups and offers "Add link".
- **AC-11** Add and remove links
  Given T and U on today and Y on Friday, When "Add link" is opened, Then with an empty query today's tasks
  are listed (T itself is not). When "Y" is searched and picked with Blocked by selected, Then T is blocked
  by Y, the picker stays open, and T's row shows the blocked glyph. When U is picked with Depends on, Then T
  depends on U. When Y is picked again, Then the link is removed. When a link's unlink control is tapped,
  Then that link is gone at once and after a restart.
- **AC-12** Cycles are refused in the picker (amended at build: a pair has one link, so a loop needs three tasks)
  Given A blocked by B and B blocked by C, When C's detail opens "Add link" and searches "A" with Blocked by
  selected, Then A is listed disabled with "would create a loop" (C blocked by A closes A ← B ← C ← A), and
  picking it does nothing. Picking a task already linked the other way replaces that link (the core's rule).
- **AC-13** Following links
  Given T blocked by U, and U blocked by V, When U is tapped in T's detail, Then U's detail shows. When V is
  tapped there, Then V's detail shows. Back shows U, Back shows T, and Back closes the detail.
- **AC-14** Repeat: set, change, stop
  Given top-level unfinished T, When Daily is chosen, Then T shows "↻ Daily" in the detail and on the row.
  When "Every N days" with 3 is set, Then it reads the 3-day cadence. When "Weekly on…" with Mon and Thu is
  set, Then it reads that cadence. When Stop repeating is chosen, Then T shows "Doesn't repeat" and the row
  has no cadence. Values outside the ranges (0 or 366 days, 53 weeks, day 32, no weekday) can't be set. A
  subtask's detail has no Repeat section. A completed repeating task shows its cadence, read-only.
- **AC-15** Reminder presets
  Given the clock at Tuesday 22 Dec 2026 10:20, When T's Reminder editor opens, Then it offers In 1 hour
  (11:20), Later today (18:00), Tomorrow (09:00, Wed 23 Dec) and Next week (09:00, Mon 28 Dec). When
  Tomorrow is picked, Then T's reminder is 23 Dec 09:00, the detail reads it, the row shows the reminder
  chip, and the editor closes. At 17:30, Then Later today isn't offered.
- **AC-16** Custom reminder, change and remove
  Given T with a reminder at 23 Dec 09:00, When the editor opens, Then the custom time starts at 09:00. When
  30 Dec and 14:15 (by +15 steps from 14:00) are set, Then the reminder is 30 Dec 14:15. When a past time
  today is entered, Then Set is disabled with a "time is in the past" hint. When Remove reminder is chosen,
  Then T has no reminder and the row's chip is gone. A completed task's Reminder section is read-only.
- **AC-17** Setting a reminder asks for permission
  Given Android 13+ and notification permission never asked, When a reminder is set in the detail, Then the
  system permission prompt shows (once). When it is denied, Then the reminder is still saved, and the
  Reminder section shows the quiet note with its Settings action. Given notifications already granted, Then
  no prompt shows.
- **AC-18** A reminder set on the phone notifies
  Given notifications allowed, When a reminder is set for 2 minutes ahead in the detail, Then the phone's
  wake-up is re-armed for it, and the reminder notification shows at that minute (android-alarms delivery).
  When it is removed before then, Then no notification shows.
- **AC-19** Live updates while open
  Given T's detail open, When another client renames T, adds a subtask and sets a reminder, and it syncs,
  Then the detail shows all three without any user action. Given the caret in T's notes with unsaved typing,
  When another client changes T's notes, Then the field keeps the user's text, and the next keystroke saves
  it (last write wins).
- **AC-20** Task deleted or completed elsewhere
  Given T's detail open, When another client deletes T, Then the detail closes and "This task was deleted"
  shows. Given T's detail open, When another client completes T, Then the detail stays open, and Repeat and
  Reminder become read-only.
- **AC-21** Refused edit
  Given T's detail, When an edit is refused by the core (e.g. a link that became a cycle meanwhile, or a
  reminder whose minute passed), Then the detail shows the core's state and the existing "Couldn't save: <reason>" notice (amended at
  design).
- **AC-22** Foreground and notification tap
  Given T's detail open, When the app goes to the background and returns, Then T's detail is still open.
  Given T's detail open, When a reminder notification for another task S is tapped, Then the detail closes,
  and S is revealed as in android-alarms.
- **AC-23** TalkBack
  Given TalkBack, Then:
  - a row's click action reads "Open details";
  - the section names are headings;
  - a link reads its group, title, status and day, with "Unlink <title>" and "Open <title>";
  - a subtask offers Rename, Delete, Move up and Move down actions, and Move up/down reorder it;
  - a notes checkbox reads its text and state and toggles;
  - a reminder preset reads its label and time;
  - a cycle candidate reads as disabled, with its reason.
- **AC-24** Reduced motion
  Given "Remove animations" on, When the detail opens or closes, or a link is followed, Then it shows with no
  animation.
- **AC-25** Speed
  Given ~1,000 tasks on the benchmark build, Then a tap shows the detail with rendered notes within 100 ms
  for notes of 10,000 characters, and within 300 ms for 100,000 characters (end to end). Each edit listed
  under Motion and speed composes within 16.7 ms, timed in-app (EditTiming). Given 10,000 tasks, link
  search results show within 100 ms of a keystroke.
- **AC-26** Edits sync to the Mac
  Given a paired Mac, When the phone renames T, edits its notes, adds a subtask, links it, sets a cadence
  and a reminder, Then after a sync the Mac (core) holds every change with the same values.

## Edge cases & errors
- Title or notes at the size limit: the field stops input (AC-3). The core never refuses on length.
- Empty title: reverts (AC-3). Empty notes: no notes (AC-5).
- A reminder minute that passes while the editor is open: Set disables when the minute passes. A race with
  the core is AC-21.
- Link to a task on a far day: the picker's search covers all days (AC-11). The link shows its day (AC-10).
- Cycle created meanwhile by sync: AC-21.
- A parent completed elsewhere while "Add subtask" is open: the core refuses the add, AC-21. The line then
  hides.
- Following links in a loop of Depends on (allowed by the core): the Back stack grows one step per follow.
  Back always unwinds one step. There's no limit beyond memory, so nothing new is needed.
- The task moves to another day (from the Mac) while its detail is open: the detail stays open. The list
  behind follows its own rules.
- A notes link with an unsupported scheme: not tappable (AC-6).
- Monthly on day 31 in short months: the core's existing rule. Nothing new.
- Notifications denied: AC-17. Exact alarms not allowed: android-alarms' existing quiet note. Nothing new.
- The detail of a carried-over task: same as any task. Its day is its own day, not today.
- Midnight passes while the detail is open: "Later today" and the presets recompute when the editor opens
  (AC-15 with a clock).

## Open questions
- None. The visual form of the detail (sheet, inline or full screen), the subtask open-vs-rename affordance,
  and the editors' look are design choices for the prototype (3+ options, user picks).

## Rollout & migration
- No data migration, and no new core or API behaviour is expected. Every write already exists in the planner
  API, and the design confirms this. If design finds a missing read (the day view omits notes bodies), it is
  added additively.
- The action sheet is removed and its content moves into the detail. android-editing's and
  android-calendar's sheet device tests are re-targeted at the detail, with the same assertions (AC-2).
- Ships in the next phone build. No flag.

## Observability & success metrics
- A refused edit logs once at warn level, with the edit kind and the core's error code (no titles or notes
  text).
- The permission prompt's outcome from the Reminder section logs once at info level (granted or denied).
- Success: no task edit needs the Mac (the user's judgement after a week of use). The detail opens within
  the AC-25 budget on the Nord 4 (human check).

## Security & privacy considerations
- Notes Markdown is rendered with the same sanitising rules as the Mac. There is no HTML passthrough and no
  script. Only http, https and mailto links open, and they open through an explicit outside-app intent,
  never inside a webview in the app.
- No titles or notes text in logs.
- Notification permission is asked only in the foreground, from the user's own action.
