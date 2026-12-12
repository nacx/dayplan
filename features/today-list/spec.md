# Today list: add, edit, complete and delete tasks in place, with undo and show-completed
Source: dayplan roadmap item 1 (free text; see handoff.md) · Size: medium · Format: lean

## Problem
dayplan can only add a task (and the add waits for the server) and show the day's titles. A day planner
needs the core loop: capture a task, fix it, tick it off, throw it away, change your mind. That loop
has to happen in place on one screen, from the keyboard, with no waiting and no confirmations
(tenets 1, 3, 5, 6, 9).

## Goals
- One list focused on today: add, edit (title, notes), complete, uncomplete and delete tasks in place.
- Every mutation is optimistic in the UI and undoable/redoable (Cmd+Z / Cmd+Shift+Z), with undo in the headless core.
- Completed tasks get out of the way after a short grace period; a "show completed" toggle brings them back dimmed.
- Full keyboard parity for every action.
- The API follows ADR 0011: intent RPCs, `client_id` on every mutation, and paginated reads (`GetSnapshot` brought in line).
- End-to-end test infrastructure (`make test-e2e`) is set up, and e2e tests cover the main flows.

## Non-goals
- Drag-and-drop or keyboard reordering, subtasks, links, scheduling/postponing/snoozing, priority/phase
  editing, week/month views, dependencies (later roadmap items).
- Clock times (day-granular only).
- Persisting undo history across restarts, and undo of other clients' changes.
- Search/filter (`/`) and jump-to.
- Multiple windows or sync.

## Behavior

### The list
- The screen shows today's date heading and one list: today's unfinished tasks plus unfinished tasks
  carried over from earlier days, in their stable order, with an empty "new task" line at the end.
- No buttons. The only chrome added is a quiet "show completed" control in the header.
- There are no spinners or loading states. The list is interactive as soon as the first page is in,
  and later pages load ahead of scrolling.

### Selection and keys
A row can be **selected** (highlighted). Mouse hover never changes the selection.

| Action | Mouse | Key (row selected, not editing) |
|--------|-------|---------------------------------|
| Move selection | — | ↑/↓, k/j |
| Start a new task | click the empty line | `n`, or ↓ past the last row |
| Edit title in place | click the title | Enter |
| Commit title edit | click elsewhere | Enter (commits **and** opens a new task line right below) |
| Cancel edit | — | Esc (restores the previous title) |
| Complete / uncomplete | click the check glyph | `x` |
| Delete | — | Cmd+Backspace |
| Expand / collapse notes | click the row's disclosure | Space (Esc also collapses) |
| Undo / redo | — | Cmd+Z / Cmd+Shift+Z (work while not editing text; inside a text field they act on the text) |
| Toggle show completed | header control | `h` |

### Adding
- Typing on the new-task line and pressing Enter adds the task to **today**, at the end of today's
  order. It appears at once and the new-task line stays focused for the next one.
- Committing a blank or whitespace-only line does nothing.
- A task typed on the new-task line that opened below an edited row (Enter while editing) is placed
  **right below that row**, where it was typed, and stays there. If that row is carried over from an
  earlier day, the new task goes to today, at the start of today's own tasks (directly below the
  carried-over rows).

### Editing
- The title is edited in the row itself. Committing a changed title saves it, which is one undo step.
  Committing an unchanged title does nothing.
- Committing an **empty** title on an existing task deletes it (undoable, like any delete).
- Expanding a row reveals a multi-line notes field directly below the title. Notes save as the user
  types, with no explicit save. One notes-editing session (from focusing the field to leaving it) is
  one undo step. Rows that have notes show a small, quiet glyph.
- Titles and notes are limited to the domain limits (title ≤ 1000 characters). The UI stops input at the limit.

### Completing
- Completing marks the task done and records its completion date. The task's scheduled day and
  creation date never change.
- A task completed while show-completed is off stays visible, dimmed, for about 600 ms, then hides.
  Uncompleting it within that grace period keeps it visible.
- With show-completed on, today's list also shows, dimmed and in their normal position, the tasks
  completed **today**, carried-over ones among them. Uncompleting one restores it to normal.
