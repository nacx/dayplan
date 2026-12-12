## Summary

The priority dot was drawn right after each task's title, so it moved with the title's length and the dots formed a ragged line that was hard to scan. Now the dot sits in a fixed column in the list, week and month views, and the header shows how many open tasks of each priority the current view holds.

**How:**
- `TaskRow`: the dot moves right after the checkbox on every row, compact rows included. Tasks without a priority always show a faint empty ring. While a title is edited, an inert spacer keeps the slot, so the title never moves.
- New display-only `PriorityCounter` in the header, fed through the views' existing header snippets. It uses a pure `priorityCounts()` helper and counts open tasks after the `/` filter; in the week and month views a task shown in two cells counts once, and tasks behind "+N more" are included.
- `isDone`/`isDoing` move into a pure `lib/phase.ts`, so helpers no longer need to import the store. The store re-exports them, and `order.ts` drops its private copy.
- With subtasks: the list counter counts top-level tasks only, like "N open" and the week/month counter. The inline new-task field gets a matching left offset so it still lines up with the titles.
- Shared e2e helpers (`seedComplete`, `seedLink` and a `selectRow` that walks both ways) move into `test/e2e/fixtures.ts`.

Closes #32

## Review

2 review rounds; 11 findings raised, 4 fixed, 4 deferred, 3 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Architecture | Opus 5.5 | 1 | Layering, placement of the counter and helpers, the phase extraction, no store import cycles | 0 / 1 / 0 |
| Consistency | Sonnet 5.5 | 1, 2 | Duplicated helpers and predicates across the UI and e2e specs | 1 / 3 / 0 |
| Practices | Opus 5.5 | 1, 2 | Svelte/TS correctness, accessibility of the counter, comment and line width | 2 / 0 / 0 |
| Security | Opus 5.5 | 1 | Rendering of task data, new inputs, network and storage surface, dependencies | 0 / 0 / 0 |
| Tests | Sonnet 5.5 | 1, 2 | AC coverage, assertion strength, changes to existing priority specs, flakiness | 0 / 0 / 0 |
| Spec | Sonnet 5.5 | 1, 2 | Each acceptance criterion traced through the row, header and counter code; scope | 0 / 0 / 3 |
| UX | Sonnet 5.5 | 1 | Counter and row behaviour against the existing header and row patterns | 1 / 0 / 0 |
| UI | Sonnet 5.5 | 1 | Component reuse, design tokens, layout and wrapping, light and dark | 0 / 0 / 0 |

### Approver verdict: **DONE** (round 2, Opus 5.5)

> The round-1 fixes are in place: the counter levels expose their accessible names, the e2e helpers are defined once in the shared fixtures, and the comment is rewrapped. Lint, unit and acceptance tests, all 147 e2e tests, `make check` and the build pass. No blocking or major findings remain.

<details><summary>Deferred items (3)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | Inline `CompleteTask` RPC calls in calendar-drag, reorder and reorder-keyboard specs | Older code, one line each; switch to `seedComplete` when those specs next change |
| minor | `links.ts` compares `Phase.DONE` inline instead of `isDone` | Older code; use `isDone` from `lib/phase.ts` when `links.ts` next changes |
| minor | Header snippet arguments differ between TaskList and CalendarGrid | Follows the existing split; switch to one object argument if a third argument is added |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L235) | Every row's dot (or empty ring) in the day list has the same horizontal centre |
| [AC-2](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L280) | Dots align within the wide and the compact week columns |
| [AC-3](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L315) | Dots align within each month cell |
| [AC-4](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L343) | Titles start at the same x with or without a priority |
| [AC-5](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L396) | A task without a priority always shows a faint empty ring, in full and compact rows |
| [AC-6](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L447) | Click, `p` and Shift+P still cycle the priority without editing or moving the selection |
| [AC-7](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L522) | Starting a title edit hides the dot without moving the title |
| [AC-8](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L564) | The counter shows the day's open tasks per priority, ignoring done tasks and tasks without a priority |
| [AC-9](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L585) | Week and month counts include each task once, and tasks behind "+N more" |
| [AC-10](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L605) | The counter follows the `/` filter |
| [AC-11](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L625) | The counter updates at once on priority change, completion, add, delete and undo |
| [AC-12](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L687) | The counter hides when nothing is prioritised, and shows zeros otherwise |
| [AC-13](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L722) | The counter can't be clicked or focused, names each level, and matches the dot colours in light and dark |
| [AC-14](https://github.com/nacx/dayplan/blob/7782582b90ac776a15f242089a125877895e60c2/test/e2e/priority-marker.spec.ts#L788) | In the list the counter counts top-level tasks only, never subtasks or dimmed context parents |

Unit tests cover `priorityCounts`, `PriorityCounter`, the phase helpers and the row's dot, empty ring and edit spacer.

---
🤖 Generated with [Claude Code](https://claude.com/claude-code)
