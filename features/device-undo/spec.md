# Per-device undo that drops steps touched by remote changes
Source: ADR 0029 "Undo stays per device" (amends ADR 0013), mobile roadmap feature 4 · Size: small · Format: lean

## Problem
Undo and redo steps hold whole before/after values (ADR 0013). Since apply-remote (#68), another
device's changes can merge into this replica's state between local commands. Undoing or redoing a
step whose entities another device has changed since would write this device's old whole values
over that device's edit, silently and with a newer stamp, so the edit would be lost on every replica.

## Goals
- When `ApplyRemote` changes an entity, every undo and redo step on this replica that holds that
  entity is dropped, along with any step its undo or redo could otherwise silently revert.
- Steps unrelated to the remote change keep working exactly as today.
- The UI's undo prediction drops the same steps, so Cmd+Z / Cmd+Shift+Z never flashes a dropped step.
- ADR 0013 records the rule (amended by ADR 0029).

## Non-goals
- Syncing undo history between devices (it stays per replica, per client).
- Undo of remote changes (remote writes never become undo steps, as today).
- A new availability signal (no CanUndo RPC, no snapshot or event field), and no visible UI change.
- Dropping steps because of tasks that moved only through normalization, or because of writes that
  lose the merge.
- SyncService, transport and pairing (feature 5+).

## Behavior
- **Which entities count as changed:** exactly `RemoteResult.Changed`, the entities whose stored
  register a remote batch changed. That includes a winning write that carries the same value. A write
  that loses the merge (older or duplicate stamp) changes nothing, and neither does a task whose visible
  state moves only because invariants are normalized again.
- **What "holds" means, matched by kind:**
  - a changed task matches a step holding that task's values (before or after)
  - a changed link matches a step holding that unordered pair
  - a changed series matches a step holding that series
  - a changed reminder matches a step holding that task's reminder
  
  A reminder change does not match a step that holds only the task's own values, and the reverse is
  also true.
- **Which steps are dropped:**
  - For every client history on the replica, on both the undo and redo stacks, every step that holds
    a changed entity is dropped.
  - Then, on the same client's stacks, every step that shares any entity with a dropped step is
    dropped too, repeating until nothing else matches.
  - Every other step keeps its place and order, and undoes or redoes exactly as before.
- **When:** in the same call that merges the batch, so no `Undo`/`Redo` can run in between. A batch
  that changes nothing drops nothing.
- **After a drop:**
  - `Undo` (or `Redo`) acts on the newest remaining step, or is the usual no-op when none is left (the
    revision is unchanged, there is no event and no error).
  - The next local edit never merges into a dropped step (edit, move or priority sessions start a new
    step).
- **UI mirror:**
  - When the UI receives a `WatchChanges` event whose origin is a sync source (`sync:<replica>`), its
    undo mirror drops every step holding a task or series the event lists, applying the same
    shared-entity rule.
  - The mirror may drop more than the core does (the core's answer to Undo/Redo still wins), but it
    never keeps a step the core dropped, as far as the event's task and series lists show.

## Acceptance criteria
- **AC-1** Remote task change drops the undo step
  Given replica R1 where client C renamed task T and then renamed unrelated task U,
  When R1 applies a remote write that wins on T's `status` group,
  Then C's first Undo reverts U's rename, and C's second Undo changes nothing (same revision, no event),
  and T keeps the remote status and the local rename.
- **AC-2** Remote change drops redo steps
  Given C renamed T, then undid it (the rename is on C's redo stack),
  When R1 applies a winning remote write for T,
  Then C's Redo changes nothing and T keeps the remote value.
- **AC-3** Unrelated steps are untouched
  Given C renamed T and U (two steps),
  When R1 applies a winning remote write for another task V only,
  Then C's two Undos revert U's and then T's rename, as without the remote change, and C's two Redos
  re-apply them.
- **AC-4** Steps sharing an entity with a dropped step are dropped
  Given C made, in order: step 1 renaming W, step 2 renaming T1, step 3 completing T1, which
  completes its open subtask T2 (one step holding T1 and T2), step 4 renaming U,
  When R1 applies a winning remote write for T2 only,
  Then C's first Undo reverts step 4, the second reverts step 1, and a third changes nothing. T1 keeps
  its local rename and stays done, and T2 stays its done subtask with the remote change applied.
  *(Amended at build: a nest step holds only the nested task.)*
- **AC-5** A losing remote write drops nothing
  Given C renamed T,
  When R1 applies a remote write for T that loses the merge (stamp ≤ the stored one),
  Then C's Undo reverts the rename.
- **AC-6** Same-value winning write drops the step
  Given C renamed T to "b",
  When R1 applies a winning remote `title` write for T whose value is also "b",
  Then C's Undo changes nothing.
- **AC-7** Normalization-only changes drop nothing
  Given C blocks B and B blocks A on R1, and client C then renamed A (one step holding A only),
  When R1 applies a winning remote write linking A blocks C (it closes a cycle; only that link's
  register changes, no task's), so the newest link (B blocks A) is ignored on read and A shows unblocked,
  Then C's Undo reverts A's rename.
  *(Amended at build: the earlier nesting scenario couldn't make A move without changing B's registers.)*
- **AC-8** Entity kinds match by kind
  - Given C set a reminder on T (step R) and, separately, renamed task S (step N), When R1 applies a
    winning remote reminder write for S, Then C's Undo reverts step R and then step N, since the
    remote change matches no step holding S's reminder.
  - Given C linked T blocks U (one step), When R1 applies a winning remote write for that link pair,
    Then C's Undo changes nothing.
  - Given C made T repeat (one series step), When R1 applies a winning remote write for that series,
    Then C's Undo changes nothing.
  - Given C set a reminder on T, When R1 applies a winning remote reminder write for T, Then C's Undo
    changes nothing.
- **AC-9** Every client on the replica
  Given clients C1 and C2 on R1 both renamed T (one step each), and C2 also renamed U,
  When R1 applies a winning remote write for T,
  Then C1's Undo changes nothing, and C2's Undo reverts U's rename and then changes nothing.
- **AC-10** No coalescing into a dropped step
  Given C is in a notes edit session on T (several edits that would merge into one step),
  When R1 applies a winning remote write for T mid-session and C then edits T's notes again in the
  same session,
  Then C's Undo restores T's notes to the value they had after the remote write (only the post-merge
  edit is reverted), and a second Undo changes nothing.
- **AC-11** Remote writes never become steps (unchanged)
  Given a fresh client C on R1 with no history,
  When R1 applies any remote batch,
  Then C's Undo and Redo change nothing.
- **AC-12** UI mirror drops what a sync event lists
  Given the UI store has mirror steps holding T, and holding U,
  When it receives a `WatchChanges` event with origin `sync:<replica>` listing T,
  Then its next Undo predicts U's step, not T's. An event from another (non-sync) client drops nothing.
  The shared-entity rule applies as in AC-4.
- **AC-13** Single-replica behaviour unchanged
  Given the existing unit, acceptance and e2e suites,
  Then they pass unchanged, except where a test asserts undo of a step that this rule now drops.
  Any such change is named in the build report.

## Edge cases & errors
- A remote batch that changes nothing (all writes lose or duplicate) → AC-5.
- A held write (an entity not yet complete here, or an unknown group or kind) that wins on its register is
  in `Changed` and drops any step holding that entity. No step holds unknown kinds. Covered by the
  general rule (AC-1/AC-8). No separate AC.
- A malformed batch is rejected whole and drops nothing, because the merge never happens (apply-remote AC-16).
- History caps (100 steps per client, 64 clients) and LRU eviction are unchanged. Dropping only removes
  steps.
- Undo after everything was dropped → the existing no-op (AC-1, AC-2).
- A step that holds deleted tasks (an undo of a delete) is matched like any other: a remote write to the
  deleted task drops it.
- Concurrent Undo and ApplyRemote never interleave: the drop happens under the merge (Behavior → When).

## Open questions
None.
