## Reviewer: consistency & duplication
## Scope checked
Diff 05b6a01..HEAD (round 2 fixes). I searched the codebase for copies of each new unit: otherDayLabel, roleLabel/LINK_GROUPS, the harness SetTitle/PendingCount, the 499 handling, the abort wiring, and the ADR renumbering. Tools: git diff, grep, and reading settled.md.
## Findings
No findings.
- The diff removes duplication rather than adding it. The dayOf copies in LinkPopover and TaskLinks now share day.ts `otherDayLabel`. The role label lookup moved from TaskLinks's module script into links.ts (`LINK_GROUPS`, `roleLabel`), which removes the component-to-component import. The per-package SetTitle/PendingCount test helpers in dependencies, dock-badge and today-list moved into `test/acceptance/harness/helpers.go`. No copies of them remain elsewhere under test/.
- `statusClientClosed` (499) is defined once, in apphttp, with no other implementation of cancelled-call handling in internal/.
- No other `dayKey(toPbDate(viewed))` + `shortDay` pair is left in components. The remaining `dayKey(toPbDate(...))` uses in tasks.svelte.ts are day comparisons, not label code, so I did not count them as duplicates.
- ADR 0017 is renamed to 0018 consistently. No stale "0017" references remain in internal/, ui/src, docs/, api/ or test/. The docs/adr sequence has a gap at 0017 (main stops at 0016); I did not verify why, assuming it is reserved by another branch.
## Learnings candidates
- none
