# Review summary: device-reminders
Mode: lean (max 5 rounds) · Rounds: 1 · Verdict: DONE

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|---|---|---|---|---|---|---|---|
| 1 | combined, security, api | 0 | 0 | 4 | 0 | 4 | 0 |

## Deferred
- API-1 (minor): `WatchReminders` doc says other devices "never show" a consumed reminder; two devices watching at the same moment both show it (accepted by ADR 0031). Qualify the wording on the next proto touch.
- API-2 (minor): "held until a sync attempt that started after it finishes" reads ambiguously; reword to "a sync attempt started after the hold finishes".
- PRAC-1 (minor): the "reminder hold released" debug line can log an empty reason after a backward clock change.
- TEST-1 (minor): the in-flight-pass exclusion is unit-tested on `attempts`, not through a real pass (AC-11 covers it from the core side).
- Checks: sync-client `TestAC19_BackoffWhileOffline` load flake (pre-existing, reproduced on base); e2e `@perf` failures under load (excluded in CI).

## Final checks (HEAD 334eb00)
lint ✓ · unit + acceptance ✓ (22/22 feature ACs; AC19 flake pre-existing) · check ✓ · breaking vs origin/mobile ✓ · build ✓ · e2e 410/413 (3 @perf) · app launch "ui ready" ✓
