# Android Today view (read-only)
Source: mobile roadmap feature 10 (ADR 0028, after android-skeleton / ADR 0038) · Size: large · Format: full

## Problem
The Android app runs the Go core on the device but shows only today's date and an open-task count.
The phone can't show the day's plan yet. This is the first real screen: the day's tasks as the desktop
Today view shows them, always current, without waiting.

## Goals
- Replace the shell's count screen with a **Today** screen that lists today's tasks in the same order
  and with the same at-a-glance signals as the desktop Today list.
- Stay **live**: any change committed to the core (another API client, and later sync) appears without
  a refresh, and the view recovers from a dropped change stream on its own.
- Honor the stored subtask collapse and let the user toggle it (the one write in this feature).
- Show or hide completed tasks from the header's done count, as on desktop.
- Keep the "never wait" tenet: no spinners, no main-thread core calls, budgets on the AVD.
- Accessible with TalkBack (deferred item D-2 from android-skeleton).
- A debug-only way to fill the phone with a sample day, so the screen can be checked by hand before
  android-sync exists.

## Non-goals
- Editing anything except collapse: adding, completing, status changes, reorder, priority, delete,
  undo (feature 12 android-editing).
- Gestures: swipe, drag (feature 14). Day navigation of any kind: previous/next, back to today, other
  days, calendar (features 14/15). The screen always shows today.
- Detail views: expanding a row, reading notes, links, series or reminder detail (feature 16). A tap
  on a row (outside the chevron) does nothing.
- Priority filter, search/filter, the desktop's priority counter and view tabs.
- Sync on Android: pairing, discovery, triggers, status screen (feature 11 android-sync).
- Reminder alarms (feature 13), widget (feature 17).

## Users & scenarios
- **Glance at the day**: the user opens the app on the phone and sees today's plan (carried-over work
  first), with what's in progress, blocked, due soon and done at a glance.
- **Desk to phone**: a change made elsewhere (in tests, any API client; once android-sync lands, the
  Mac) appears on the open phone screen without any action.
- **Focus a long parent**: the user collapses a parent's subtasks with its chevron; the choice is the
  same stored collapse the desktop uses.
- **Developer check**: a developer fills a debug build with a sample day by an adb command and checks
  every indicator in light and dark.

## Behavior

### Header
- Today's date as the heading (localized, e.g. "Sun, Dec 20"; the skeleton's date format may be kept
  or shortened by design), then the counts **"N open · M in progress · K done"** over today's
  **top-level** tasks (carried-over included, completed included whatever the show-completed choice):
  *done* = status Done; *in progress* = status In progress; *open* = every other status (To do,
  Feedback, Review, Follow-up, Blocked).
- "K done" is a toggle: tapping it shows or hides completed tasks (see List). The choice is stored on
  the phone and survives an app restart. Default: hidden.

### List (what Today contains, in order)
- Today's top-level tasks, which are: tasks planned for today; **unfinished** tasks planned for any
  earlier day (carried over, no age limit); and tasks **completed today** that were planned for another
  day. This is the core's snapshot range rule for a one-day range.
- Ordered by planned day, then rank, then ID (so carried-over tasks come first, oldest day first, and
  tasks completed today but planned for a later day come last).
- Completed tasks (top-level and subtasks) are left out unless show-completed is on; then they appear
  in place, marked done.
- Each parent's subtasks (one level) follow it, ordered by rank then ID, unless the parent is collapsed.
- The list scrolls; long lists stay smooth (Perf).

