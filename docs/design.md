# Visual design

Minimal but beautiful (tenet 11). Tokens live in [`ui/src/styles/tokens.css`](../ui/src/styles/tokens.css);
components use tokens, never raw values.

- **Type.** System font only (SF Pro on macOS); no web fonts. Base 14 px, line height 1.45; day
  headings 22 px / 600. Text is the interface: metadata never competes with titles. Code and the
  raw notes being edited use the system monospace (`--font-mono`).
- **Space.** 4 / 6 / 10 / 16 / 32 px scale. Rows breathe; the list is centred with a max width
  of 720 px so lines stay readable. The week and month grids are the exception: seven columns
  need the width, so they use the whole window.
- **Layout ("Command").** A command bar on top is the brightest surface: typing adds a task, a
  leading `/` filters the list in place. Below it, a small uppercase date header with the counts
  ("5 open · 1 in progress · 2 done", in progress shown even at 0) and a filter icon, then the
  rows; the icon opens the filter strip (below) between the header and the rows. A click in the space below the rows opens the in-place
  new-task line at the end of the day, as a click on a week or month cell's empty area does (not
  while the `/` filter is on). Hovering that space, in every view, shows a faint "+ Add a task"
  where the line will open, the plus in the accent. A small round `?` in the window's bottom-right corner (or
  the `?` key) shows the view's keyboard shortcuts in a popover, grouped by purpose; it doesn't
  take the keys, so the view keeps working while it shows. Beside it, a round button with the
  theme's glyph (half circle, sun or moon) opens the Appearance menu: System, Light or Dark, a tick
  on the current one, and System's row saying what macOS shows now. It takes the keys while open
  (↑↓, Enter, Esc), like the status menu. "N done" is the
  show-completed toggle: a dotted underline at rest, the accent while completed tasks show.
- **Filter strip** ([ADR 0047](adr/0047-unified-task-filters.md)). Hidden at every start; the
  filter icon (a funnel) after "N done" shows and hides it, and while a filter is on the icon is the
  accent with the number of chosen values, so filtering shows even with the strip hidden. The strip,
  zeros included: the four priority dots, a hairline, then the seven statuses as their 13 px check
  glyphs (To do … Blocked, Done), each with its count, and "Clear ✕" at the end (disabled while
  nothing is chosen). A click (or `3` `2` `1` `0` for the priorities) toggles a value in or out:
  both groups are multi-select, a task matching any chosen value of a group and every group. The
  chosen values are quiet `--surface-selected` pills and, while a group has one, its others fade.
  Each count says what choosing that value would add: a group's counts apply only the other
  group. Blocked also matches a task an unfinished prerequisite blocks; Done shows completed tasks
  whatever show completed is. A row that stops matching stays for the grace period, then hides; a
  task added while filtered takes no filter value and stays shown until the day or period
  changes.
- **Color.** Graphite neutrals, one orange accent, light and dark themes. The theme follows macOS
  (System, the default) or is forced from the Appearance menu; it applies at once to the content
  and the native window (backdrop, title bar, traffic lights), is remembered, and choosing System
  says so with the quiet notice "Theme: System" ([ADR 0027](adr/0027-theme-choice.md)). Hover is a tint, not a border; the selected row is a tint plus a short
  accent bar. No focus rings on the bar, rows, title edits or notes: the caret is the cue.
  Completed tasks get a toned-down orange check and a grey (still readable) title.
- **Glyphs.** Priority, phase, blocked, carried-over and links are small, quiet glyphs beside the
  title, never badges with text (the repeat cadence, below, is the one short label). The row's
  actions are glyphs too: a chevron for the notes disclosure and a trash can for delete. Link
  glyphs are colored: rose for blocked (`--link-blocked`) and blue for linked (`--link-linked`); a
  task with no links shows a faint link glyph on hover and selection. The link glyph opens the link
  popover, like `l`. The repeat glyph stays quiet (`--text-muted`), like the other row glyphs.
- **Reminder.** A task's reminder is a small chip at the row's right edge, before the
  disclosure: the time on a faint `--chip` fill ("09:00"; the weekday within the next six days,
  "Tue 09:00", else the date, "Dec 15, 09:00"), in the accent within the next hour. With no
  reminder, a quiet 14 px bell (`--glyph`) shows in the same spot on the row the user is on or
  hovers, so setting and changing a reminder are the same click. Completed tasks show neither.
  The expanded row adds a line with the full date and time and Change / Remove, or "Add
  reminder".
