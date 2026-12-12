## Summary

Tasks could only be To do, In progress or Done. Many open tasks are on hold for reasons outside the user's control, such as waiting for feedback, waiting for a review, or needing a follow-up, but they aren't blocked by another task. This adds three waiting statuses and a status picker that opens with one key or one click, so the user can record and see what they're waiting on.

**How:**
- `Phase` gains `WAITING_FOR_FEEDBACK`, `WAITING_FOR_REVIEW` and `NEEDS_FOLLOW_UP` (4–6, additive), plus a new `SetPhase` RPC that sets any status. It reuses the core's existing phase writer, so undo, change events and the subtask cascade come for free. Every "open" rule (carry-over, pending count, blocked, cascade) already keys on Done, so waiting tasks behave as open with no rule changes and no migration.
- UI: a new `StatusMenu` (on `Popover`, now with `role`/`restore` props and anchor-follow during layout transitions) opens with Shift+S, a right-click or Ctrl+click on the check, or a click on the waiting tag, in the day list, week and month. The status changes optimistically and can be undone.
- Each waiting status has its own glyph inside a dashed, muted check, plus a muted tag. There are no new colours. The check keeps its accessible name "Done"; the full status is in its accessible description and tooltip.
- The acceptance helpers `Link`, `LinkErr`, `WantBlocked` and `WantCode` moved into the shared harness, and the dependencies and subtasks tests now use them.

Closes #35

## Review

2 review rounds; 18 findings raised, 2 fixed, 11 deferred, 5 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Architecture | Opus 5.5 | 1 | Layering of SetPhase across domain, core, store and adapter; UI store op and popover hosting against the design and ADRs | 0 / 1 / 0 |
| Consistency | Sonnet 5.5 | 1, 2 | Duplication across the picker hosts, the check styles and validation helpers; the key-handling fix against the other popovers | 0 / 3 / 1 |
| Practices | Opus 5.5 | 1, 2 | Correctness and conventions of the Go and Svelte changes; key propagation out of the open menu | 2 / 1 / 0 |
| Security | Opus 5.5 | 1 | Enum validation at protovalidate, adapter, core and store read; UI sinks; dependencies | 0 / 0 / 0 |
| Tests | Sonnet 5.5 | 1 | AC coverage and strength of the acceptance, e2e and unit tests; acceptance tests not weakened | 0 / 1 / 0 |
| Spec | Sonnet 5.5 | 1, 2 | Each AC and edge case traced through the code (full range in round 2); scope creep | 0 / 2 / 2 |
| API | Opus 5.5 | 1 | The SetPhase RPC, messages, validation, HTTP binding and doc comments; buf lint, format and breaking | 0 / 0 / 0 |
| UX | Sonnet 5.5 | 1 | Picker flows, tooltips, discoverability and keyboard access | 0 / 1 / 1 |
| UI | Sonnet 5.5 | 1 | Component reuse, tokens and duplication in StatusMenu, StatusGlyph, Popover and the hosts | 0 / 2 / 1 |

### Approver verdict: **DONE** (round 2, Opus 5.5)

> The round-1 blocking issue is fixed and verified in the code. While the menu is open, only Escape reaches the Popover; every other key, modified ones included, stops at the menu, with e2e coverage in the day and week views. The remaining findings are minor. Lint, test and check are green; the one e2e failure was a known frame-timing spec that this change doesn't touch, and it passed when re-run alone.

<details><summary>Deferred items (11)</summary>

| Severity | Title | Reason |
|---|---|---|
| major | Picker open/close wiring is copied in TaskList and CalendarGrid | The two hosts have different selection models, and the shared part is about 20 lines; extract a controller when a third row-anchored menu appears |
| minor | Same duplication, from UI | As above |
| minor | StatusMenu repeats TaskRow's check-box CSS (architecture, consistency ×2, UI) | Deliberate, because the row button keeps its own border for an e2e check; both sides now carry a cross-reference comment; extract when a third consumer appears |
| minor | `validClient` runs twice in `Service.SetPhase` | Harmless; behaviour is unchanged |
| minor | Popover follows its anchor during ancestor transitions, for every Popover user | A justified placement fix with a unit test, and no other behaviour change |
| minor | No test for Ctrl+click, or for the picker closing when its task disappears | No acceptance criterion covers these; Ctrl+click was checked by hand in the real app |
| minor | The Done and In progress tooltips don't mention right-click | Both tooltips already name their status; the discoverability tweak can come later |
| minor | The picker also handles Home and End | Standard menu keys and harmless |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/acceptance/task-statuses/statuses_test.go#L54) | Setting Waiting for review via the API sticks, and priority, day, order, title, notes and links are unchanged |
| [AC-2](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/acceptance/task-statuses/statuses_test.go#L94) | Every status can be set; Done sets the completion time and leaving Done clears it |
| [AC-3](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/acceptance/task-statuses/undo_test.go#L26) | Setting the current status changes nothing: no event, no undo step |
| [AC-4](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/acceptance/task-statuses/errors_test.go#L30) | Unspecified or undefined values are INVALID_ARGUMENT; an unknown task is NOT_FOUND |
| [AC-5](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/acceptance/task-statuses/undo_test.go#L67) | Undo and redo restore and re-apply a status change |
| [AC-6](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/acceptance/task-statuses/statuses_test.go#L115) | Watchers receive the updated status |
| [AC-7](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/acceptance/task-statuses/statuses_test.go#L136) | On a waiting task, Start → In progress, Stop does nothing, Complete → Done, Uncomplete → To do |
| [AC-8](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/acceptance/task-statuses/statuses_test.go#L193) | A waiting task carries over, counts as pending, and blocks the tasks it blocks |
| [AC-9](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/acceptance/task-statuses/statuses_test.go#L216) | A waiting status alone never makes a task blocked |
| [AC-10](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/acceptance/task-statuses/statuses_test.go#L240) | Setting a parent to Done completes its waiting subtask; setting it back to waiting reopens both subtasks |
| [AC-11](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/acceptance/task-statuses/statuses_test.go#L277) | Waiting statuses survive a restart |
| [AC-12](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L163) | Shift+S opens the picker at the check; pressing 4 applies Waiting for review and focus returns to the row |
| [AC-13](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L201) | Arrows and Enter choose; Esc closes without a change |
| [AC-14](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L228) | Right-clicking the check or clicking a waiting tag opens the picker; a plain click still cycles |
| [AC-15](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L123) | On a waiting task, Space and `s` start it, `x` completes it, and `x` again reopens it to To do |
| [AC-16](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L290) | Cmd+Z and Cmd+Shift+Z undo and redo a picker choice |
| [AC-17](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L83) | Each check's description and tooltip name its status; each waiting status has its own tag, and none shows as blocked |
| [AC-18](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L357) | The picker works in week ([and month](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L396)) by key and right-click |
| [AC-19](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L308) | A rejected choice shows at once, then reverts with the quiet notice |
| [AC-20](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L323) | The key hints list ⇧S in the day list ([and week and month](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L423)) |
| [AC-21](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L329) | Shift+S does nothing with no task selected, and types an "S" in text fields |

[Another e2e test](https://github.com/nacx/dayplan/blob/ec83ca7ba9318c36fbf3ddd0081d6e4e3c288b3c/test/e2e/task-statuses.spec.ts#L268) checks that ⌘⌫, `x` and `p` don't reach the task behind an open picker. Ctrl+click and the real-app look were checked by hand.

---
🤖 Generated with [Claude Code](https://claude.com/claude-code)
