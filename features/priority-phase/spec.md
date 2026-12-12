# Priority
Source: https://github.com/nacx/dayplan/issues/10 · Size: medium · Format: lean

## Problem
Every task already stores a priority (none, low, med, high) in the API, the domain and the database,
but nothing can set it and the UI never shows it. The user can't mark what matters most today.

## Goals
- Set a task's priority with one key (tenet 3) or one click on its glyph.
- Show the priority as a small, quiet colored dot beside the title, with no text badge (tenet 7, `docs/design.md`).
- Make priority changes optimistic and undoable with Cmd+Z, with no confirmation (tenets 5 and 9).
- Add an intent RPC `SetPriority` (ADR 0011). The core owns the rule (tenet 13).

## Non-goals
- **Phase.** The issue also asks for phase, but phase is out of scope (settled). Phase keeps working
  as it does today: the existing phase RPCs, the `x`, `s` and Space keys, the check glyph, the "In
  progress" tag, and reopen going back to todo. There is no `SetPhase` and no restore-previous-phase rule.
- Priority does not change order, sorting, filtering, carry-over or the Dock badge count (tenet 8).
- No priority in the `/` filter, and no direct-set keys (0–3).

## Behavior
**Levels and cycle.** Priority is one of none, low, med and high. A new task starts at none.
Forward order: none → low → med → high → none. Backward order: none → high → med → low → none.

**Keys.** With a task selected and no text field focused:
- `p` moves its priority one step forward.
- Shift+P moves it one step backward.
- The task stays selected.
- With no task selected, the keys do nothing.
- The key-hints footer lists `p` (priority).

**Glyph.** A small colored dot beside the title:
- Colors: low is muted grey, med is amber, high is red. The colors are palette tokens tuned for
  light and dark, and the dot is the same size at every level.
- With no priority there is no dot. A faint empty ring takes its place on hover and on the selected
  row; this ring is the click target for setting a priority.
- Clicking the dot or the ring moves the priority one step forward, the same as `p`. The click does
  not edit the title and does not change the selection.
- The glyph's accessible name is "Priority: none|low|medium|high", and it shows the same text as a
  tooltip on hover.
- Completed tasks keep their priority. They show the dot when visible (dimmed, like the rest of the row).

**Optimistic and undoable.** The new dot shows within one frame of the key or click, before the
server answers. If the change fails, the dot reverts and the existing quiet rollback notice shows.

Undo:
- Each priority change is undoable with Cmd+Z and redoable with Cmd+Shift+Z.
- Consecutive priority changes to the same task, with no other action in between, form one undo
  step. Cmd+Z returns the task to its priority before the first change of the run.
- Any other action, or a priority change to another task, starts a new step.

**API.** `SetPriority` takes `client_id`, the task id and the target priority, and returns the
updated task. Watchers (other clients) see the change through `WatchChanges`. Setting a task to the
priority it already has is a no-op: there is no undo step and no change event. A priority change
does not touch the task's phase, day, order, title, notes or completion.

## Acceptance criteria
- **AC-1** Set priority via API
  Given a task with no priority, When a client calls SetPriority with HIGH, Then the response and a
  subsequent GetSnapshot show the task with priority HIGH, and its phase, day, order, title, notes
  and completion are unchanged.
- **AC-2** Every level is settable
  Given a task, When SetPriority is called in turn with LOW, MEDIUM, HIGH and UNSPECIFIED (none),
  Then after each call the task's priority equals the requested level.
- **AC-3** Priority survives restart
  Given a task set to MEDIUM, When the app/core restarts on the same database, Then the task still
  has priority MEDIUM.
- **AC-4** Undo and redo a priority change
  Given a task at LOW set to HIGH by client A, When client A calls Undo, Then the task is LOW; When
  client A calls Redo, Then it is HIGH again.
- **AC-5** Consecutive changes undo together
  Given a task at none, When client A sets it to LOW, then MEDIUM, then HIGH with nothing in
  between, and then calls Undo once, Then the task is back at none. Given a priority change on task
  T1, then one on task T2, then one on T1 again, When Undo is called once, Then only the last T1
  change is undone.
- **AC-6** Same priority is a no-op
  Given a task at MEDIUM, When SetPriority is called with MEDIUM, Then the task is unchanged, no
  change event is published, and Undo undoes the previous action instead.
- **AC-7** Invalid requests are rejected
  When SetPriority names a task that doesn't exist, Then it fails with NotFound and nothing changes.
  When it carries a priority value outside the enum, omits the priority, or has no client_id or a
  malformed task id, Then it fails with InvalidArgument and nothing changes.
- **AC-8** Other clients see the change
  Given client B watches changes, When client A sets a task's priority, Then B receives the updated
  task with the new priority.
- **AC-9** Completed tasks keep their priority
  Given a task at HIGH, When it is completed and then reopened, Then its priority is HIGH throughout.
- **AC-10** `p` and Shift+P cycle priority (UI, e2e)
  Given a selected task with no priority:
  - When the user presses `p` four times, Then the dot shows low, med, high and then disappears.
  - When the user presses Shift+P, Then the dot shows high; When Shift+P is pressed again, Then it shows med.
  - The task stays selected throughout.
  - With no task selected, or while a text field is focused, `p` changes nothing (in a text field it types "p").
- **AC-11** Click on the glyph cycles priority (UI, e2e)
  Given a task with no priority, When the user hovers the row (or selects it), Then a faint empty
  ring is visible; When the ring is clicked, Then the dot shows low. Clicking the dot again shows
  med. The title does not enter edit mode. Given a task with no priority that is neither hovered nor
  selected, Then no priority glyph is visible.
- **AC-12** Glyph is accessible and distinct (UI, e2e)
  Given tasks at low, med and high, Then each dot has the accessible name "Priority: low",
  "Priority: medium" and "Priority: high" respectively, and the three dots have different colors.
- **AC-13** Undo from the UI (UI, e2e)
  Given a selected task with no priority, When the user presses `p` three times and then Cmd+Z, Then
  no dot shows; When Cmd+Shift+Z is pressed, Then the high dot shows.
- **AC-14** Optimistic with rollback (UI, unit)
  Given a SetPriority call that fails, When the user presses `p`, Then the dot changes at once, and
  reverts with the quiet rollback notice once the failure arrives.
- **AC-15** Footer hint (UI, e2e)
  The key-hints footer lists `p` for priority.

## Edge cases & errors
- Unknown task, invalid enum value, missing client_id or malformed id → AC-7.
- No-op set → AC-6.
- Interleaved changes across tasks or with other actions → AC-5 (new undo step).
- Deleted task, then undo of the delete: the task returns with its priority. This is covered by the
  existing delete/undo, which restores the full task; no new AC.
- Completed tasks → AC-9; hidden completed tasks can't be selected, so the keys can't reach them.
- `p` while filtering or editing types a character → AC-10.
- Concurrent changes from two clients: last write wins, as for other intents; no new AC.

## Open questions
None.