- **Status.** A task is To do, In progress, Waiting for feedback, Waiting for review, Needs
  follow-up, Blocked or Done, one at a time ([ADR 0025](adr/0025-status-notes-and-reopen-restore.md)).
  The check shows it: empty for To do, a half fill for In progress, a tick for Done, for the three
  waiting statuses their own glyph (a speech bubble, an eye, a return arrow) in a dashed muted
  check, and for Blocked the link blocker's circle-slash in a dashed rose check
  (`--link-blocked`). In progress, the waiting statuses and Blocked also show a short quiet tag
  after the title ("In progress", "Feedback", "Review", "Follow-up", and "Blocked" in rose). A
  click on the check cycles To do → In progress → Done, and from Done back to the status the task
  was completed from (from a waiting status or Blocked it starts the task); the other statuses are
  set from the status picker: Shift+S, a right-click (or Ctrl+click) on the check, or a click on a
  waiting or Blocked tag. The picker lists the seven statuses with their number keys and a tick
  on the current one: 1–7 choose at once, ↑/↓ and Enter choose, Esc closes. Choosing Blocked
  doesn't close it: it focuses the picker's note line ("What is it blocked on?"), where Enter sets
  Blocked with the note and Esc or a press outside sets it with none.
- **Status note.** Any status can carry one short line of note, e.g. "Review · Ana's review".
  It shows muted after the tag ("· " between them), or alone for To do and Done, truncated at
  about 34 characters; its full text is the tag's and the note's tooltip and the tag's
  accessible description, and a done row dims it with the row. Tab in the picker reaches the note
  line for the current status (below a separator), and a click on the note opens the picker
  there; Enter saves, and an empty line clears it. Changing the status clears the note (one undo
  brings both back); completing keeps it, and reopening restores the status with its note. The
  `/` filter doesn't match notes. Compact rows show the tag and note only when selected.
- **Priority.** A small dot after the title, the same size at every level: grey for low, amber
  for medium, red for high (`--priority-*`); no priority shows a faint ring on hover and selection.
- **Motion.** 120 ms for feedback, 160 ms for layout changes, `cubic-bezier(0.2, 0, 0, 1)`.
  Reorders and moves use FLIP, also across calendar cells; only `transform` and `opacity`
  animate, except the week's focus column (below). A page change (← / →, ‹ ›, a swipe) slides
  the old page out and the new one in over 160 ms. Motion turns off under
  `prefers-reduced-motion`.
- **Window.** Hidden title bar with translucent backdrop; the header is the drag region.
- **Window fit.** Each view has its own window size, applied on launch and on every switch of
  view (or to a month of another height), around the window's centre and inside the screen's
  visible area (never under the menu bar or the Dock), capped to it. A manual resize lasts until
  the next switch. Sizes ([`windowfit.ts`](../ui/src/lib/windowfit.ts)), in points:

  | View  | Size                                             | Why                                                      |
  | ----- | ------------------------------------------------ | -------------------------------------------------------- |
  | List  | 784 × 720                                        | the 720 px column and its gutters, no wide empty margins |
  | Week  | 1520 × 860                                       | narrow columns show about 15 characters of a title       |
  | Month | 1600 × (250 + 150 per week): 1000 or 1150 points | every week of a busy month, four rows each               |

  On a 14" or 16" MacBook (a 994 point visible area) a five-week month fits whole and a six-week
  one is capped, so its last week needs a scroll. A switch starts at the top of the new view,
  then brings the selected row into view.

- **Only the content scrolls.** The window never scrolls as a whole: the command bar (below the
  traffic lights), the header and the month's weekday row stay put, and so do the week's day
  headings. Only the content between them scrolls: the list's rows, the month's weeks, and each
  week column on its own (the busy focus column scrolls while the other days stay in place; the
  columns are as tall as the window allows). The content runs down to the window's bottom margin,
  where the Appearance button and the shortcuts `?` sit. A drag near a scrolling area's top or
  bottom edge scrolls it.

## Views

