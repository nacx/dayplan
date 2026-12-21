# Android editing (add, status, priority, delete)
Source: mobile roadmap feature 12; android-today non-goals · Size: medium · Format: lean

## Problem
The Android Today screen is read-only (android-today), apart from the collapse chevron. The phone can show
the day's plan but can't change it: you can't jot down a task, tick one off, mark it blocked, raise its
priority or remove it without going to the Mac.

## Goals
- Add a task to today from an entry bar pinned at the bottom of the Today screen.
- Change a task's status: a tap on the status check cycles it, and an action sheet sets any of the seven
  statuses, with an optional note for the waiting statuses and Blocked.
- Set a task's priority (none, low, medium, high) from the action sheet.
- Delete a task (with its subtasks) from the action sheet, with an **Undo** on a snackbar for deletes only.
- Every edit shows at once (optimistic) and is confirmed by the live view. A failed edit reverts and says so.
- Edits made on the phone reach the Mac through the existing sync (android-sync), with no new trigger.
- Never wait: no spinners, no blocking. android-today's AVD budgets still hold. Everything works with TalkBack.

## Non-goals
- Undo or redo for anything except a delete. No snackbar for other edits (too noisy). Phone-wide undo/redo
  history is deferred.
- Reorder of any kind (feature 14 brings drag). Swipe gestures (14).
- Renaming a task, editing notes, links, subtasks, series or reminders, and detail views (feature 16).
- Adding subtasks, adding to another day, or setting priority when adding. The entry bar adds a top-level task
  with a title only.
- Day navigation (14/15), reminder alarms (13), widget (17).
- Any change to the core's rules or to the public API, unless the design finds that one is needed to meet an AC
  (AC-12 may need it).

## Behavior

### Entry bar (adding)
- A single-line field labelled "New task" is pinned to the bottom of the Today screen and stays above the
  on-screen keyboard. It is there whenever the Today list is (not while the core is still starting).
