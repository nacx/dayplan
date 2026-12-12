# Review summary — today-list

| Round | Reviewers | Findings (blocking / major / minor) | Fixed | Deferred | Rejected | Verdict |
|-------|-----------|--------------------------------------|-------|----------|----------|---------|
| 1 | architecture, consistency, practices, security, test, spec, api, ux, ui, infra | 0 / 6 (4 distinct) / 15 | 5 items (FX-1..5: char limits, stream resync, core ID/session validation, repeated notice, API docs) — commit 79ebe60 | 11 (API-2, API-4, CONS-1, INFRA-1..3, PRAC-5, TEST-1, TEST-2, UI-1, UX-2) | 0 | FIX |
| 2 | practices, api, spec (full range), test, consistency | 0 / 1 / 7 | — | 8 (CONS-1, PRAC-1..3, TEST-1, TEST-2, CONS-2, SPEC-1) | 0 | DONE |

## Deferred (follow-ups)
- **API-2 (major, pre-existing):** `google.type.Date` inputs aren't validated; impossible dates (month 13, Feb 30, year 0) are silently normalised. Fix: CEL range rules + round-trip check in `dayFromProto`.
- **UX-2:** low contrast in light mode on the "Show completed" toggle (~2.5:1) and the notice (~3.5:1).
- **Store resync cleanup (r2 CONS-1, PRAC-1, PRAC-2, TEST-1):** extract shared watch/page/replay helpers; reset backoff after a successful reconnect; remove per-attempt abort listeners; test getSnapshot failure during resync.
- **PRAC-3 (r2):** core should require/normalise canonical UUIDs.
- Minor: API-4 internal error text in INTERNAL responses; CONS-1(r1) Complete/Uncomplete near-copies; INFRA-1 Origin check on e2e control endpoints; INFRA-2 cache WebKit in CI; INFRA-3 `reuseExistingServer`; PRAC-5 e2e server store close during in-flight requests; TEST-1(r1) wall-clock sleeps in grace-period e2e; TEST-2 e2e failure cases beyond add / acceptance for non-UUID id; UI-1 NewTaskLine extraction; CONS-2 note UTF-16 maxlength in constants.
- Accepted beyond spec text: automatic stream resync with backoff (SPEC-1 r2).

## Final checks (HEAD 79ebe60)
make lint ✓ · make test ✓ (Go -race, vitest 28, acceptance AC-1..12, AC-25) · make test-e2e ✓ (33/33) · make breaking ✓ · make build ✓ · make check ✓ (clean)