A glyph selector at the right of the header switches between
the day list, the week and the month, and the choice is remembered. It is three small icon
toggles (list, week and month glyphs, stroked like the row glyphs), not text tabs: the current
one is `--surface-selected` with the accent, the others muted with a hover tint. Their tooltips
name the key ("List view (L)"). In a grid, the header shows the period instead of the day: the
week's range ("Nov 30 – Dec 6, 2026") or, in the month, its title at 22 px / 600 with a muted
year. ‹ › step a whole week or month, and "Today" comes back to it. Every view shows the same
counts, over its day or period: the top-level tasks open, in progress and done (completed ones
counted whatever show completed is, the filters ignored).

- **Swipe paging.** A two-finger horizontal swipe turns one page (a day, a week or a month),
  however long or fast it is. The page follows the fingers, with its neighbour beside it, and
  snaps to the next page past 80 px, or springs back short of it. The next page needs a new
  swipe. A mostly vertical swipe scrolls as before, and a swipe never pages during a drag, over a
  focused text field or over a popover ([ADR 0021](adr/0021-swipe-paging.md)).

- **Month: soft cards.** Each day is a rounded card (`--radius-row`, `--surface`,
  `--card-shadow`) on the background, with a `--grid-gap` (6 px) between them. Weeks start on
  Monday; a narrow first column shows the ISO week number (`W49`) and weekday names head the
  columns. Weekend columns are narrower (0.7 against 1) and use the quieter `--surface-weekend`.
  Days of a neighbouring month are outlined cards with no fill and muted text; today's card has a
  1.5 px accent outline, an accent day number and a small uppercase "Today". The 1st names its
  month. A card shows at most four rows, then a "+N more" that expands that week in place. Month
  cards are denser than the week's columns, so a busy month fits a laptop screen: 22 px compact
  rows (one 18 px line beside the 17 px check, still a comfortable target), a tighter day heading
  and "+N more", about 150 px per busy week.
- **Week: the focus column.** The focused day's column is wide (`flex-grow` 3.2 against 1) on a
  raised `--surface` card with `--bar-shadow`, and shows full rows with their glyphs. The other
  six show compact rows and their open count in the day's heading. Columns are never capped.
  When the focus moves, the widths animate with `flex-grow` at 160 ms: a layout change the user
  asks for, and the one exception to "only `transform` and `opacity` animate". It snaps under
  reduced motion.
- **Compact rows.** Calendar cells (all of the month, the week's narrow columns) use one smaller
  line: the check, the title with an ellipsis, the priority dot when it is set, a ↻ glyph (no
  label) on a repeating task and the reminder chip when there is one. The other glyphs and the
  quiet actions show once the row is selected (the bell also while the row is hovered).
- **Twins.** A task carried over from an earlier day shows in its own day's cell and in today's
  (with the carried glyph); a task completed on a later day shows in both too. Only the one in
  its own day slides when tasks move.

## Notes

An expanded row starts with its status line: the status glyph and name (rose for Blocked) and the
status note as a quiet field ("What is it blocked on?" for Blocked, else "Add a note"), edited in
place like the title: Enter or leaving the field saves, Esc puts the note back. It never takes
the focus by itself; the notes below keep it.

A task's notes are Markdown ([ADR 0023](adr/0023-markdown-notes-and-external-links.md)). An
expanded row shows them rendered, in place, below the title; a click on the text or Enter edits
the raw text right there, and Esc or leaving the field renders them again. Blank notes are the
field, ready to type. The look is "the margin rule": a hairline under the check's centre runs
beside the notes and turns `--text-muted` while the raw text is edited (a neutral, not the
accent, which the selected row's bar already shows beside it), and the two swap with a
120 ms fade. The rendered notes are quiet prose in the row's 13 px type: headings of every level
in the date header's small uppercase label, links underlined with a faint line (the accent on
hover), and code in `--font-mono` on `--surface-hover`. Code blocks and wide tables scroll inside
the notes, so the row never widens. Checklist items use a smaller row check; ticking one flips
it in the notes and saves at once. Links open outside the app, in the browser or the app they
belong to, and the planner stays put; a link the app won't open shows as muted text. Raw HTML
shows as typed, and images never load: they show as links to their source.

## Subtasks

In the list, a task's subtasks ([ADR 0019](adr/0019-subtasks.md)) sit right below it, indented
one step (`--indent`), with a hairline guide beside them. A parent shows "done/total" after its
priority dot, a button that hides or shows its subtasks; a completed subtask hides like any
completed task but still counts. A key that can't act (Tab with nothing to nest under, `c` on a
task without subtasks) nudges the row: a short shake, or a still focus ring under reduced motion.
Week and month cells show top-level tasks only.

