## Reviewer: security
## Scope checked
Round-3 diff 52e000c..a92e2d0, which closes r2 FX-1. I read `internal/domain/sync.go` (`ValidStamp`), `internal/core/remote.go` (`checkWrite`), `internal/store/sqlite/sync.go` (`recorder.record`), ADR 0033 and the new tests. To judge how far the refusal reaches, I also traced the override flush path in `internal/core/effective.go` (`wouldLose`, `flush`) and `internal/core/planner.go` (around lines 1015-1045). I read source only and ran no commands besides reading. I checked against the spec's security section, settled.md (r2 SEC-1 user decision) and the r1/r2 verdicts.

The r2 gap is closed:
- Received and issued stamps now pass the same check, `domain.ValidStamp` (wall 1..`MaxStampWall`).
- `recorder.record` checks the stamp before it touches anything: before it adopts the clock, sets `written`, unholds, calls `putStamp` or writes the outbox. A refusal returns a wrapped `core.ErrPrecondition`, so the transaction rolls back and the store clock stays put. `TestApplyRefusesStampPastTheLimit` asserts this: nothing in the outbox, the clock unchanged, the title unchanged.
- The error text names only the entity kind, its UUID and the group, never a group value, so the spec's "logs never include group values" holds.
- The local HLC can't reach the limit by itself, because `Receive` caps it at now+24h.
- No new dependencies.

## Findings
### SEC-1 [minor] A register planted at the limit can also fail unrelated structural commands, through the global override flush
- Where: `/Users/nacx/src/git-worktrees/dayplan-apply-remote/internal/core/planner.go:1019-1024`, `/Users/nacx/src/git-worktrees/dayplan-apply-remote/internal/core/effective.go:327-340`, `/Users/nacx/src/git-worktrees/dayplan-apply-remote/internal/store/sqlite/sync.go:126-131`
- Rule: settled.md [review] r2 SEC-1. The accepted worst case is "a field planted at the limit can't be edited". Also spec, Security and privacy considerations: a hostile peer can't inject state that breaks the graph.
- Evidence:
  - When `wouldLose` is true, `flush(keys(st.after), keys(st.linksAfter))` appends **every** current override to the step's mutation, not only the ones in conflict with the step: all ignored parents and all absent links.
  - Scenario:
    1. A peer plants a parent cycle (or a Blocks link cycle) in which the newest register is stamped `{MaxStampWall, MaxUint32}`.
    2. Greedy normalization ignores that register, so it becomes an override.
    3. Later, the user makes an unrelated structural edit, for example a parent or link change on other tasks, and some other override would beat that edit's own write.
    4. `flush` includes the planted override. `recorder.changed` writes it, `record` hits the floor at the limit, and the whole user command fails with "… was written by another device with a time past year 9999; it can't be changed". The error names an entity the user didn't touch.
  - So the user's ability to restructure is blocked, not only the planted field.
  - The post-commit `flush(nil, nil)` at `planner.go:1041` swallows the same refusal. That is already deferred as r1 PRAC-2, and its effect there is only that the overrides stay in effect.
  - Exploiting this takes a buggy or hostile paired device and a second, coincident override, so the reach is narrow.
- Fix: Pick one:
  - Have `flush` write only the overrides that `wouldLose` found in conflict with the step's own writes.
  - Or have `flush` skip overrides whose stored stamp is at the limit, since they can't be rewritten anyway (`TickAbove` on them gives an invalid stamp).

  Add a test: plant a limit-stamped absent link, then make an unrelated structural command trigger `wouldLose`, and assert the command succeeds. Otherwise, record in settled.md that the accepted worst case covers this wider effect.

## Learnings candidates
- When a write path refuses a register that can't be re-stamped, check every caller that writes registers the user didn't target (bulk flushes, normalization write-outs, generation). If one of them includes such a register, an unrelated command fails, and that reaches further than the accepted "that field can't be edited" (apply-remote r3 SEC-1).
