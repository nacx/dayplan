# Round 2 verdict: DONE
This round fixes the three items deferred in round 1, and all three are resolved in the code:
- **PRAC-1/SEC-1:** the HLC counter wrap is fixed. When the counter is spent, `Tick` moves the wall time forward instead of wrapping to 0. Unit tests cover the `MaxUint32` edge, including a second `Tick` after the carry.
- **ARCH-1:** ADR 0032 now describes the before/after reads. Its cost figures match the benchmark in `implementation-notes.md`.
- **TEST-1:** `TestApplyFailureAfterRecording` makes the clock save fail at the end of `Apply` and confirms that nothing is left behind (no outbox rows, no new stamps, same title, same in-memory clock).

I ran both changed test packages and they pass. checks.md is green at 585774a for check, lint and test. e2e, breaking and bench last ran at aa628b7. That is acceptable because this diff touches only the HLC overflow branch, two test files and ADR text: no UI, API or write-path code. Neither my pass nor the security specialist found anything new.

## Fix brief
None.

## Deferred
None.

## Rejected
None.

## Learnings candidates
- A store test can make a transaction fail at its last statement with a SQLite `BEFORE UPDATE ... RAISE(ABORT)` trigger. That proves everything written before it rolls back, without a fake database. First confirm the target statement really is an UPDATE: `INSERT OR REPLACE` does not fire UPDATE triggers.
