# Blocked status and status notes
Source: https://github.com/nacx/dayplan/issues/28 · Size: medium · Format: lean

## Problem
Today a task can only be blocked by another task, through a `blocks` link. When the blocker is outside
the app (a person, a review, an outside event), the only workaround is a placeholder task to link to.
The waiting statuses (#35) name *that* a task waits, but not *on what*.

The issue asked for a blocker-specific reason. The user chose a more generic model (prototype model A):
**Blocked becomes a status**, and **any status can carry one short note**. One picker, one note, and no
blocker-specific UI.

## Goals
- Mark a task as Blocked from the existing status picker, with a one-line note saying what it is blocked on.
- Let any status carry an optional one-line note, e.g. "Waiting for review · Ana's review".
- Keep the note correct over time: it is cleared when the status changes, kept on completion, and
  restored with the status on reopen.
- A Blocked task counts as blocked in the derived `blocked` state, alongside unfinished `blocks` predecessors.
- Make every change optimistic and undoable, with no confirmation and no dialog (tenets 1, 3 and 5).

## Non-goals
- A blocker-specific editor: no `b` key, and no "Reason" kind in the link popover. Links are unchanged.
- The `/` filter does not match notes (it keeps matching title and notes).
- More than one note per task, multi-line notes, rich text or history.
- User-defined statuses.
- The standup report (#19). The note becomes available to it, but no report is built here.
- Copying the note into the next occurrence of a recurring task (recurring-tasks isn't on main).
- The exact visual treatment (the glyph for Blocked, how the note appears in the row and its tooltip).
  Design chooses it from 3 visual options, per the project's quality bar.

## Behavior

**Statuses.** The status list becomes, in this order: To do, In progress, Waiting for feedback,
Waiting for review, Needs follow-up, **Blocked**, Done. Blocked is an open (unfinished) status, like the
waiting ones. The status picker (Shift+S, a right-click or Ctrl+click on the check, or a click on the
status tag) lists all 7 with number keys 1–7, so Done moves from 6 to 7. The current status is marked,
↑/↓ with Enter also choose, and Esc closes. Blocked has its own glyph, distinct from the waiting
glyphs, and its own short tag, "Blocked".

**Status note.** A task has at most one note: a single line of up to **200 code points**. It is trimmed
on save, and saving it empty or whitespace-only removes it. Every status can carry one, To do and Done
included. The row shows the note next to the status (for To do, which has no tag, the note shows on its
own), dimmed with the row when the task is done. Hovering or focusing the status tag shows the full
note. Assistive tech reads it through the same element.

**Setting and editing the note.**
- *In the picker:* the picker has a note line under the statuses.
  - Picking **Blocked** moves focus to the note line. Enter saves the status with the typed note, and
    Esc leaves the task Blocked with no new note.
  - Picking any other status applies it and closes the picker at once, as today.
  - Tab, from the status list, moves to the note line without changing the status. Enter there saves the
    note, and Esc closes without changing it.
- *In place:* the expanded row (Shift+Enter) shows the status and its note at the top of its details,
  editable in place. Enter or leaving the field saves it, and Esc reverts the edit.
- The picker and the in-place edit work the same in the day list and in the week and month cells.

**Note lifetime.**
- *Changing the status clears the note*, in the same undo step. This covers the picker, Space, `s`, a
  click on the check, and the API.
- *Completing keeps the note.* Through `x`, Space from In progress, a click on the check, or the
  picker's Done, the task becomes Done and its note stays.
- *Reopening restores.* Reopening a done task with `x`, Space or a click on the check puts it back in
  the status it had right before it was completed, with the note it had then. This now applies to
  every status: a task completed from In progress reopens In progress, and one completed from Blocked
  reopens Blocked with its note.
  - This replaces today's "reopen goes to To do".
  - A task with no recorded earlier status (one saved before this change) reopens to To do, keeping
    any note.
  - A subtask reopened because its parent was reopened follows the same rule.
- *Choosing a status explicitly on a done task* sets that status and clears the note. That covers the
  picker, or `s` (start), which sets In progress. It is not a restore.

**Keys on a Blocked task.** These follow the waiting statuses: Space and `s` go to In progress (clearing
the note), and `x` goes to Done (keeping it).

**Blocked state.** A task is blocked when its status is Blocked, or when any of its `blocks`
predecessors is unfinished. The API's derived `blocked` field reflects both. Links and their
blocked glyph behave as today.

**Not locked.** A Blocked task can still be edited, completed, moved, nested and linked, like any other.

**API.** The note is a field on the task, owned by the core and exposed on `Task`.
- A single intent sets a status together with its note atomically, as one undo step, and the existing
  status intents keep working (ADR 0011).
- A separate intent sets or clears the note without changing the status.
- Every change reaches other clients through the existing change stream.
- Names and shapes are left to design.

**Storage.** The note, and whatever reopen needs to restore the earlier status, are persisted through a
new migration. Existing tasks start with no note and no recorded earlier status.

## Acceptance criteria
- **AC-1** Block with a note from the picker
  Given an open task in progress, when the user opens the status picker, presses 6 (Blocked), types
  "Legal sign-off" and presses Enter, then the task's status is Blocked, its note is "Legal sign-off", the
  row shows both, and both survive an app restart.
- **AC-2** Block without a note
  Given an open task, when the user picks Blocked in the picker and presses Esc on the note line, then
  the task is Blocked with no note.
- **AC-3** Other statuses don't ask for a note
  Given an open task, when the user picks any status other than Blocked in the picker (by number,
  arrows+Enter or a click), then that status applies and the picker closes at once, with no note
  focus.
- **AC-4** Note on any status via Tab
  Given a task in any status (To do, In progress, a waiting status, Blocked or Done), when the user
  opens the picker, presses Tab, types a note and presses Enter, then the status is unchanged and the
  note is saved and shown in the row.
- **AC-5** Edit in place
  Given a task with a note, when the user expands the row and edits the note, then Enter or leaving
  the field saves the new note, and Esc restores the previous text without a change.
- **AC-6** Clear the note
  Given a task with a note, when the user saves it empty or whitespace-only (in the picker or in
  place, or through the API), then the task has no note.
- **AC-7** Length and trimming
  Given any task, when a note of 201 code points is sent through the API, then the call fails with
  INVALID_ARGUMENT and nothing changes. A note containing a line break (\r, \n, \v, \f, U+0085,
  U+2028 or U+2029) also fails with INVALID_ARGUMENT. A note with leading or trailing spaces is stored
  trimmed. The UI's note fields accept at most 200 code points. *(Amended at the design gate: line breaks.)*
- **AC-8** A status change clears the note
  Given a task in Waiting for review with the note "Ana's review", when its status changes through
  Space, `s`, a click on the check, the picker or the API, then the note is gone. A single undo restores
  both the earlier status and the note.
- **AC-9** Completing keeps the note
  Given a Blocked task with the note "Legal sign-off", when it is completed (`x`, a click on the check,
  or the picker's Done), then it is Done, the note is still "Legal sign-off", and the done row shows it.
- **AC-10** Reopening restores the status and the note
  Given a task completed from Blocked with the note "Legal sign-off", when it is reopened with `x`,
  Space or a click on the check, then it is Blocked again with that note. Given a task completed from
  In progress, reopening returns it to In progress.
- **AC-11** Reopen with no earlier status
  Given a done task with no recorded earlier status (saved before this change), when it is reopened,
  then it is To do, keeping any note it has. *(Amended in build: one reopen rule, the note is kept.)*
- **AC-12** An explicit status on a done task clears the note
  Given a done task with a note, when the user picks a status in the picker, or presses `s`, then the
  task takes exactly that status and has no note.
- **AC-13** Subtasks reopened by their parent restore too
  Given a parent whose completion also completed a Blocked subtask with a note, when the parent is
  reopened, then that subtask is Blocked again with its note.
- **AC-14** Keys from Blocked
  Given a Blocked task with a note, when the user presses Space or `s`, then it is In progress with no
  note. When the user presses `x` instead, it is Done with the note kept.
- **AC-15** Derived blocked state
  Given a task with no unfinished blocker links, when its status is set to Blocked, then the API reports
  `blocked: true`, and when it moves to any other status, `blocked: false`. Given a task with an
  unfinished blocker link, it stays `blocked: true` whatever its status.
- **AC-16** The picker lists 7 statuses
  Given any task, when the picker opens, then it lists To do, In progress, Waiting for feedback,
  Waiting for review, Needs follow-up, Blocked and Done with keys 1–7, marks the current status, and
  Blocked shows its own glyph.
- **AC-17** The full note on hover and focus
  Given a task with a long note that the row truncates, when the user hovers or focuses its status tag,
  then the full note is shown, and the tag's accessible description includes the note.
- **AC-18** Not locked
  Given a Blocked task, when the user edits its title, moves it, nests it, links it or completes it,
  then each action works as for any other task.
- **AC-19** Week and month cells
  Given the week or month view, when the user opens the picker on a task there, then they can set
  Blocked with a note and edit the note as in the day list. Compact rows show the status tag and note
  only when selected, as today.
- **AC-20** Undo and redo
  Given any note or status-with-note change, when the user undoes it, then the earlier status and note
  come back exactly. Redo reapplies it. Each change is one undo step.
- **AC-21** Other clients see it
  Given two clients, when one sets a status with a note or edits a note, then the other receives the
  change through its change stream, including the derived `blocked` state.
- **AC-22** API errors
  Given the note and status-with-note intents, when the task is unknown or deleted, then they fail with
  NOT_FOUND. When the phase is invalid, the note is too long, the note-only intent omits the note, or
  the request is malformed, they fail with INVALID_ARGUMENT. *(Amended at the design gate: omitted note.)* Setting the status and note a task already has is a no-op that records no
  undo step.
- **AC-23** Filter ignores notes
  Given a task whose note contains "legal" but whose title and notes don't, when the user filters with
  `/legal`, then the task doesn't match.
- **AC-24** Optimistic with rollback
  Given a status or note change in the UI, then the row updates right away. If the server rejects the
  change, the row returns to its earlier state and the existing error notice shows.

## Edge cases & errors
- Notes of exactly 200 code points, or with emoji or combining characters: limits count code points (AC-7).
- A note made only of whitespace removes the note (AC-6).
- Changing a task's status to the one it already has, through the picker or the API, is a no-op and the
  note stays (AC-22). Picking the current status in the picker closes it, except Blocked, which still
  focuses the note line.
- Carry-over: an unfinished Blocked task carried into today keeps its status and note; carry-over is
  display-only.
- Deleting a task and undoing the delete brings the note back with the task (AC-20).
- A Blocked task that is also blocked by a link: both count towards `blocked` (AC-15), and unlinking
  leaves it Blocked.
- Completing a Blocked task unblocks its dependents only through links, as today. The Blocked status
  doesn't block other tasks.
- A subtask's status and note are its own; a parent isn't Blocked because a subtask is (AC-13 covers
  the reopen cascade).
- Older clients: not applicable, since the UI and the core ship together.

## Open questions
None. These defaults were taken and are listed for the gate:
- Picking a status on a done task clears the note (AC-12).
- The picker order puts Done on key 7 (AC-16).
- The parent cascade restores subtask statuses (AC-13).
- The note is not copied to recurring occurrences.