### A row shows (read-only indicators)
| Signal | Shown when | What |
|---|---|---|
| Status check | always | distinct look per status: To do, In progress, Feedback, Review, Follow-up, Blocked, Done (same families as desktop: done = checked, in progress / waiting / blocked = "mixed") |
| Priority dot | always | none (faint empty ring), low, medium, high: distinct colors from the desktop tokens |
| Title | always | the task title; done tasks visibly marked done |
| Subtask progress + chevron | the task has subtasks | "done/total" over **all** its subtasks (completed ones counted whatever show-completed is) and a chevron showing expanded/collapsed |
| Status tag | status is In progress, Feedback, Review, Follow-up or Blocked | the label "In progress", "Feedback", "Review", "Follow-up", "Blocked" |
| Status note | the task has a status note | the note, muted, truncated to one line |
| Series cadence | the task is an occurrence of a series | the cadence label as desktop shows it (e.g. "↻ daily") |
| Carried over | planned for a day before today | a carried-over glyph |
| Notes | the task has notes | a notes glyph |
| Link | the task has links | **blocked** glyph when it has a prerequisite (blocked-by link) whose task is not done; otherwise a "linked" glyph |
| Reminder | the task has a reminder time | a chip with the time (and the day when it isn't today, as desktop); accented when it is due within the next hour, and the accent updates as time passes while the screen is visible (within a minute) |

Glyph shapes, colors and layout are decided in design (3 options, Material 3 colors mapped from
`ui/src/styles/tokens.css`, light and dark); the signals and when they show are the requirement.

### Collapse (the one write)
- Tapping a parent's chevron toggles its collapse: the subtasks hide or show at once (no waiting for
  the core), and the change is stored through the core's existing SetCollapsed, so other clients see it.
- If the core refuses or fails the write, the row returns to the stored state silently (no dialog) and
  the failure is logged.
- A collapse changed elsewhere appears live like any other change.

### Live updates and recovery
- Every change committed to the core after the screen loaded appears without user action: new,
  changed, moved, completed and removed tasks, subtask and link changes (including a task becoming
  blocked or unblocked because its prerequisite changed), series and reminder changes.
- If the change stream ends or fails (e.g. the core drops a slow watcher), the screen keeps showing its
  last state, resubscribes and reloads with a bounded backoff (reset after a success), then shows the
  core's current state. No error is shown for this.

### States
- **Starting**: while the core opens, the screen shows the header date with no list and no spinner
  (as the skeleton does today).
- **Empty**: no rows to show (no tasks today, or only completed ones while hidden): the counts still
  show, and the list area says "Nothing planned for today."
- **Core failed**: the skeleton's core-failed screen, unchanged.
- **Day change**: when the date changes while the screen is visible (midnight) or when the app returns
  to the foreground on a new day, the screen shows the new today (heading, counts, carried-over).

### Accessibility
- Each row is one TalkBack item whose description includes: title, status, priority, carried over,
  blocked, subtasks "n of m done", series cadence, notes, reminder time. The chevron is a separate
  control announced as expand/collapse with its state.
- The counts line is a polite live region: a change in the counts is announced.
- The done toggle is announced as a toggle with its state.

### Debug seed (debug builds only)
- In a debug build, one adb command (documented in `android/README` or the Makefile help) fills the
  core with a sample day for today that exercises every signal above: carried-over tasks, a parent with
  done and open subtasks (one collapsed parent), each status, each priority, a status note, notes, a
  blocked and a linked task, a series occurrence, a reminder due within the hour and one later, and a
  task completed today.
- It writes through the core's API (no direct DB writes). If the database already has any task, it does
  nothing and logs that it skipped.
- Release builds contain no seed code or entry point.

## Acceptance criteria
- **AC-1** Header counts
  Given today has top-level tasks: 2 To do (one carried from yesterday), 1 In progress, 1 Feedback,
  1 Blocked, 2 Done (one hidden by default), and subtasks of various statuses
  When the Today screen is shown
  Then the heading is today's date and the counts read "4 open · 1 in progress · 2 done" (subtasks not counted).
- **AC-2** Contents and order
  Given tasks planned for 3 days ago (unfinished), yesterday (unfinished and done), today (several ranks),
  tomorrow (unfinished, and one completed today)
  When Today is shown with completed tasks shown
  Then the rows are: the unfinished 3-days-ago task, the unfinished yesterday task, today's tasks by
  rank (ties by ID), then the task planned for tomorrow and completed today; yesterday's done task and
  tomorrow's unfinished task are absent.
