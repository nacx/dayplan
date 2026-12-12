# Dependencies: blocked by (hard) and depends on (soft)
Source: https://github.com/nacx/dayplan/issues/12 · Size: medium · Format: lean

## Problem
Tasks often wait on other tasks, but dayplan has no way to say so. The `task_links` table and the
rules ("blocked is derived, cycles are rejected, depends-on is informational", `docs/architecture.md`)
exist on paper only. The user can't see from the list that a task is blocked, or by what.

## Goals
- Link the selected task to another task as **Blocked by** (hard) or **Depends on** (soft), from a
  small popover anchored to the row, opened with `l`, fully usable from the keyboard.
- Link to any unfinished task on any day, found by typing part of its title.
- A task is **blocked** while any task blocking it is unfinished. Blocked is derived by the core,
  never stored, and shows as a small glyph. Other links show as a quiet link glyph.
- Reject self-links and any hard link that would create a cycle.
- Expanding a row shows its links in place, and each one can be removed there.
- Link and unlink are optimistic, need no confirmation, and are undoable.
- Intent RPCs `LinkTasks` and `UnlinkTasks` (ADR 0011). Other clients see link changes live.

## Non-goals
- Preventing anything on a blocked task: it can still be edited, started, completed, moved and
  deleted. Blocked is information, not a lock.
- Changing the Dock badge: blocked tasks still count as pending.
- Links on subtasks in the UI (subtasks aren't shown anywhere yet).
- Jumping to a linked task (navigating to its day). Tenet 10's jump-to comes later.
- Auto-scheduling, ordering by dependency, or any effect of links on days, ranks or priority.
- Cross-day search outside the link popover (the `/` filter is unchanged).

## Behavior

### Model
- A link joins two different tasks and has a kind: **blocks** (hard) or **depends on** (soft).
  Seen from the dependent task, they read "Blocked by X" and "Depends on X". Seen from the other
  end, they read "Blocks Y" and "Needed by Y".
- There is **at most one link between two tasks**, whatever the direction or kind. Linking a pair
  that is already linked, with another kind or direction, **replaces** the existing link. Linking
  it again with the same kind and direction does nothing (and records no undo step).
- **Blocked**: a task is blocked while at least one task that blocks it is unfinished and not
  deleted. Completing the last unfinished blocker unblocks the task at once. Uncompleting a blocker
  (or undoing its completion) blocks it again. The blocker's day doesn't matter: a blocker on a later
  day, or one carried over from an earlier one, still blocks.
- **Cycles**: a hard link is rejected when the blocks links would then form a cycle (A blocks B,
  B blocks C, so C can't block A). Only live links count: links to deleted tasks are ignored. Soft
  links never form cycles and are never rejected for that. A hard link is also rejected when it
  would replace a soft link and the result would form a cycle.
- **Deleted tasks**: while a task is deleted, its links are hidden everywhere (they aren't listed,
  don't block and don't count toward glyphs). Undoing the delete brings back the same links and
  the derived blocked state.
- **Completed tasks** keep their links. A completed blocker doesn't block. A completed task can't be
  picked as a new link target in the popover (the API allows it).

### Link popover
- With a task selected (not editing text), `l` opens a small popover anchored to that row. Esc or a
  click outside closes it without changes. Like every overlay, it looks and behaves like the other
  anchored popovers (date popover from scheduling). There is only one shared popover look.
- The popover has:
  - a kind switch, **Blocked by** (default) or **Depends on**, toggled with Tab or a click;
  - a filter field, focused on open;
  - a list of candidates.
- Candidates are **unfinished, non-deleted top-level tasks from any day**, except the task itself.
  With an empty filter, the list shows the viewed day's tasks (including carried-over tasks) in list
  order. Typing narrows the list to tasks whose title contains the text, case-insensitively, from any
  day. The list shows at most 20 candidates, with the closest days first. Each candidate shows its
  title, and its day when that day isn't the viewed day.
- Tasks already linked to the selected task show as linked, with their current kind. Choosing one
  with the other kind replaces the link. Choosing one with the same kind removes it (toggle), so
  unlinking also works from the keyboard.
- Candidates that would create a cycle for the chosen kind are shown disabled, with a short quiet
  reason ("would create a cycle"), and can't be chosen.
- ↑/↓ move the highlight and Enter (or a click) applies it. The popover then **stays open** for more
  links, with the filter cleared. Esc closes it.
- Search results appear as the user types, with no spinner (tenet 9). Until results arrive the
  previous list stays.

### Row glyphs
- A **blocked** task shows a small blocked glyph next to its title.
- A task that isn't blocked but has any live link (blocked by finished tasks, depends on, blocks or
  needed by) shows a quiet **link** glyph.
- At most one of the two shows on a row. Blocked wins. The glyphs follow `docs/design.md`: small,
  quiet, no text badges. Hovering one shows a tooltip ("Blocked by 2 tasks", "Linked").

### Expanded row
- Expanding a row (Shift+Enter or the disclosure) shows, below the notes, its live links grouped as
  **Blocked by**, **Blocks**, **Depends on** and **Needed by**. Empty groups are omitted, and a task
  without links shows no links section at all.
- Each link shows the other task's title, its day when that isn't the viewed day, and its state:
  completed tasks are dimmed. An unfinished blocker is emphasised as what keeps the task blocked.
- Each link has a quiet unlink glyph. Clicking it removes the link.
- Links to tasks outside the loaded days still show, with title and day.

### Undo, optimism and sync
- Link, replace and unlink each apply in the UI within one frame, before persistence, and are each
  **one undo step** (Cmd+Z / Cmd+Shift+Z, per client like every other step). The glyphs and the
  blocked state update with them.
- If the core rejects a change (a cycle that the UI didn't know about yet, or a task deleted
  elsewhere), the UI rolls it back and shows the existing quiet rollback notice. Nothing else
  changes.
- Undoing a link removes it. Undoing an unlink restores it. Undoing a replace restores the previous
  kind and direction. Undo that would create a cycle (because of links added since) fails like any
  other rejected change: the history step is kept, and the rollback notice shows.
- Other clients (via the change stream) see link changes, and the resulting blocked state, without
  reloading.

### API (requirement level; shapes are for design)
- `LinkTasks`: create or replace the link between two tasks with a kind and direction.
  - Unknown or deleted task: NotFound.
  - Same task twice, or a missing or unspecified kind: InvalidArgument.
  - A hard link that would create a cycle: FailedPrecondition.
  - Linking an existing identical link succeeds and changes nothing.
- `UnlinkTasks`: remove the link between two tasks. Removing a link that doesn't exist succeeds and
  changes nothing.
- Both are undoable through the existing `Undo` / `Redo`.
- Reads (the snapshot and the change stream) give each task its live links and its derived blocked
  state, enough to render glyphs and the expanded row without extra calls, including links whose
  other task is outside the requested days.
- The popover's candidate search is served by the core (unfinished top-level tasks matching a title
  fragment, across all days, bounded to 20).
