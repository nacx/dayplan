# Review summary: reminders

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|------:|-----------|---------:|------:|------:|------:|---------:|---------:|---------|
| 1 | architecture, consistency, practices, security, test, spec, api, ux, ui | 0 | 5 (PRAC-1, ARCH-1/CONS-2, ARCH-2, CONS-1) | 12 | 7 (FX-1..5 + PRAC-2, UX-3) | 9 | 0 | FIX |
| 2 | practices, architecture, consistency, test, spec (full range) | 0 | 0 | 6 | 1 (ARCH-1 design.md doc sync) | 5 | 1 (ARCH-1, already resolved) | DONE |

## Deferred
- PRAC-1 (r2): a watcher already full when a pass starts is dropped without the drain grace that ADR 0024:54 describes. The sole watcher (the shell) loses nothing. Options: reword ADR 0024:54, or drop a watcher only when it is still full after a drain.
- SPEC-1 (r2): with several watchers, delivery is narrower than "every client". At-most-once still holds, and this is documented.
- CONS-1 (r2): `dependencies/helpers_test.go` keeps its own `all()` (it uses a different snapshot type).
- TEST-1 (r2): no dedicated `ticker.test.ts`; Today and Minute tests cover it.
- TEST-2 (r2): the burst test paces with a real 1 ms sleep against the real 100 ms drain.
- ARCH-3 (r1): `notify.Response.Open` is never set in production.
- UX-1 (r1): keys 1–4 shift meaning after 17:00, when Later today is hidden (keys follow the design-approved filtered chips).
- UX-2 (r1): the Set button is disabled without saying why.
- UI-1 (r1): the bell SVG is inlined twice.
- UI-2 (r1): literal sub-13px font sizes and radii; the project has no token for them.
- CONS-3 (r1): `setReminderErr`/`clearReminderErr` wrappers (justified).
- SPEC-1 (r1): **the human real-app checklist has to be run and recorded before merge**.

## Final checks (HEAD ce7f259)
make lint, make test, make build and make breaking: exit 0. e2e: 250/251; the one failure is reorder-perf @perf, which passed when run alone. The pre-fix round-1 full run was 251/251.
