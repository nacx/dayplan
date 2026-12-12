## Reviewer: consistency & duplication (CONS), round 2
## Scope checked
I read the diff a82f709..HEAD (5 files). I grepped for `onclear`, `prio.clear`, the hint arrays, the e2e helpers (`seedWith`, `corePriority`, `seedMix`) and the "Do NOT imitate" table in conventions.md. I did not re-run the checks in checks.md.
## Findings
### CONS-1 [minor] The hint-footer priority entry is duplicated in two components
- Where: ui/src/lib/components/TaskList.svelte:70 and ui/src/lib/components/CalendarGrid.svelte:192
- Rule: duplication check (two near-copies).
- Evidence: both files hold the same literal `{ keys: ["3","2","1","0"], label: "filter priority" }`, as do the neighbouring `/` and view entries. The round-1 change had to edit both. This is the existing per-view hint-array pattern, so it is not new duplication from this diff, and it is two copies of a one-line literal.
- Fix: optional. If a third hint array appears, export a shared `PRIORITY_HINT` constant. No change needed now.

I found nothing else.
- **`onclear`:** the CommandBar `onclear` callback is wired identically in TaskList and CalendarGrid, as a one-line `prio.clear()`. It matches the existing `onleave`/`onfocus` callback props, so it follows the pattern.
- **`moveOff` thunk:** this is a local change with no copy elsewhere.
- **e2e helpers:** the `corePriority(page, t, day)` generalisation extends the existing helper. `seedWith` is reused from fixtures.ts, so nothing was re-implemented.
- **Do NOT imitate:** the new tests use no hand-rolled sleeps.
## Learnings candidates
- none