- All additions are backwards compatible (`buf breaking` passes).

## Acceptance criteria
- **AC-1** Hard link blocks
  Given unfinished tasks A and B, When B is linked as blocked by A, Then B is reported blocked and the link appears on both tasks (A: blocks B; B: blocked by A).
- **AC-2** Completing the blocker unblocks
  Given B blocked by A and by C, When A is completed, Then B is still blocked. When C is also completed, Then B is not blocked. When C is uncompleted, Then B is blocked again.
- **AC-3** Soft link is informational
  Given unfinished tasks A and B, When B is linked as depends on A, Then the link appears on both tasks (B: depends on A; A: needed by B) and B is not blocked.
- **AC-4** Self-link rejected
  When a task is linked to itself, Then the call fails with InvalidArgument and no link exists.
- **AC-5** Cycle rejected
  Given A blocks B and B blocks C, When A is linked as blocked by C, Then the call fails with FailedPrecondition and the links are unchanged. When A is instead linked as depends on C, Then it succeeds.
- **AC-6** One link per pair, replace
  Given B depends on A, When B is linked as blocked by A, Then exactly one link exists between them (blocks) and B is blocked. When A is then linked as depends on B, Then exactly one link exists (A depends on B) and B is no longer blocked.
- **AC-7** Idempotent link and unlink
  Given B blocked by A, When the same link is made again, Then it succeeds, nothing changes and no undo step is recorded. When a link that doesn't exist is removed, Then it succeeds and nothing changes.
- **AC-8** Unlink
  Given B blocked by A, When the link is removed, Then neither task lists it and B is not blocked.