## Reminders

`r` on the selected task, or a click on its reminder chip or bell, opens the reminder picker
anchored to the row, on the shared popover ([ADR 0024](adr/0024-reminders-and-notifications.md)).
On top, the quick choices as a 2×2 grid of chips, each with its resulting time: In 1 hour, Later
today (18:00, gone from 17:00), Tomorrow (09:00) and Next week (Monday 09:00). The arrows move
between them, Enter or a click picks, and `1`–`4` pick directly. Below, a small month calendar
and a time field with −15 / +15 minute steppers set any date and time; Set (or Enter in the
field) works only for a time in the future. "Remove reminder" (or Backspace) clears it. A pick
closes the picker and leaves the focus on the row; Esc closes it without changes. When
notifications are off for dayplan, a one-line hint in the picker links to System Settings →
Notifications; reminders are set anyway, and there is never a modal.

At its time, a reminder is a macOS notification in the Alerts style: the task's title, and "Was
due 09:00" when it shows late (dayplan was quit or the Mac slept). A click brings the window to
the front on the list, on the day showing the task, with the task selected. Its Options offer
Snooze 10 minutes, 1 hour or Until tomorrow (09:00). Completing or deleting the task withdraws
it. dayplan asks for permission the first time a reminder is set, never at launch.

## Repeat

A repeating task ([ADR 0022](adr/0022-recurring-series.md)) shows its cadence right after the
title (and after the In progress tag) like that tag: a 12 px ↻ stroke glyph and a short label
(`↻ daily`, `↻ weekdays`, `↻ Mon Thu`, `↻ every 3d`, `↻ every 2w`, `↻ monthly 15`) in
`--text-muted`, always visible on full rows, done ones included. The label is a button that opens
the repeat popover. A non-repeating top-level task has a quiet ↻ glyph button among the row's
hover and selection controls instead; subtasks have neither, since only top-level tasks repeat.
Unselected compact rows show the ↻ glyph alone (the title ellipsizes first).

