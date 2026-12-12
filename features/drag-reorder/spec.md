# Drag-and-drop ordering within a day
Source: https://github.com/nacx/dayplan/issues/7 · Size: medium · Format: lean

## Problem
Today's list orders tasks by creation position only: once a task exists, its place can't be changed.
Tenets 4 and 8 require the user to set and keep the order of a day by direct manipulation, with a
keyboard equivalent (tenet 3), undoable (tenet 5), instant (tenet 9) and polished (tenet 11).

## Goals
- Reorder top-level tasks in the day list by drag and drop, and by keyboard (Alt+Up / Alt+Down on
  the selected task).
- The order the user sets is persisted and stable: it survives reloads/restarts and is the same for
  every client, and a move changes the stored position of the moved task only (ADR 0006).
- A move is one user intent exposed as a `MoveTask` RPC (ADR 0011), undoable and redoable with
  Cmd+Z / Cmd+Shift+Z like other mutations (ADR 0013).
- Moves are optimistic: the list reflects the move within one frame and never waits on the server;
  a failed move rolls back with the existing quiet inline notice (ADR 0011/0014).
- Reorders animate with FLIP (160 ms, `cubic-bezier(0.2,0,0,1)`, only `transform`/`opacity`),
  with no motion under `prefers-reduced-motion`; dragging runs at 60 fps.