- The show-completed setting persists across restarts as a local UI preference. It defaults to off.

### Deleting
- Delete takes effect at once, with no confirmation. The task disappears. Undo brings it back in
  the same place with all its data.

### Undo / redo
- Each user intent (add, title edit, notes session, complete, uncomplete, delete) is one undo step.
- Undo reverts this window's most recent undoable step. Redo re-applies the last undone step. A new
  intent clears the redo history.
- The history is per client (window), kept by the core, bounded to at least 100 steps, and lost on restart.
- Undo and redo are optimistic in the UI, like every other mutation.
- Undo with nothing to undo (or redo with nothing to redo) does nothing visible.

### Failures
- If the core rejects a change or it can't be saved, the UI reverts it in place and shows a quiet,
  self-dismissing inline notice near the header (e.g. "Couldn't save — change reverted"). There is
  no modal and nothing blocks. An edit in progress elsewhere is not disturbed.

### Day rollover
- If the app is open across midnight, within a minute the heading and list switch to the new day.
  Unfinished tasks carry over, and an edit in progress is kept.

### API (requirement-level)
- Intent RPCs (ADR 0011): update a task's title and/or notes (field mask), complete, uncomplete,
  delete, undo, redo. Every mutating request carries `client_id`. Undo and redo act only on that client's history.
- Every task exposes its scheduled day, creation time and completion time (when done).
- `GetSnapshot` is paginated (`page_size` with a server maximum, `page_token`, `next_page_token`).
  Paging through a snapshot returns every task in range exactly once.
- Every successful mutation, including undo and redo, appears on `WatchChanges` to all subscribers.
- Unknown task IDs give a not-found error. Invalid input (empty title on add, over-long fields,
  missing `client_id`) gives an invalid-argument error. Nothing changes in either case.

### E2E
- `make test-e2e` runs the real UI in a WebKit browser against the real core over HTTP, with a fresh
  database and a fixed clock for each test. CI runs it.

## Acceptance criteria

API-level (test/acceptance):
- **AC-1** Add goes to today
  Given an empty planner, When a client adds "Buy milk" without a day, Then the task exists with today's day, a creation time, no completion time, and it is last in today's order.
- **AC-2** Update title
  Given a task, When the client updates its title (mask = title), Then the snapshot and a change event show the new title, and the notes are unchanged.
- **AC-3** Update notes
  Given a task, When the client updates its notes (mask = notes), Then the notes change and the title is unchanged.
- **AC-4** Complete keeps day and creation date
  Given an unfinished task scheduled two days ago (carried over), When it is completed today, Then it is done, its completion time is today, and its day and creation time are unchanged.
- **AC-5** Uncomplete
  Given a completed task, When it is uncompleted, Then it is not done and has no completion time.
- **AC-6** Delete
  Given a task, When it is deleted, Then it is absent from the snapshot and a change event reports it removed.
- **AC-7** Undo each intent
  Given a client that performed one of add / title update / notes update / complete / uncomplete / delete, When it calls undo, Then the task returns exactly to its prior state (for delete: present again with the same id, day, order and data; for add: absent), and a change event is published.
- **AC-8** Redo
  Given a client that undid a step, When it calls redo, Then the step is re-applied; and Given a new intent after an undo, Then redo has nothing to redo.
- **AC-9** Undo is per client and ordered
  Given client A then client B each make a change, When A undoes, Then only A's change is reverted; repeated undos by A revert A's changes newest first.
- **AC-10** Empty history
  Given a client with no history, When it calls undo or redo, Then the call succeeds and nothing changes, and no change event is published.
- **AC-11** Errors change nothing
  Given a planner, When a client updates, completes, deletes etc. an unknown id, Then it gets not-found; When it sends an empty add title, an over-long title, or no `client_id`, Then it gets invalid-argument; and in every case the snapshot is unchanged.
- **AC-12** Paginated snapshot
  Given more tasks in range than one page, When a client pages through `GetSnapshot` with a small page size, Then it receives every task exactly once, the last page has no next token, and a page size above the maximum is clamped (not rejected).