The repeat popover (`Shift+R`, or the row's ↻) is a narrow single column under the row: a header with
the current cadence ("↻ daily" or "Not repeating"), then the six kinds as a radio group (Daily,
Weekdays, Weekly on…, Every N days, Every N weeks, Monthly on day). Daily and Weekdays apply at
once; the others unfold a one-line editor under the kind (weekday toggles M T W T F S S, an N
stepper with − / +, a day-of-month field) with a **Set ↵** button, prefilled with the task's
current values (or its weekday, its day of month, N = 2). **Stop repeating** shows only on a
repeating task. Inside it: `1` Daily and `2` Weekdays apply, `3`–`6` open the other kinds' editors,
`↵` sets, `s` stops repeating, ↑ / ↓ move through the kinds, Tab cycles, and Esc closes with the
focus back on the row. The next occurrence appears when the current one is completed or deleted,
on its next cadence day, and undo removes it.

## Sync

Sync ([ADR 0036](adr/0036-hub-mode-and-sync-control.md)) is a third round button in the corner
strip, left of Appearance: a two-arrow glyph, named "Sync: <status line>", with a small `--error`
dot on its corner only when sync needs the user (a day without syncing, this device removed, or a
hub that can't listen). It opens the shared popover (300 px), which always starts on its main view
and drills into the others with a back chevron in the title line:

- **Off**: "Make this Mac the hub" (one click: the hub starts on port 7443) or "Join an existing
  hub" (a field for the pairing link another device shows, Join, errors in place under it, and the
  hubs found on this network named as a hint).
- **Main** (hub or joined): the status line (a dot and one line: "Synced 5 min ago", "Offline ·
  last synced 3 h ago", "Not synced since Dec 17", "This device was removed from sync", "Hub
  stopped", "Can't listen on port n: …", with a quieter second line), then Pair a device and, on
  the hub, Devices and Hub settings (with its port); a joined Mac has Reset sync… here.
- **Pair a device**: a 168 px QR code on white, "expires in m:ss", the same link on one line with
  Copy, and a note that it holds the sync key. An expired code dims with New code.
- **Devices**: this Mac first ("this Mac", never removable), then each device with "Last seen 2 h
  ago · paired Dec 19"; Remove shows on hover and asks in place.
- **Hub settings**: the port (Enter applies), extra addresses for links as chips with an add
  field, Stop / Start hub, and Reset sync… asked in place.

Nothing about sync ever opens a window, a modal or a system notification. Esc first cancels an
in-place question, then closes the popover. No key opens it.

## Keys

Everywhere, outside a text field:

| Key                         | Action                                                     |
| --------------------------- | ---------------------------------------------------------- |
| `Shift+L`                   | List view                                                  |
| `w`                         | Week view                                                  |
| `m`                         | Month view                                                 |
| ← / → or a two-finger swipe | Previous / next day, week or month                         |
| `t`                         | Back to today                                              |
| `h`                         | Show or hide completed tasks                               |
| `?`                         | Show or hide the keyboard shortcuts                        |
| `3` / `2` / `1` / `0`       | Toggle the high / medium / low / no priority filter (multi-select) |
| ⌘Z / ⌘⇧Z                    | Undo / redo                                                |

In the week and month grids, the row keys act on the focused day's cell, as the list's act on its
rows (the list has a few more, below):

| Key                   | Action                                                                                                            |
| --------------------- | ----------------------------------------------------------------------------------------------------------------- |
| `Shift+←` / `Shift+→` | Focus the previous / next day (the period follows)                                                                |
| `Shift+↑` / `Shift+↓` | Focus the same weekday a week before / after (month only)                                                         |
| `j` / `k`, ↓ / ↑      | Next / previous row of the day, then the "+N more" stop                                                           |
| `Enter`               | Edit the title; on "+N more", expand or collapse the week                                                         |
| `Shift+Enter`         | Show the notes                                                                                                    |
| `Enter` (in notes)    | Edit the rendered notes as raw text                                                                               |
| `n`                   | New task at the end of the day                                                                                    |
| `x` / `s` / `Space`   | Done / in progress / cycle the status                                                                             |
| `Shift+S`             | Open the status picker (also a right-click or Ctrl+click on the check, a click on a waiting or Blocked tag, or on the status note) |
| `p` / `Shift+P`       | Next / previous priority                                                                                          |
| `r`                   | Set, change or remove the task's reminder                                                                         |
| `l`                   | Link the task to another                                                                                          |
| `Alt+↑` / `Alt+↓`     | Move the task up / down within the day                                                                            |
| `Shift+R`             | Repeat the task: open the repeat popover (top-level tasks)                                                        |
| ⌘⌫                    | Delete the task                                                                                                   |
| `/`                   | Filter, across every view                                                                                         |
| `Esc`                 | Close the keyboard shortcuts if they show (and nothing else), else collapse the expanded week, else close the notes (from editing: back to the rendered notes), else back to the bar; with no row selected, also clear the `/`, priority and status filters (as Esc in the bar does, unless it holds a new task's text) |

The list also has:

| Key                 | Action                                                                                                                                                  |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Tab` / `Shift+Tab` | Nest the task under the top-level task above it / make a subtask top-level again; both also work while typing in the new-task line and the title editor |
| `c`                 | Collapse or expand the subtasks of the parent (on a subtask, of its parent)                                                                             |

In the list, `Alt+↑` / `Alt+↓` keeps a subtask within its parent: it moves among its siblings and
stops (with a nudge) at the first and last. A parent moves as one block with its subtasks.

Moving a task to another day is a drag for now: the keyboard path comes with scheduling.

## Android Today editing

The phone's Today screen (android-today's "Desk list") is edited in place (ADR 0041), with
Material's stock parts so it reads as an Android app:

- **New task.** A "New task" bar is docked at the bottom, above the keyboard: a faint plus, the
  field, and a send arrow while it has text. Done adds a top-level task at the end of today and
  keeps the keyboard up for the next one. Titles are capped at 1,000 characters.
- **Status check.** A tap on a row's check (a 48 dp target) cycles it as a desktop click does:
  To do → In progress → Done, Done → the status it was completed from, a waiting status or
  Blocked → In progress. With completed tasks hidden, a task just ticked stays for 2 s, and a
  second tap takes it back.
- **Action sheet.** A tap elsewhere on a row (or a long-press released without moving) opens a bottom sheet: the title, the
  seven statuses (glyph, name, a tick on the current one; a waiting status or Blocked first shows
  an optional note line, pre-filled), a segmented None / Low / Medium / High priority for top-level
  tasks, and a red Delete row at the end. A choice closes it; back, a tap outside or a swipe down
  closes it with nothing changed.
- **Filters** ([ADR 0047](adr/0047-unified-task-filters.md)). The count line ends with a filter
  button (a funnel; while a filter is on, the accent and the number of chosen values in a small
  filled circle beside the funnel). It opens a
  bottom sheet: Show completed (a switch with the done count), then the priorities and the
  statuses (Done included) as chips with their counts, multi-select as on the desktop, and Clear.
  Choices apply at once; back, a swipe down or a tap outside closes it. While a filter is on,
  summary chips under the count line name each chosen value, and a tap on one drops it. A row that
  stops matching stays 2 s, as a ticked one does; a day the filters leave empty reads "No matching
  tasks". "N done" in the count line is plain text.
- **Snackbar.** Material's dark bar, above the entry bar, for deletes only ("Deleted “X” and 2
  subtasks", Undo, 8 s, ended by the next edit or leaving the app) and for failures ("Couldn't
  save: …", "Can't undo: changed on another device"). With TalkBack on, a notice stays until it is
  dismissed.

## Android gestures

The phone moves tasks and days with gestures (ADR 0043); every one has a TalkBack action.

- **Days.** The header names the day shown: a small context line (Today · Tuesday, Yesterday,
  Tomorrow, or the weekday) and the date ("22 December"). ‹ and › step a day, and a Today icon
  (a calendar with a dot, "Go to today") appears just left of ‹ away from today. Days change by
  tapping, never by swiping the header (ADR 0044). The list itself never pages. Coming back to the
  app, or tapping a reminder, shows today. Other days are live and editable; the New task bar adds
  to the day shown, and nothing carries over into a day other than today.
- **Drag.** A long-press lifts a row (a haptic tick); the rows stay still while the task floats as
  a compact card (its title, and "+2 subtasks" when its subtasks move with it) 40 dp above the
  finger. The landing spot is read a little above the finger, so the accent line with a dot (indented
  in a subtask list), the tinted row with its "→ Subtask of …" pill, a Week day's heading or a month
  cell always shows clear of the card and the thumb; while dragging, the counts line names it in
  words ("→ Thu 24 Dec · after Buy milk · Wrap the presents"). The list scrolls near its edges. The
  phone sends the Mac's drop point and the core lands it with the Mac's rule; a drop the list no
  longer fits shows "Couldn't move the task — the list changed". Released without moving, it opens
  the action sheet; where nothing shows, nothing happens.
- **Swipes.** A row swiped right past a third of its width toggles Done (green, ✓ Done or ↺ Not
  done); swiped left it is deleted with the 8 s Undo (red, Delete). The icon pops at the threshold
  with a haptic tick; a shorter swipe snaps back. A swipe starting at the screen edge is the
  system's back gesture.
- **TalkBack.** Each row offers Move up, Move down, Make subtask of “…”, Move out of “…”, Mark done
  (or Mark not done) and Delete, only where they apply; the header's buttons are Previous day, Next
  day and Go to today, and a day change is announced.
- **Motion.** With Android's animations off, days, drops and swipes change at once.

## Android calendar header

The phone's header (android-calendar, refined by android-polish) never takes more lines than on Day
for today, even at 360 dp and font scale 1.5:

- **View switch.** Two calendar-page icons beside the sync glyph switch Day and Week in one tap
  (one filled cell, one filled week row; the current one ringed in accent). TalkBack reads them as
  the tabs "Day view" and "Week view". No gesture switches the view; the date opens the month grid.
- **Date.** When the date and ◉ ‹ › don't fit on one line, the date takes a shorter form ("30 Dec",
  the year moved up to the context line, then a slightly smaller size; a week ends at "28/12–3/1").
  It is never cut or covered, and TalkBack always hears the full date.
