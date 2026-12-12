# Review summary: swipe-navigation

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|---|---|---|---|---|---|---|---|---|
| 1 | architecture, consistency, practices, security, tests, spec, ux, ui | 0 | 2 (PRAC-1, TEST-1) | 8 | 3 (FX-1 PRAC-1, FX-2 TEST-1, FX-3 UI-1) | 4 (ARCH-1, PRAC-2, CONS-1/PRAC-3, CONS-2) | 2 (SPEC-1, SPEC-2: user-approved deviations) | FIX |
| 2 | practices, tests, ui, consistency (fix range) + spec (full range) | 0 | 0 | 2 | 0 | 2 (TEST-1 r2, TEST-2 r2) | 0 | DONE |

## Deferred
- ARCH-1 (minor): inert peek rows/cells still register pragmatic-dnd drag sources/drop targets — harmless (inert, ≤ one slide); follow-up: a `static` prop on TaskRow/DayCell or a line in ADR 0021.
- PRAC-2 (minor): month peek duplicates `task-<id>` DOM ids during a slide — latent; only document-level lookup is list-only.
- CONS-1/PRAC-3 (minor): `NOOP` declared in TaskList and CalendarGrid; `cell` branch repeated in `monthGrid`.
- CONS-2 (minor): `localDay` repeats `plusDays` formatting in test/e2e/calendar.ts.
- TEST-1 r2 (minor): no e2e for the peek's "today" / "No matches." empty wording.
- TEST-2 r2 (minor): swipe-perf is timing-based and can flake under host load; serialise/retry in CI, never loosen budgets.

## Final checks (HEAD 81b2c03)
lint ✓ · unit 363 ✓ · acceptance ✓ · e2e 158 ✓ (E2E_PORT=4897; one reorder-perf load flake passed alone) · make check clean ✓.
Real-app trackpad verification: passed (user, 2026-12-05).