- Pressing the keyboard's action (Enter / Done) with a non-blank title adds a top-level task planned for **today**
  (the phone's local date at that moment) with no priority, **at the end of today's tasks planned for today**.
  The title is trimmed of leading and trailing whitespace.
- The field then clears and keeps focus (and the keyboard), ready for the next task. The new row appears at once,
  and the list scrolls so the new row is visible above the bar.
- A blank (empty or whitespace-only) title adds nothing, and the field keeps its contents and focus.
- The field accepts at most 1,000 characters (the core's title limit). Further typing or pasting is cut at 1,000.
- Adding works with no network and unpaired. The task syncs when sync next runs (android-sync).

### Status check (tap)
- A tap on a row's status check cycles its status the way a desktop click does:
  - To do → In progress
  - In progress → Done
  - Done → the status the task was completed from (its reopen status)
  - Feedback, Review, Follow-up or Blocked → In progress
- Completing a parent completes its open subtasks, and reopening a task follows the core's rules. The phone shows
  whatever the core decides.
- While completed tasks are hidden, a task the check just completed stays in place, shown done, for a **grace
  period of 2 seconds**, and then leaves the list. A tap on its check within the grace period reopens it, and it
  stays. While completed tasks are shown, it simply shows done.

### Action sheet (tap on the row)
- A tap (or long-press) on a row anywhere outside the status check and the subtask chevron opens a bottom action
  sheet for that task. It shows the task's title (one line, truncated) and three groups:
  - **Status**: the seven statuses (To do, In progress, Feedback, Review, Follow-up, Blocked, Done) with the
    current one marked. Choosing To do, In progress or Done sets it and closes the sheet. Choosing Feedback,
    Review, Follow-up or Blocked shows a one-line optional note field ("What is it blocked on?" for Blocked,
    "Note" for the others), pre-filled with the task's current status note. Confirming sets the status with that
    note (an empty field means no note), and closes the sheet. Dismissing the sheet at that point sets nothing.
  - **Priority**: None, Low, Medium, High, with the current one marked. Choosing one sets it and closes the sheet.
  - **Delete**: deletes the task (see Delete) and closes the sheet.
- The sheet closes with the system back action, a tap outside it, or a swipe down, and changes nothing.
- The sheet works on top-level tasks and subtasks alike, and on carried-over tasks and on done tasks (when shown).
- While the sheet is open, it follows the live view. If its task's status or priority changes elsewhere, the marks
  update. If its task is deleted elsewhere (or leaves today), the sheet closes, and nothing is written.

### Delete and its Undo
- Delete takes effect at once, with no confirmation. The task and all its subtasks leave the list.
- A snackbar then shows **Deleted "<title>"** (truncated to one line, with "and N subtasks" when it had
  subtasks) with an **Undo** action. It stays for 8 seconds, or until another edit is made from the phone, the
  app leaves the foreground, or a newer delete replaces it (the new snackbar then offers Undo for the newer
  delete only).
- **Undo** brings back exactly that task with its subtasks, in their place and with their state as before the
  delete. It never reverts any other change, including an earlier edit made on the phone or anywhere else.
- If the delete can no longer be undone (the task was changed elsewhere and synced in, which drops the step, per
  device-undo), Undo changes nothing and the snackbar says **"Can't undo: changed on another device"**.
- No other edit shows a snackbar or can be undone from the phone.

### Pending edits and failures
- Every edit shows on screen in the next frame after the tap, before the core answers, and stays shown until the
  live view confirms it or the core rejects it. The view never flickers back to the old value in between.
- Several quick edits to the same task (e.g. two taps on the check) apply in order, each from what the screen
  showed when it was tapped.
- If the core rejects an edit or the call fails (e.g. the task was deleted elsewhere in the meantime), the row goes
  back to what the live view says, and a snackbar says **"Couldn't save: <short reason>"** (no action). A failed add
  removes the pending row and puts its title back in the entry bar, unless the user has typed something new since.
- Edits made on the phone are pushed by the existing sync shortly after they are made while the app is in the
  foreground and paired, and otherwise at the next background or manual sync. android-sync's behaviour is
  unchanged.

### Accessibility (TalkBack)
- The status check is its own control with the current status in its description and an action label naming
  what a tap does ("Start", "Complete", "Reopen").
- The row node (android-today: one node with its facts) gains a click action "Edit task" that opens the sheet.
- The sheet's items are labelled with their name and selected state. The note field and its confirm button are
  labelled. When the sheet opens, focus moves into it, and when it closes, focus returns to the row (or to the
  list, if the row is gone).
- The entry bar is labelled "New task". After an add, the new task is announced ("Added <title>").
- The delete snackbar and failure snackbars are announced, and the Undo action can be reached with TalkBack while
  the snackbar shows. For a TalkBack user, the delete snackbar stays until it is dismissed or replaced, rather
  than 8 seconds (Android's accessibility timeout).

### Performance (never wait)
- No core call runs on the main thread. A tap's visible change lands within one frame (≤ 16 ms at 60 Hz) on
  the AVD with the android-today perf data (10k tasks, ~500 today rows).
- android-today's budgets (first screen, scroll, remote change) still pass.
- Opening the sheet and the keyboard on the entry bar starts in the next frame.

## Acceptance criteria
- **AC-1** Add from the entry bar
  Given the Today screen with tasks planned for today, When the user types "  Buy milk " in the entry bar and
  presses Enter, Then a top-level task "Buy milk" appears at once at the end of today's tasks planned for today, the
  core stores it planned for today with no priority and no parent, and the field is empty and still focused.
- **AC-2** Blank title adds nothing
  Given an empty or whitespace-only entry bar, When the user presses Enter, Then no task is added, and the field
  keeps its contents and focus.
- **AC-3** Title length limit
  Given the entry bar, When the user enters or pastes 1,200 characters, Then the field holds the first 1,000, and
  Enter adds a task with that 1,000-character title.
- **AC-4** Repeated adds keep order
  Given an empty today, When the user adds "a", "b" and "c" in quick succession without leaving the field, Then
  today shows a, b, c in that order, and the core stores them in that order.
- **AC-5** Check cycles the status
  Given tasks in To do, In progress, Done (completed from Review), Feedback and Blocked, with completed tasks shown,
  When the user taps each one's check, Then they become In progress, Done, Review, In progress and In progress
  respectively, on screen at once and in the core.
- **AC-6** Completing a parent
  Given a parent with two open subtasks and completed tasks shown, When the user taps the parent's check twice
  (To do → In progress → Done), Then the parent and both subtasks show done, as the core stores them.
- **AC-7** Grace period while completed tasks are hidden
  Given completed tasks hidden and an In progress task T, When the user taps T's check, Then T stays in place,
  shown done, and leaves the list about 2 s later. And when the user taps T's check again within those 2 s, T
  reopens to In progress and stays in the list.
- **AC-8** Action sheet opens from the row
  Given a task row (top-level or subtask), When the user taps the row outside the check and the chevron (or
  long-presses it), Then a sheet for that task opens showing its title, the seven statuses with the current one
  marked, None/Low/Medium/High with the current priority marked, and Delete. And back, a tap outside or a swipe
  down closes it with nothing written.
- **AC-9** Set a status from the sheet
  Given a To do task, When the user picks In progress in its sheet, Then the sheet closes and the task shows and
  is stored In progress. Picking Done or To do works the same way.
- **AC-10** Waiting statuses and Blocked take an optional note
  Given a task with no status note, When the user picks Blocked in its sheet, types "waiting on Ana" and confirms,
  Then the task is stored Blocked with that note and the row shows the Blocked tag and note. And When the user
  picks Review, leaves the note empty and confirms, Then it is stored Review with no note. And When the user picks
  Feedback and then dismisses the sheet, Then nothing changes. A task that already has a note shows it pre-filled.
- **AC-11** Set the priority
  Given a task with no priority, When the user picks High in its sheet, Then the sheet closes and the row shows the
  high priority dot, as the core stores it. And picking None clears it.
- **AC-12** Delete, and Undo restores exactly that task
  Given a parent P with two subtasks, and the phone has previously completed another task Q, When the user picks
  Delete in P's sheet, Then P and its subtasks leave the list at once and are deleted in the core, and a snackbar
  shows "Deleted "P" and 2 subtasks" with Undo. When the user taps Undo, Then P and both subtasks come back in their
  place with their previous state, and Q stays completed.
- **AC-13** Undo after a remote change does nothing
  Given the user deleted task T on the phone and the snackbar shows Undo, When a synced change from another device
  to T is applied before the user taps Undo, Then tapping Undo restores nothing and changes nothing else, and the
  snackbar says "Can't undo: changed on another device".
- **AC-14** The delete snackbar ends
  Given the delete snackbar is showing, Then it disappears after 8 s; or at once when the user makes another edit
  on the phone; or when the app leaves the foreground; and a second delete replaces it with one for the newer task,
  whose Undo restores only the newer task.
- **AC-15** No snackbar for other edits
  Given the Today screen, When the user adds a task, taps a check, or sets a status or priority from the sheet, Then
  no snackbar appears, and nothing on the phone offers to undo it.
- **AC-16** Sheet follows the live view
  Given task T's sheet is open, When another client changes T's priority, Then the sheet's priority mark updates.
  When another client deletes T, Then the sheet closes and nothing is written.
- **AC-17** Optimistic, never flickers
  Given a core that answers slowly (a test transport that holds the answer), When the user taps a check or sets a
  priority, Then the change is on screen in the next frame and stays there, unchanged, until the view confirms it.
- **AC-18** Quick repeated taps apply in order
  Given a To do task, When the user taps its check twice quickly, before the first write is confirmed, Then the task
  ends Done (To do → In progress → Done), on screen and in the core.
- **AC-19** A failed edit reverts with a notice
  Given task T is deleted by another client while the phone still shows it, When the user taps T's check (or sets
  its priority), Then the row goes back to the live view (T leaves the list) and a snackbar says "Couldn't save:" with
  a short reason. And a failed add removes the pending row and puts its title back in the empty entry bar.
- **AC-20** Edits sync to the Mac
  Given a phone paired with a hub and in the foreground, When the user adds, completes, sets a priority on and
  deletes tasks, Then the hub has every change within a few seconds, with no user action.
- **AC-21** TalkBack
  Given TalkBack, Then: the check announces its status and its tap action ("Start", "Complete", "Reopen"); the row
  offers an "Edit task" action that opens the sheet; the sheet's items announce their names and selected state; focus
  moves into the sheet when it opens and back to the row when it closes; the entry bar is labelled "New task", and an
  add is announced; and the delete snackbar is announced, its Undo is reachable, and it stays until dismissed.
- **AC-22** Performance
  Given the perf data on the AVD (10k tasks, ~500 rows today), When the user taps a check or sets a priority, Then
  the change is drawn within one frame (≤ 16 ms). And android-today's perf ACs (first screen, scroll, remote change)
  still pass.
- **AC-23** No main-thread core calls
  Given StrictMode (or an equivalent check) on the main thread in tests, When the user performs every edit in this
  spec, Then no core call runs on the main thread.

## Edge cases & errors
- Midnight passes while the screen is open: an add goes to the phone's local date at the moment of the add, which
  is today's list as android-today shows it. → AC-1 (the date rule). No extra AC.
- Title limit → AC-3. Blank → AC-2.
- Task deleted or changed elsewhere while its sheet is open → AC-16. While an edit is in flight → AC-19.
- Undo when the step was dropped by sync (device-undo) → AC-13. Undo after the app restarted (undo history is in
  memory, ADR 0005): the snackbar is gone by then (it ends when the app leaves the foreground, AC-14).
- Undo must never undo another step (an earlier phone edit, or another client's) → AC-12, AC-13.
- Carried-over tasks: they edit like any other. An add goes to today, never to a carried-over day → AC-1.
- Repeating-series occurrences: status, priority and delete apply to the occurrence as the core decides (as on
  desktop). There is no series-specific UI here.
- Offline or unpaired: edits are local and sync later → AC-20 covers the paired path. Unpaired needs no AC (no
  sync).
- Completing a parent, or reopening a subtask of a done parent: the core's cascade rules → AC-6.
- A remote change for a task with a pending phone edit: the pending edit stays shown until the view at its revision
  arrives, and then the view (which reflects the merge) wins → AC-17 (no flicker) and ADR 0039.

## Open questions
None.