- **AC-3** Completed hidden by default, toggled by the done count
  Given a fresh install and today has an open task, a done task and an open parent with one done subtask
  When Today is shown
  Then the done task and done subtask are not listed (the parent's progress still reads "1/1": its done
  subtask is counted); when "done" is tapped they appear marked done; tapping again hides them.
- **AC-4** Show-completed persists
  Given the user turned show-completed on
  When the app is stopped and started again
  Then completed tasks are shown.
- **AC-5** Subtasks and progress
  Given an expanded parent with 3 subtasks (one done, ranks out of ID order) and show-completed off
  When Today is shown
  Then the 2 open subtasks follow the parent in rank order, indented, and the parent shows "1/3".
- **AC-6** Stored collapse is honored
  Given a parent stored as collapsed
  When Today is shown
  Then its subtasks are not listed and its chevron shows collapsed.
- **AC-7** Collapse toggle writes through the core
  Given an expanded parent with subtasks
  When its chevron is tapped
  Then its subtasks disappear immediately and the core reports the task as collapsed (read through the
  API: there's no GetTask, the test reads GetSnapshot);
  tapping again shows them and stores expanded.
- **AC-8** Collapse failure reverts
  Given the parent was deleted by another client just before the tap is processed (the write fails)
  When the chevron is tapped
  Then the screen ends showing the core's state (the parent gone) with no dialog, and a log line records
  the failure. (If the failure can't be staged with a real core, design names the fake used.)
- **AC-9** Status, tag and note
  Given one top-level task per status, one with a status note
  When Today is shown (completed shown)
  Then each status's check is distinguishable, the tags read "In progress", "Feedback", "Review",
  "Follow-up", "Blocked" on the respective rows (none on To do and Done), and the note shows on one line.
- **AC-10** Priority
  Given tasks with no, low, medium and high priority
  When Today is shown
  Then each row's priority dot exposes its level (distinct look; no-priority is the empty ring).
- **AC-11** Carried over
  Given an unfinished task planned for yesterday and one planned for today
  When Today is shown
  Then only the first shows the carried-over glyph.
- **AC-12** Notes and series
  Given a task with notes, an occurrence of a daily series and a plain task
  When Today is shown
  Then the first shows the notes glyph, the second the daily cadence label, and the third neither.
- **AC-13** Links and blocked
  Given A blocked by B (B open), C blocked by D (D done), E linked to F (non-blocking), and G without links
  When Today is shown
  Then A shows the blocked glyph, C and E show the linked glyph, and G shows no link glyph; when B is
  completed (by another client), A changes to the linked glyph without user action.
- **AC-14** Reminder chip
  Given task R1 with a reminder 30 minutes from now, R2 with one 3 hours from now, R3 with one tomorrow
  When Today is shown
  Then R1's chip shows its time accented, R2's shows its time not accented, R3's shows its day and time;
  and once R2's time is within the hour, its chip becomes accented within a minute without user action.
  (Tests may use a controllable clock.)
- **AC-15** Live changes
  Given Today is shown
  When another API client adds a task for today, renames one, changes a status, completes one (hidden),
  moves one to tomorrow, deletes one, and adds a subtask
  Then each change appears on the screen without user action and the counts follow.
- **AC-16** Stream recovery (amended at the design gate: the Today stream is latest-value and never ABORTs)
  Given Today is shown
  When the Today stream ends or fails and changes are made while it is down
  Then the screen keeps its last rows, then shows the core's current state (including those changes)
  without user action and without an error message; a dropped-then-recovered log pair is written.
- **AC-17** Empty state
  Given no tasks for today (or only completed ones while hidden)
  When Today is shown
  Then the list area reads "Nothing planned for today." and the counts still show (e.g. "0 open · 0 in progress · 1 done").
- **AC-18** Never wait
  Given the app is launched (cold) with tasks for today
  When the screen starts
  Then no progress indicator is ever shown, the main thread never calls the core (debug StrictMode
  doesn't kill the app), and the header date shows before the list.
- **AC-19** Day change
  Given Today is shown with an unfinished task planned for today
  When the device's date passes midnight while the screen is visible (or the app returns to the
  foreground on the next day)
  Then the heading shows the new date and that task is now listed as carried over.
- **AC-20** TalkBack
  Given a row with title "Write report", In progress, high priority, carried over, 1/3 subtasks, reminder at 14:30
  When its accessibility node is read
  Then its description contains each of those facts, the chevron is a separate node with an
  expand/collapse action and state, the counts line is a polite live region, and the done count is a toggle with its state.
- **AC-21** Debug seed
  Given a debug build with an empty database
  When the documented adb seed command runs
  Then Today shows the sample day covering every row signal; running it again adds nothing and logs a skip;
  and a release build has no seed entry point (the command has no effect / the component is absent).
- **AC-22** Performance (local @Perf, AVD `dayplan-spike`, medians of 5)
  Given 10,000 tasks with ~500 top-level rows in today (carry-over included)
  When the app opens
  Then the first screen of rows shows ≤ 100 ms after the core is ready; scrolling the whole list end to
  end drops ≤ 1% of frames at 60 Hz (amended at build: ≤ 3% on the AVD, on the benchmark build; ≤ 1% on
  a phone is a human check); a change committed by another client appears ≤ 100 ms after commit.
- **AC-23** Light and dark (human check from the plan, plus the existing theme test pattern)
  Given system light, then dark mode
  When Today with the seed is shown
  Then every indicator uses the colors chosen in design (mapped from tokens.css), all legible, no dynamic color.

- **AC-24** Size cap (added at the design gate)
  Given a day whose tasks (top-level and subtasks together) exceed the view's cap of 2000
  When Today is shown
  Then the first top-level tasks in order are shown whole (each with all its subtasks), the list ends
  with "N more tasks not shown" (N = the top-level tasks left out), and the counts still cover every
  top-level task of the day.

## Edge cases & errors
- Core still starting → header date only, no list, no spinner (AC-18).
- Core failed to open → skeleton's failed screen (unchanged; existing skeleton tests).
- Stream dropped / ABORTED / transport error → silent resubscribe + reload with bounded backoff (AC-16).
- Collapse write refused or failed → silent revert to core state, logged (AC-8).
- Carried-over from far in the past (no age limit) (AC-2).
- Completed subtask under an open parent while hidden → not listed, still counted in progress (AC-3, AC-5).
- Parent done but subtasks open → standard rule: the parent row is hidden with completed hidden, so its
  subtasks are too (as desktop: subtasks follow their parent row). Covered by AC-3's toggle.
- Prerequisite outside today's view (planned another day): blocked state is still correct (AC-13 places B
  on any day; design decides how to know).
- Reminder in the past (already fired) → chip shows its time, not accented (AC-14 family).
- Long titles: never hidden entirely; wrapping/truncation decided in design.
- Midnight while visible and while backgrounded (AC-19).
- Seed on a non-empty DB → skip and log (AC-21).

## Open questions
- None for the spec. For design: where today's view and the blocked/carried rules come from without
  copying product rules into Kotlin (ADR 0028), e.g. a core-side day view vs a Kotlin projection of
  `GetSnapshot` + `WatchChanges` as the desktop store does.

## Rollout & migration
- Ships on the `mobile` branch; replaces the shell's count screen (its date/count tests are updated to the
  new header). No data migration. If design adds an API method, it's additive (`make breaking
  BREAKING_BASE=origin/mobile` passes).
- The show-completed choice is a new local preference, default off; no migration.
- The debug seed is debug-only and expected to be removed once android-sync gives the phone real data
  (not required by this feature).

## Observability & success metrics
- Logcat (tag "dayplan"): change stream dropped (with reason), change stream recovered (after how many
  retries), collapse write failed (task ID, code), seed added (count) / seed skipped (DB not empty).
- Success: AC-22 budgets hold locally; no StrictMode violation in debug runs.

## Security & privacy considerations
- No new network surface; all reads/writes go through the in-process bridge.
- The seed exists only in debug builds (AC-21); its adb entry point must not be exported in release.
- Task titles/notes are not logged (log task IDs only).
