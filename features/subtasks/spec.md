# Subtasks
Source: https://github.com/nacx/dayplan/issues/8 · Size: large · Format: full

## Problem
Tasks are flat. A task that breaks down into steps ("ship release": tag, notes, announce) can only be
written as unrelated rows, so the user loses the grouping and can't see how far along the whole is.
The data model has `parent_id` (subtasks carry their parent's day), but nothing sets it, the core
rejects subtasks in moves, and the UI hides them.

## Goals
- Nest a task one level under another, and un-nest it, from the keyboard (Tab / Shift+Tab, also while
  typing) and by drag and drop, in place and undoable.
- Show subtasks in place, indented under their parent, with a done/total count on the parent and a
  persisted collapse.
- Keep the tree consistent in the core: subtasks always share their parent's day and move, complete,
  reopen and delete with it as the rules below say, each as one undo step.

## Non-goals
- More than one level of nesting (a subtask can't have subtasks).
- Recurrence and scheduling/postpone behaviour for subtasks (owned by scheduling, #9; the general
  "children follow the parent's day" rule here is what it must keep).
- Week/month views (they don't exist yet).
- Counting subtasks in the dock badge (it stays top-level only).
- Linking/dependency UI (#12); the expanded row only needs to stay coherent with it later.
- Auto-completing a parent when its last subtask completes.

## Users & scenarios
One user planning a day on macOS, mostly by keyboard:
1. Types "Ship release", Enter, types "Tag", **Tab** (now a subtask), Enter, "Write notes", Enter,
   "Announce". The parent shows `0/3`.
2. Completes the subtasks one by one with `x`; the count goes `1/3 … 3/3`, done subtasks fade after the
   grace period. Completes the parent: done.
3. Drags a stray task onto the indented zone of a row to make it a subtask; drags a subtask out to the
   top level to un-nest it.
4. Yesterday's unfinished parent is carried over and adopted into today; its subtasks come along.

## Behavior

### Structure
- A task is either **top-level** or a **subtask** of exactly one top-level task (its parent). One
  level only: a subtask has no subtasks, and a task that has subtasks can't become a subtask.
- A subtask always has its parent's day. Subtasks are ordered among their siblings, independently of
  the top-level order.
- Every task carries a **collapsed** flag (default: expanded). It is a view preference stored with the
  task: it persists across restarts and is not recorded as an undo step.

### Display (today list)
- Subtasks render directly below their parent, indented, in their sibling order. Top-level order is
  unchanged by subtasks.
- A parent (a task with at least one subtask, counting completed ones) shows a quiet **done/total**
  count of its direct subtasks (completed ones included in both numbers) and a **chevron**. A task
  without subtasks shows neither.
- Clicking the chevron, or pressing **`c`** with the parent or one of its subtasks selected, toggles the
  parent's collapsed flag. Collapsing hides its subtasks; if a subtask was selected, selection moves
  to the parent.
- Expanding the parent's **notes** (Shift+Enter / the notes disclosure) shows the notes directly below
  the parent row and **above** its subtasks. A subtask's notes expand below that subtask.
- Completed subtasks follow the existing rule: visible for the grace period, then hidden; "show
  completed" (`h`) brings them back dimmed and in place. Hidden subtasks still count in done/total.
  A completed parent hides together with its subtasks.
- Row navigation (↑/↓, j/k) walks the visible rows in display order, subtasks included.
- A carried-over parent shows with its subtasks under it.
- **Filter (`/`)**: a matching subtask shows under its parent; a non-matching parent shows dimmed as
  context with only its matching subtasks; a matching parent shows all its (visible) subtasks.
- Motion: indent/outdent and moves animate with FLIP (120–160 ms, reduced-motion respected); no
  loading states — every change below is applied optimistically.

### Nest / un-nest (keyboard)
- **Tab** on a selected top-level task nests it as the **last** subtask of the previous visible
  top-level task in the day. If that parent was collapsed, it expands. The task keeps its selection.
- **Tab is a no-op with a subtle nudge** (brief shake, no state change, no undo step) when: the task is
  already a subtask; the task has subtasks; there is no previous visible top-level task; or the
  previous visible top-level task is done.
- **Shift+Tab** on a selected subtask makes it top-level, placed directly after its parent. Its former
  sibling subtasks stay under the parent. Shift+Tab on a top-level task is a no-op with the nudge.
- **While typing**: Tab and Shift+Tab in the new-task line (opened with Enter) and in a row's title
  editor do the same, applied to that line/row, without leaving the text field. For a new-task line not
  yet committed, the nesting applies when it is committed.
- **Enter** in a subtask's title editor commits and opens a new-task line right below it, at the same
  nesting level: committing it creates a **sibling subtask** directly after it. Enter on a parent opens
  the line below the parent's whole block (after its visible subtasks, or right below the row when
  collapsed); committing it creates a **top-level** task directly after the block. Tab in that line
  nests it as the parent's last subtask, like Tab anywhere else.
- Each nest or un-nest is one undo step; Cmd+Z restores the previous parent, position and day,
  Cmd+Shift+Z redoes it.

### Nest / un-nest and move (drag and drop)
- Dropping a task onto a top-level row's **make-child zone** (indented part of the row) nests it as
  that row's last subtask; dropping into the gap between subtasks of a parent nests it at that
  position. Dropping a subtask into a top-level gap un-nests it there.
- The make-child zone and subtask gaps are not offered when the dragged task has subtasks, when the
  target is a subtask's make-child zone, or when the target parent is done.
- Dragging a parent carries its subtasks with it (shown as one block while dragging), at 60 fps.
- A re-parent by drop is one undo step.

### Moves
- **Alt+↑/↓** on a subtask reorders it among its siblings and stops at the first/last sibling (no
  nudge-crossing into another parent or the top level). On a parent it moves the parent with its
  subtasks among top-level tasks. A run of Alt+arrow presses still undoes as one step.
- Any move of a parent that changes its day (for example adopting a carried-over parent into today)
  moves all its subtasks to the same day, keeping their order, in the same undo step.
- Nesting a task under a parent of another day (e.g. a carried-over parent) gives the task the
  parent's day; un-nesting keeps the parent's day.

### Complete / reopen
- Completing a subtask completes only that subtask. Completing the last open subtask does **not**
  complete the parent.
- Completing a parent also completes all its open subtasks, as one undo step.
- Reopening a parent reopens the subtasks that **that completion** completed (not the ones that were
  already done before it), as one undo step.
- Reopening a subtask of a done parent also reopens the parent (only the parent; its other subtasks
  keep their state), as one undo step. A done parent never has an open subtask.
- Setting a subtask to "doing" does not change the parent; phase and priority of a parent stay
  independent of its subtasks otherwise.

### Delete
- Deleting a parent deletes it and all its subtasks immediately, as one undo step; undo restores all
  of them in place. Deleting a subtask deletes only that subtask.

### API (headless core)
The API exposes, for any client:
- Tasks carry their parent and collapsed flag in every read (subtasks are returned like any task).
- A way to create a task directly as a subtask (as last subtask, or after a given sibling subtask).
- Intent commands to nest a task under a parent and to un-nest a subtask (to directly after its
  parent), and a move that can place a task under a parent at an explicit position or at top level.
- A command to set a task's collapsed flag.
- Invalid structures are rejected: nesting under a subtask, nesting a task that has subtasks, nesting a
  task under itself, nesting under a done parent → *failed precondition* (structural) or *invalid
  argument* (self/malformed); an unknown task to act on → *not found*; an unknown or deleted parent
  → *failed precondition*. An undo or redo whose result would break these rules (because another
  client changed the tree since) is rejected with *failed precondition* and kept. Rejected commands change nothing and record no
  undo step.
- The dock badge's pending count still counts only top-level tasks.

## Acceptance criteria
- **AC-1** Nest under the previous task
  Given top-level tasks A, B in today's order, When B is nested under A, Then B is a subtask of A,
  the last of A's subtasks, with A's day, and the top-level order is just A.
- **AC-2** Un-nest lands after the parent
  Given A with subtasks S1, S2, S3 and a top-level task B after A, When S2 is un-nested, Then S2 is
  top-level directly after A and before B, and A keeps S1, S3 in that order.
- **AC-3** One level only
  Given A with subtask S1, and a top-level task B with subtask T1, When nesting B under A, or nesting
  any task under S1, Then the command is rejected (failed precondition) and nothing changes.
- **AC-4** Invalid nest targets
  Given a task A, When nesting A under itself (invalid argument), or under an unknown id (failed
  precondition), or nesting an unknown id (not found), Then the command is rejected with that code and
  nothing changes.
- **AC-5** No nesting under a done parent
  Given a done task A and an open task B, When nesting B under A, Then it is rejected (failed
  precondition) and nothing changes.
- **AC-6** Create a sibling subtask
  Given A with subtasks S1, S2, When a task is created after S1 as a subtask of A, Then A's subtasks are
  S1, new, S2, and the new task has A's day.
- **AC-7** Create a first subtask
  Given a task A without subtasks, When a task is created as a subtask of A, Then it is A's only
  subtask with A's day.
- **AC-8** Nest, un-nest and re-parent are undoable
  Given any successful nest, un-nest or re-parenting move, When undo, Then the task's parent, position
  and day are as before; When redo, Then they are as after.
- **AC-9** Subtasks keep their parent's day on moves
  Given a carried-over parent P (earlier day) with subtasks S1, S2, When P is moved into today, Then P,
  S1, S2 all have today's day, S1 before S2, and one undo returns all three to the earlier day.
- **AC-10** Nesting adopts the parent's day
  Given a carried-over parent P from an earlier day and a task B of today, When B is nested under P,
  Then B has P's day; When B is then un-nested, Then B keeps P's day.
- **AC-11** Reorder among siblings
  Given A with subtasks S1, S2, S3, When S3 is moved to between S1 and S2 with explicit neighbours,
  Then A's subtasks are S1, S3, S2 and the top-level order is unchanged.
- **AC-12** Re-parent by move
  Given A with subtask S1 and a top-level task B, When S1 is moved under B (or to top level between A
  and B), Then S1 is B's subtask (or top-level in that position) with the right day, in one undo step.
- **AC-13** Moving a parent with subtasks into a subtask position is rejected
  Given A with subtask S1 and a top-level B, When A is moved under B, Then it is rejected (failed
  precondition) and nothing changes.
- **AC-14** Completing a parent cascades
  Given P with subtasks S1 (done) and S2, S3 (open), When P is completed, Then P, S2, S3 are done and S1
  is still done; one undo reopens P, S2, S3 and leaves S1 done.
- **AC-15** Reopening a parent reopens what the cascade completed
  Given AC-14's state after completing P, When P is reopened (not undo), Then P, S2, S3 are open and S1
  stays done, in one undo step.
- **AC-16** Completing the last subtask leaves the parent open
  Given P with subtasks S1 (done) and S2 (open), When S2 is completed, Then S2 is done and P is open.
- **AC-17** Reopening a subtask reopens a done parent
  Given a done P with done subtasks S1, S2, When S1 is reopened, Then S1 and P are open and S2 stays
  done; one undo makes S1 and P done again.
- **AC-18** Deleting a parent deletes its subtasks
  Given P with subtasks S1, S2, When P is deleted, Then P, S1, S2 are gone from reads; one undo
  restores all three with their parent, order and day.
- **AC-19** Deleting a subtask deletes only it
  Given P with subtasks S1, S2, When S1 is deleted, Then P and S2 remain and S2 is P's only subtask.
- **AC-20** Collapsed flag persists and is not undoable
  Given P with a subtask, When P is collapsed, Then reads report P collapsed (also after the app's
  data is reopened), and an undo right after does not expand P (it undoes the previous command
  instead).
- **AC-21** Dock badge counts top-level only
  Given today has an open top-level task P with two open subtasks, Then the pending count is 1.
- **AC-22** Subtasks render in place with a count (UI)
  Given P with subtasks S1 (done) and S2 (open) and "show completed" off, Then S2 shows indented
  directly below P, S1 is hidden, and P shows `1/2` and a chevron; with "show completed" on, S1 shows
  dimmed in place.
- **AC-23** Collapse and expand (UI)
  Given an expanded parent P with its subtasks visible, When `c` (or the chevron) is used, Then its
  subtasks hide, the selection moves to P if it was on a subtask, and the state survives an app
  restart; `c` again shows them.
- **AC-24** Notes above subtasks (UI)
  Given P with notes and subtasks, When P's notes are expanded, Then the notes show directly below P and
  above its subtasks.
- **AC-25** Tab / Shift+Tab on a selected row (UI)
  Given top-level A (collapsed, with subtasks) then B selected, When Tab, Then B shows as A's last
  subtask, A is expanded, B stays selected; When Shift+Tab, Then B is top-level directly after A; Cmd+Z
  twice returns to the start.
- **AC-26** Tab no-ops nudge (UI)
  Given the first task of the day selected, or a task that has subtasks, or a subtask, or a task whose
  previous visible task is done, When Tab, Then nothing changes and no undo step is recorded (Cmd+Z
  undoes the previous command).
- **AC-27** Typing flow builds subtasks (UI)
  Given task A, When the user presses Enter on A's title, types "x", presses Tab, Enter, types "y",
  Enter, Then x and y are subtasks of A in that order, and the text field stayed focused throughout.
  Pressing Shift+Tab in the line for y before committing creates y as a top-level task after A.
- **AC-28** Completing via keys and grace (UI)
  Given P with open subtasks S1, S2 and "show completed" off, When `x` on S1, Then S1 hides after the
  grace period and P shows `1/2`; When `x` on P, Then P and S2 complete and P's block hides after the
  grace period.
- **AC-29** Alt+arrows on subtasks stay in the parent (UI)
  Given P with subtasks S1, S2 and S1 selected, When Alt+↑, Then nothing moves; When Alt+↓, Then the
  order is S2, S1; Alt+↓ on a parent moves it with its subtasks below the next top-level task.
- **AC-30** Drag to nest and un-nest (UI)
  Given top-level A and B, When B is dropped on A's make-child zone, Then B is A's last subtask; When
  it is dragged into a top-level gap, Then it is top-level there; each is undone by one Cmd+Z. A task
  that has subtasks gets no make-child zone or subtask gap while dragged.
- **AC-31** Filter shows matches with their parent (UI)
  Given P "Release" with subtasks "Tag" and "Notes", When filtering `/tag`, Then P shows dimmed with
  only "Tag" under it; filtering `/release` shows P with both subtasks.
- **AC-32** Enter on a parent adds a top-level task after its block (UI)
  Given P with subtasks S1, S2 and top-level B after P, When Enter on P's title then typing "z" and
  Enter, Then z is top-level between P (with S1, S2) and B.

## Edge cases & errors
- Tab with no previous visible top-level task / on a parent / on a subtask / under a done task →
  nudge, no change (AC-26); via API → rejected (AC-3, AC-5).
- Previous visible task differs from the stored previous task because done tasks are hidden → Tab
  uses the visible one (AC-25/26: only visible tasks are targets).
- Nest under a carried-over parent / un-nest from it → day follows the parent (AC-10).
- Parent moved to another day → subtasks follow (AC-9). A subtask can't be moved to another day on its
  own except by re-parenting/un-nesting (AC-12).
- Completed subtasks of an open parent are hidden but counted (AC-22, AC-28).
- Reopen a subtask under a done parent → parent reopens (AC-17).
- Delete parent → subtree, undoable (AC-18).
- Collapsed parent receiving a nested task → expands (AC-25).
- Concurrent or stale clients sending a nest that became invalid → rejected, nothing changes
  (AC-3/4/5/13).
- Recurring tasks' subtasks → out of scope (scheduling, #9).

## Open questions
None.

## Rollout & migration
- A schema change adds the collapsed flag (default expanded) to tasks. Existing data has no subtasks,
  so nothing else migrates. Check the highest migration and ADR numbers on `main` and on in-flight
  branches (scheduling #9, dependencies #27) right before writing them.
- API changes are additive (new fields/commands, relaxed MoveTask) and must pass `buf breaking`.

## Observability & success metrics
- Local app: no telemetry. Success = the scenarios above work by keyboard and drag in the real app,
  with the tenet 9 budgets intact (existing benchmarks keep passing; a snapshot with subtasks stays
  within budget).

## Security & privacy considerations
- Local only; no new trust boundary. Inputs are validated by the API like existing commands (ids,
  structure); invalid requests change nothing.