- The drag mechanism (ADR 0007, pragmatic-drag-and-drop in Svelte actions) is built so that
  nesting (#8) and dropping on calendar day cells (#11) can be added later without rewriting it.

## Non-goals
- Nesting / un-nesting (subtasks, #8) and make-child drop zones.
- Moving tasks to another day by dragging onto a calendar or day cell (#11), and postpone.
  The only day change in this feature is the carry-over adoption rule below.
- Multi-select and moving several tasks at once.
- Reordering in views other than the day list (week/month don't exist yet).
- Rank rebalancing (ADR 0006 defers it).
- Drag between windows/apps, or dropping external content into the list.

## Behavior

**Order model.** The day list shows, as today, carried-over tasks (unfinished tasks from earlier
days, today's list only) first, grouped by their own day, then the day's own tasks; with
"show completed" on, completed tasks appear dimmed and in place. Every visible top-level row can be
moved, completed ones included.

**Dragging.** The user presses on a row and drags it; a drop indicator shows where it will land
(between two rows, or above the first / below the last). Dropping places the task there; releasing
outside the list, or pressing Esc during the drag, cancels it and changes nothing. Dropping a task in
its current position changes nothing and records no undo step. A row being edited in place (title or
notes text field focused) is not draggable from inside its text field (text selection keeps working).

**Keyboard.** With a task selected (and no text field focused), Alt+Up moves it one visible row up
and Alt+Down one visible row down; the task stays selected. At the top (Alt+Up) or bottom (Alt+Down)
of the list the key does nothing. The key-hints footer lists the binding.

**Where the task lands (the data rule).** The landing spot is defined by the visible rows just above
and below the drop point.
- Among the day's own tasks: the task stays on the day and is placed between those two neighbours.
- **Carried-over → day's own section** (today only): the task adopts the viewed day (its day becomes
  today, so it's no longer carried over) and is placed at that spot. Its creation time and, if done,
  completion time are unchanged.
- **Day's own task → into the carried-over block**: the task stays on its day and lands first among
  the day's own tasks (carried-over tasks always sort above the day's own).
- **Within the carried-over block**: a carried-over task keeps its own day; it is placed between its
  neighbours that belong to the same day, so it can only change order relative to tasks from that
  same day. A drop next to tasks of another earlier day places it at the nearest end of its own
  day's group (first or last).
- A task completed today that belongs to another day (shown per ADR 0015) follows the same rules as
  a carried-over task.
- Keyboard moves follow the same rules: Alt+Down on the last carried-over task adopts today and
  makes it the first of today's tasks; Alt+Up on the first of today's tasks when carried-over tasks
  are above does nothing (it is already first among today's tasks).

**Hidden rows.** Moves are allowed while the `/` filter is active, and while completed tasks are
hidden. The task is placed between its visible neighbours; tasks that are hidden keep their order
relative to each other; Alt+Up/Down steps over hidden rows. After the filter is cleared, the moved
task sits directly after the visible row it was dropped below (or before the visible row it was dropped
above, if dropped first).

**Persistence and other clients.** The new order is stored and is what every client (and a reload)
shows. Other clients see the move through change notifications. A move rewrites only the moved task:
no other task's stored order or revision changes.

**Undo.** Each completed drag is one undo step. Consecutive keyboard moves of the same task with no
other action in between form one undo step: Cmd+Z returns the task to where it was before the first
of them (including its original day if it was adopted). Redo reapplies it.

**API.** A `MoveTask` intent RPC moves one task, identifying the landing spot by its neighbours
(not by a raw rank) and carrying `client_id` like every mutation. It returns the moved task and the
new revision. Errors: unknown or deleted task → not found; a neighbour that is unknown, deleted, a
subtask, or the moved task itself → invalid argument; neighbours that aren't adjacent in the
target day's order or are on a different day than the target → invalid argument (failed precondition
if they became stale due to a concurrent change). Exact message shapes and the stale-neighbour
policy are left to design, as long as the client can recover from it via the rollback notice.

## Acceptance criteria
- **AC-1** Move between neighbours (API)
  Given a day with tasks A, B, C in that order, When the client moves C between A and B, Then the day
  reads A, C, B, and a fresh snapshot returns the same order.
- **AC-2** Move to first / to last (API)
  Given A, B, C, When the client moves C to the start, Then the order is C, A, B; When it then moves C
  to the end, Then the order is A, B, C.
- **AC-3** Only the moved task changes (API)
  Given A, B, C, When B is moved after C, Then A's and C's stored rank and per-task data are unchanged,
  only B's position changes, and the response carries a revision greater than before.
- **AC-4** Carried-over task adopts today (API)
  Given an unfinished task X from an earlier day and today's tasks A, B, When X is moved between A and
  B in today's list, Then X's day is today, the order is A, X, B, and X's creation time is unchanged.
- **AC-5** Today task dropped into the carried-over block (API/UI)
  Given carried-over task X and today's A, B, When B is dropped above X, Then B stays on today and the
  order is X, B, A.
- **AC-6** Reorder within the carried-over block keeps days (API)
  Given carried-over X1, X2 from the same earlier day, When X2 is moved before X1, Then both keep
  their day and the order is X2, X1.
- **AC-7** Completed tasks are movable and are neighbours (API/UI)
  Given A, done task D, B with show completed on, When D is moved after B, Then the order is A, B, D
  and D stays done; When A is moved between B and D, Then the order is B, A, D.
- **AC-8** Undo and redo a move (API)
  Given a move of C between A and B, When the client undoes, Then the order is A, B, C again (and an
  adopted task returns to its original day); When it redoes, Then the order is A, C, B.
- **AC-9** No-op move records nothing (API)
  Given A, B, C, When B is moved between A and C, Then nothing changes, the revision stays the same,
  and no undo step is recorded.
- **AC-10** Errors (API)
  When the moved task is unknown or deleted, Then the call fails with not found and nothing changes.
  When a neighbour is unknown, deleted, a subtask, the task itself, or neighbours aren't adjacent or
  on the target day, Then the call fails with invalid argument / failed precondition and nothing
  changes. A missing `client_id` fails validation.
- **AC-11** Other clients see moves (API)
  Given a client watching changes, When another client moves a task, Then the watcher receives the
  change for the moved task only.
- **AC-12** Drag and drop reorders (UI, e2e)
  Given A, B, C in today's list, When the user drags C and drops it between A and B, Then the list
  shows A, C, B immediately and after a reload.
- **AC-13** Cancelled drag changes nothing (UI, e2e)
  Given a drag in progress, When the user presses Esc or releases outside the list, Then the order is
  unchanged and no undo step is recorded.
- **AC-14** Keyboard move (UI, e2e)
  Given B selected in A, B, C, When the user presses Alt+Up, Then the list shows B, A, C with B still
  selected; When Alt+Down is pressed twice, Then it shows A, C, B. Alt+Up on the first row and
  Alt+Down on the last row do nothing. Nothing happens while a text field is focused.
- **AC-15** Keyboard moves across the carry-over boundary (UI, e2e)
  Given carried-over X above today's A, When X is selected and Alt+Down is pressed, Then X is first
  among today's tasks (no longer marked carried over) and stays selected. Given A first among today's
  tasks below carried-over rows, When Alt+Up is pressed on A, Then nothing changes.
- **AC-16** Consecutive keyboard moves undo together (UI, e2e)
  Given A, B, C, D with A selected, When the user presses Alt+Down three times and then Cmd+Z, Then
  the order is A, B, C, D again. Given a drag and then a keyboard move, Then Cmd+Z undoes only the
  keyboard move.
- **AC-17** Optimistic with rollback (UI, store tests)
  When a move is made, Then the list shows the new order in the same frame, without waiting on the
  server; When the server rejects the move, Then the task returns to its previous place and the quiet
  inline rollback notice appears.
- **AC-18** Moving with a filter or hidden completed tasks (UI, e2e/store tests)
  Given A, B, C, D where the filter shows only A and D, When D is moved above A (by Alt+Up or drag),
  Then after clearing the filter the order is D, A, B, C. Given hidden completed task H between A and
  B, When B is moved by Alt+Up, Then it lands before A, and after showing completed the order is
  B, A, H.
- **AC-19** Motion (UI)
  When a reorder happens (drop, keyboard move, undo, or a remote move), Then the rows that change
  place animate with FLIP over 160 ms using only transform/opacity; with `prefers-reduced-motion`,
  Then they jump without animation.
- **AC-20** Drag performance budget (UI)
  Dragging over a list of 200 tasks keeps 60 fps (no frame over 16 ms caused by our handlers), and
  the drop is applied within one frame. (Checked by a benchmark or a performance-trace e2e; the method
  is up to design.)

## Edge cases & errors
- Drop on its own position, or Alt+Arrow at an end → no change, no undo step (AC-9, AC-13, AC-14).
- Esc / release outside the list → cancel (AC-13).
- Server rejects (stale neighbour, deleted meanwhile by another client) → rollback + notice (AC-17,
  AC-10).
- Task deleted or moved by another client while being dragged → the drop applies against the latest
  list; if the dragged task no longer exists, the drop does nothing (covered by AC-17's rollback path).
- Moving while filtered or with completed hidden (AC-18).
- Carry-over boundary and completed-from-another-day tasks (AC-4, AC-5, AC-6, AC-15).
- Edit mode: drag doesn't start from a focused text field; Alt+Arrow doesn't move while typing
  (AC-14).
- Repeated inserts at the same spot make ranks longer; acceptable (ADR 0006), no rebalance.
- Subtasks: none exist in the UI yet; the API refuses subtasks as neighbours (AC-10). Moving
  subtasks is #8.

## Open questions
None.
