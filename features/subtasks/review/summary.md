# Review summary: subtasks

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected |
|---|---|---|---|---|---|---|---|
| 1 | architecture, consistency, practices, security, test, spec, api, ux, ui | 0 | 1 | ~20 | 7 fix items (FX-1..7, commit 8e71318) | 10 | 1 (@perf, settled) |
| 2 | api, practices, test, ux, consistency, spec (full range) | 0 | 1 | 2 | 1 (FX-1, commit beffc40) | 2 | 0 |
| 3 | practices, api, consistency, spec (full range) | 0 | 0 | 0 | — | — | — |

Verdict: DONE in round 3. AC-1..AC-32 met (spec reviewer, full range).

## Deferred
| ID | Round | Title |
|---|---|---|
| API-1 | 1 | AddTask/MoveTask don't expand a collapsed parent; only NestTask does (documented in the proto) |
| ARCH-1 | 1 | "May nest" rule (partly fixed by the shared `mayNest`) |
| ARCH-2 | 1 | `childIndex` vs `childrenIn` in the store |
| CONS-2 | 1 | `done`/`isDone` helper repeated |
| CONS-3 | 1 | Repeated response construction in the handlers |
| UI-1 | 1 | `.guide` hairline CSS duplicated in TaskRow and NewTaskLine |
| UX-2 | 1 | Hint row width not measured |
| UX-3 | 1 | Known limitation: no screen-reader depth cue for subtasks |
| SPEC-1 | 1 | Alt+↑/↓ nudge at a subtask's sibling edge (accepted) |
| SPEC-2 | 1 | Hints and `completed_with_parent` beyond the spec (accepted) |
| CONS-1 | 2 | "Previous open top-level task" rule twice in tree.ts |
| UX-1 | 2 | `⇥ ⇧⇥ nest` hint labels two opposite keys with one word |

## Final checks (HEAD beffc40)
make lint, make test, make check, make breaking: green. e2e on a private port: 223 passed including @perf.

## Human steps still open
- Drag to nest and un-nest in the real app (Wails drag can't be automated), including the parent's block drag preview.
- Keyboard flows in the real app (Tab, Shift+Tab, Enter, c, x, /).
- @perf drag tests on a quiet machine (passed in rounds 2–3 runs; failed under heavy load, like main).