- **AC-9** Undo and redo link changes
  Given no links, When B is linked as blocked by A, then replaced with depends on A, then unlinked, Then three Undo calls restore, in turn, depends on, blocked by, and no link, and Redo replays them, with the blocked state following each time.
- **AC-10** Deleted task links hidden, restored by undo
  Given B blocked by A, When A is deleted, Then B lists no link and is not blocked. When the delete is undone, Then B is blocked by A again.
- **AC-11** Unknown or deleted task rejected
  When a link names a task that doesn't exist or is deleted, Then the call fails with NotFound and no link exists.
- **AC-12** Cross-day links
  Given A on a later day and B today, When B is linked as blocked by A, Then B is blocked, and a read of only today's tasks still returns B's link with A's title and day.
- **AC-13** Changes are streamed
  Given a client watching changes, When another client links, replaces or unlinks, or completes a blocker, Then the watcher receives the affected tasks with their updated links and blocked state.
- **AC-14** Candidate search
  Given unfinished tasks "Write report" (today), "Report taxes" (in 5 days), a completed "Report old" and a deleted "Report gone", When candidates are searched with "report" for another task, Then the first two are returned and the others aren't. The task itself is never returned, and at most 20 results are returned.
- **AC-15** Blocked tasks still pending and actionable
  Given B blocked by A, both today, Then the pending count includes B, and B can be started, completed and edited like any task.
- **AC-16** Link from the keyboard (UI, e2e)
  Given tasks A and B in the day list, When the user selects B, presses `l`, types part of A's title, and presses Enter, Then B shows the blocked glyph at once, the popover stays open with the filter cleared, and Esc closes it with the selection still on B.
- **AC-17** Soft link and glyphs (UI, e2e)
  Given tasks A and B, When the user selects B, presses `l`, presses Tab to switch to Depends on, and picks A, Then both A and B show the link glyph and neither shows the blocked glyph. When A is then made to block C, Then C shows the blocked glyph only.
- **AC-18** Toggle-unlink in the popover (UI, e2e)
  Given B blocked by A, When the user opens the popover on B, Then A is shown as linked (Blocked by). When the user picks A with the same kind, Then the link is removed and B's glyph disappears.
- **AC-19** Cycle candidates disabled (UI, e2e)
  Given A blocks B and B blocks C, When the user opens the popover on A with Blocked by, Then C is shown disabled with "would create a cycle" and Enter on it does nothing. With Depends on, C can be picked. (Revised in design: with only A blocks B, picking B replaces the link, which is no cycle.)
- **AC-20** Links in the expanded row (UI, e2e)
  Given B blocked by A (another day) and B needed by C, When the user expands B, Then a Blocked by group lists A with its day and a Needed by group lists C. When the user clicks the unlink glyph next to A, Then A disappears from the list and B's blocked glyph goes away.
- **AC-21** Undo from the keyboard (UI, e2e)
  Given the user just linked B as blocked by A, When the user presses Cmd+Z, Then the link and the glyph disappear. Cmd+Shift+Z brings them back.
- **AC-22** Completing the blocker updates the row (UI, e2e)
  Given B blocked by A in the list, When the user completes A, Then B's blocked glyph switches to the link glyph without reloading.
- **AC-23** Esc closes without changes (UI, e2e)
  Given the popover open on B with a filter typed, When the user presses Esc, Then the popover closes, no link was made, and list keys work again.

## Edge cases & errors
- Self-link → AC-4. Cycle (direct, indirect, via replace) → AC-5, AC-6. Duplicate or missing link → AC-7.
- Deleted ends → AC-10, AC-11. A blocker deleted while the popover is open → the rollback notice (Behavior › Undo).
- Undo that now creates a cycle → rejected and rolled back with the notice (Behavior › Undo). Covered by unit tests in the core, not an AC.
- Linked task outside the loaded day range → AC-12, AC-20.
- Completed tasks as candidates → excluded (AC-14). Existing links to completed tasks stay and show dimmed (AC-20 render).
- Subtasks: the API treats them like any task. The UI never shows them (non-goal).
- No matches in the popover → an empty list with a quiet "No matching tasks" line, no error.
- Concurrent edits from another client → AC-13. Conflicts are rejected by the core and rolled back in the UI.

## Open questions
- Shared popover component with **scheduling** (#9): whichever feature builds first creates it. The
  other reuses it. Owner: design phase of whichever feature reaches design first. Not blocking.