- **AC-25** Add right after a task
  Given today's tasks A, B, C, When a client adds "N" positioned after A, Then today's order is A, N, B, C; and Given a task X carried over from an earlier day, When a client adds "M" after X, Then M is today's first own task (after the carried-over rows); and When the given task doesn't exist, Then the call fails with not-found and nothing changes.

UI-level (test/e2e, fixed clock, real core):
- **AC-13** Add in place
  Given today's list, When the user clicks the empty line (or presses `n`), types a title and presses Enter, Then the task appears at the end at once and the new-task line is still focused; a blank Enter adds nothing.
- **AC-14** Edit title in place
  Given a task, When the user clicks its title (or selects it and presses Enter), changes it and presses Enter, Then the row shows the new title, a new-task line opens directly below, a task typed there is added right below the edited row (and stays there after a reload), and after a reload the title is kept; Esc instead restores the old title.
- **AC-15** Empty title deletes
  Given a task, When the user clears its title and commits, Then the task disappears, and Cmd+Z brings it back.
- **AC-16** Notes in place
  Given a task, When the user presses Space (or clicks the disclosure), types notes, and collapses, Then the notes persist across reload, the row shows the notes glyph, and the rest of the list stays visible throughout.
- **AC-17** Complete with grace period
  Given show-completed off, When the user presses `x` on a task (or clicks its check glyph), Then it is shown dimmed and then hidden after about 600 ms; pressing `x` again before it hides keeps it visible and unfinished.
- **AC-18** Show completed
  Given tasks completed today (one carried over from an earlier day), When the user presses `h` (or clicks the header control), Then they appear dimmed in place; and after a restart (reload) the setting is kept.
- **AC-19** Delete without confirmation
  Given a selected task, When the user presses Cmd+Backspace, Then it disappears at once with no prompt.
- **AC-20** Undo/redo from the keyboard
  Given the user added, edited, completed and deleted tasks, When they press Cmd+Z repeatedly, Then each step reverts newest first, and Cmd+Shift+Z re-applies them; with nothing to undo nothing happens.
- **AC-21** Keyboard navigation
  Given several tasks, When the user uses ↑/↓ (and j/k), Then the selection moves row by row, and ↓ past the last row focuses the new-task line; every action in the key table is reachable without the mouse.
- **AC-22** Never wait
  Given the core is slowed down artificially (each call delayed), When the user adds, edits, completes or deletes, Then the list reflects the change within one frame, and no spinner or loading state is ever shown.
- **AC-23** Failure rolls back quietly
  Given the core rejects a mutation, When the user performs it, Then the change is reverted in place and a quiet inline notice appears and dismisses itself; no dialog appears.
- **AC-24** Day rollover
  Given the app open at 23:59 with an unfinished task today, When the clock passes midnight, Then within a minute the heading shows the new date and the task is listed as carried over.

## Edge cases & errors
- Blank add → nothing happens (AC-13). Empty title on edit → delete (AC-15). Over-long input → the UI caps it, the API rejects it (AC-11).
- Unknown/already-deleted id (e.g. deleted by another client) → not-found, UI rolls back and shows the notice (AC-11, AC-23).
- Undo of a step whose task another client has since changed or deleted: the undo restores this client's prior state of that task (it is a write like any other). If that is impossible (e.g. it can't be saved), it returns an error, the step stays in the history so Cmd+Z can retry it, and the UI rolls back and shows the notice (AC-23). Merging with other clients' edits is out of scope.
- Undo/redo with empty history → no-op (AC-10, AC-20).
- Completing during the grace period then undoing → the task returns as unfinished and visible (AC-7, AC-17).
- Rapid successive actions on the same task (complete then delete before the server answers) → applied in order, and the final state matches the server (AC-22).
- Concurrent changes from another client arrive through `WatchChanges` and update the list in place without losing a local edit in progress.
- Midnight while editing → the edit is kept (AC-24).
- Empty today (no tasks) → just the new-task line, no empty-state illustration.

## Open questions
None.
