# Review summary: link-ui

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|---|---|---|---|---|---|---|---|---|
| 1 | architecture, consistency, practices, security, tests, spec, ux, ui | 0 | 2 (TEST-1, CONS-1) | 11 | 1 (TEST-1 → FX-1, cb1e46b) | 7 (CONS-1 downgraded, ARCH-1, ARCH-2, CONS-2, CONS-3, PRAC-1, PRAC-2, TEST-2) | 4 (SPEC-1, UX-1, UX-2, PRAC-3) | FIX |
| 2 | tests, consistency, practices, spec (full range) | 0 | 0 | 1 (links.spec flake) | 0 | 1 | 0 | DONE |

## Deferred
- Unknown-ID guard spelled several ways (per-view `known()`, inline `store.tasks.has`, reminders' inline checks): pick one form when the second branch merges; drop the conventions "Do NOT imitate" row.
- Two "click the trigger again closes" mechanisms (`Popover inside?` + `Linking` here vs `pressedOn` on task-statuses): reconcile at merge, record in abstractions.md.
- Link-popover wiring similar in TaskList and CalendarGrid: extract only for a third view.
- Duplicated e2e seed/row helpers (`seedComplete`, `seedPriority`, `row`, `writes`): move to fixtures.ts.
- Two header-comment lines over 100 columns (TaskList.svelte:27, TaskRow.svelte:22).
- AC-3/AC-4 glyph names asserted only in the day list (unit-tested).
- Pre-existing flake `links.spec.ts:236` (type-ahead then Enter race): wait for the filtered option before Enter.

## Final checks (HEAD cb1e46b)
- make lint, make test, make check: pass.
- e2e (non-perf): 239 passed, 1 flake (links.spec.ts:236; 8/8 and 120/120 on re-run).
- make build: green at 98ca091 (cb1e46b changes only e2e specs).
- @perf: run under load only (calendar-perf 40–43 ms / 50 ms; reorder-perf flaky on branch and baseline alike). Quiet-machine run and the real-app click check are human steps.
