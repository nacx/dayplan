## Summary

Tasks were flat: a task that breaks down into steps could only be written as unrelated rows, losing the grouping and any sense of progress. This adds one level of subtasks, edited in place in the day list with keyboard parity, and keeps them consistent in the core for every client.

**How:**
- Core: new intent RPCs `NestTask`, `UnnestTask` and `SetCollapsed`, plus `parent_task_id` on `AddTask` and `MoveTask` (explicit presence: unset keeps the parent). One place in the single write path widens each step so subtasks follow their parent's day, complete and reopen with it, and are deleted with it, each as one undo step; tree invariants are checked on every write, undo and redo included (ADR 0019, refining 0013 and 0017).
- Storage: migration 0003 adds `collapsed` (stored view state that undo keeps) and `completed_with_parent` (so reopening a parent reopens exactly what its completion closed); an in-memory parent → children index keeps writes O(children).
- UI: subtasks render indented under their parent with a hairline guide and a done/total count that is also the collapse control (`c`). Tab and Shift+Tab nest and un-nest, also while typing; Enter on a subtask adds a sibling; drag onto a row's right half nests; Alt+↑/↓ stays within the parent. Cascades are predicted in the store, so every change stays optimistic. Week and month cells show top-level tasks only.
- Docs: the Keys reference gains Tab, Shift+Tab and c, plus a new Subtasks section in the product design doc.

Closes #8

## Review

3 review rounds; 21 findings raised, 9 fixed, 12 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Architecture | Opus 5.5 | 1 | Layer and dependency rules, the single write path, cascades living only in the core, ADR amendments | 0 / 2 / 0 |
| Consistency | Sonnet 5.5 | 1–3 | Duplicated logic across core, store and UI helpers (filter predicate, nest rule, response building) | 1 / 3 / 0 |
| Practices | Opus 5.5 | 1–3 | Cascade, undo, index upkeep and drag/keyboard parity scenarios walked by hand; Go and TS practice | 3 / 0 / 0 |
| Security | Opus 5.5 | 1 | Validation of the new IDs at both layers, loop and depth guards, SQL parameters, UI sinks | 0 / 0 / 0 |
| Test | Sonnet 5.5 | 1–2 | One test per acceptance criterion, unweakened acceptance tests, fake clock use, calendar coverage | 2 / 0 / 0 |
| Spec | Sonnet 5.5 | 1–3 | Every acceptance criterion traced through the code over the full range, scope creep | 0 / 2 / 0 |
| API | Opus 5.5 | 1–3 | Proto additions, presence and CEL rules, error codes, buf lint/format/breaking, doc accuracy | 2 / 1 / 0 |
| UX | Sonnet 5.5 | 1–2 | Key and focus flows, no-op nudges, discoverability of the new keys, accessibility | 1 / 3 / 0 |
| UI | Sonnet 5.5 | 1 | Reuse of tokens and components, styling consistency, reduced motion | 0 / 1 / 0 |

### Approver verdict: **DONE** (round 3, Opus 5.5)

> The round-2 fix narrows the AddTask retry contract to what the code does, with tests for both the live and the deleted case. All four round-3 reviewers found nothing, every acceptance criterion is met, and all checks are green, including e2e with the frame-budget tests.

<details><summary>Deferred items (12)</summary>

| ID | Severity | Title | Reason |
|---|---|---|---|
| API-1 | minor | AddTask/MoveTask don't expand a collapsed parent; only NestTask does | The UI expands it; moving it into the core changes response shapes. The contract is documented in the proto |
| ARCH-1 | minor | "May nest" rule written twice | Mostly fixed by a shared `mayNest`; the core stays the authority |
| ARCH-2 | minor | Two child lookups in the store | Live vs hypothetical views; each is justified |
| CONS-2 | minor | `done`/`isDone` helper repeated | Trivial one-liner; one copy predates this change |
| CONS-3 | minor | Repeated response construction in handlers | Different generated types; a helper would save little |
| UI-1 | minor | Subtask hairline CSS in two components | Cosmetic; make it a token when the check size changes |
| UX-2 | minor | Hint row width not measured | Mostly handled by the new hint; the row wraps |
| UX-3 | minor | Screen readers get no depth cue for subtasks | Known limitation of listbox options |
| SPEC-1 | minor | Alt+↑/↓ nudges at a subtask's sibling edge | Harmless, no state change, matches the Tab no-ops |
| SPEC-2 | minor | Key hints and `completed_with_parent` beyond the spec | Additive; the field is needed for reopen |
| CONS-1 | minor | "Previous open top-level task" rule twice in tree.ts | Two copies in one file; the typing path has no source task |
| UX-1 | minor | `⇥ ⇧⇥ nest` labels two opposite keys | Follows the paired-hint pattern; the Keys doc spells out un-nest |

</details>

## Acceptance tests

| AC | Test | What it checks |
|---|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/nest_test.go#L25) | `TestAC1_NestUnderThePreviousTask` | Nesting B under A makes it A's last subtask, on A's day |
| [AC-2](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/nest_test.go#L74) | `TestAC2_UnnestLandsAfterTheParent` | An un-nested subtask lands right after its parent; siblings stay |
| [AC-3](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/errors_test.go#L57) | `TestAC3_OneLevelOnly` | Nesting a parent, or under a subtask, is rejected and changes nothing |
| [AC-4](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/errors_test.go#L126) | `TestAC4_InvalidNestTargets` | Self, unknown parent and unknown task get their own error codes |
| [AC-5](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/errors_test.go#L176) | `TestAC5_NoNestingUnderADoneParent` | Nesting under a done parent is rejected |
| [AC-6](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/nest_test.go#L94) | `TestAC6_CreateASiblingSubtask` | A task created after S1 lands between S1 and S2 |
| [AC-7](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/nest_test.go#L121) | `TestAC7_CreateAFirstSubtask` | A task can be created directly as a parent's subtask |
| [AC-8](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/undo_test.go#L26) | `TestAC8_NestUnnestAndReparentAreUndoable` | Undo and redo restore parent, position and day |
| [AC-9](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/move_test.go#L25) | `TestAC9_SubtasksKeepTheirParentsDayOnMoves` | Moving a parent to today carries its subtasks; one undo returns all |
| [AC-10](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/nest_test.go#L146) | `TestAC10_NestingAdoptsTheParentsDay` | Nesting takes the parent's day; un-nesting keeps it |
| [AC-11](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/move_test.go#L58) | `TestAC11_ReorderAmongSiblings` | Subtasks reorder among siblings; top-level order is unchanged |
| [AC-12](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/move_test.go#L92) | `TestAC12_ReparentByMove` | A move re-parents or un-nests in one undo step |
| [AC-13](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/errors_test.go#L232) | `TestAC13_MovingAParentIntoASubtaskPositionIsRejected` | A parent can't be moved under another task |
| [AC-14](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/complete_test.go#L45) | `TestAC14_CompletingAParentCascades` | Completing a parent completes its open subtasks; undo reopens only those |
| [AC-15](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/complete_test.go#L79) | `TestAC15_ReopeningAParentReopensWhatTheCascadeCompleted` | Reopening a parent reopens what its completion closed |
| [AC-16](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/complete_test.go#L97) | `TestAC16_CompletingTheLastSubtaskLeavesTheParentOpen` | The last subtask done leaves the parent open |
| [AC-17](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/complete_test.go#L114) | `TestAC17_ReopeningASubtaskReopensADoneParent` | Reopening a subtask reopens its done parent only |
| [AC-18](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/delete_test.go#L26) | `TestAC18_DeletingAParentDeletesItsSubtasks` | Deleting a parent deletes its subtasks; undo restores all |
| [AC-19](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/delete_test.go#L59) | `TestAC19_DeletingASubtaskDeletesOnlyIt` | Deleting a subtask leaves its siblings |
| [AC-20](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/collapsed_test.go#L40) | `TestAC20_CollapsedFlagPersistsAndIsNotUndoable` | Collapsed survives a restart and undo doesn't change it |
| [AC-21](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/acceptance/subtasks/pending_test.go#L24) | `TestAC21_DockBadgeCountsTopLevelOnly` | The Dock badge counts the parent, not its subtasks |
| [AC-22](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/e2e/subtasks.spec.ts#L134) | `subtasks show indented under their parent with a done count` | Subtasks indented below the parent with a done/total count |
| [AC-23](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/e2e/subtasks.spec.ts#L167) | `c collapses a parent from its subtask and expands it again` | `c` hides and shows subtasks, survives a restart |
| [AC-24](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/e2e/subtasks.spec.ts#L227) | `a parent's notes open between it and its subtasks` | Notes show above the subtasks |
| [AC-25](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/e2e/subtasks.spec.ts#L256) | `Tab nests the selected task and Shift+Tab moves it out` | Tab nests and expands; Shift+Tab un-nests; two undos restore |
| [AC-26](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/e2e/subtasks.spec.ts#L313) | `Tab and Shift+Tab nudge where they can't act, recording no undo step` | No-op cases shake and record no undo step |
| [AC-27](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/e2e/subtasks.spec.ts#L373) | `typing x, Tab, Enter, y, Enter after A builds A's subtasks` | Subtasks can be built while typing, focus stays in the field |
| [AC-28](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/e2e/subtasks.spec.ts#L880) | `x completes a subtask, then the parent with its block` | Counts update and a completed parent's block leaves together |
| [AC-29](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/e2e/subtasks.spec.ts#L624) | `Alt+arrows keep a subtask in its parent and move a parent with its block` | Subtasks stay within their parent; parents move with their block |
| [AC-30](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/e2e/subtasks.spec.ts#L717) | `dragging onto a row's right part nests a task and into a gap un-nests it` | Drag nests and un-nests, each undone by one Cmd+Z |
| [AC-31](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/e2e/subtasks.spec.ts#L954) | `the filter shows a matching subtask under its dimmed parent` | Matching subtasks show under a dimmed parent |
| [AC-32](https://github.com/nacx/dayplan/blob/beffc4069f52c3ec706ac06ed1b7b47e093707a0/test/e2e/subtasks.spec.ts#L543) | `Enter on a parent adds a top-level task after its block` | Enter on a parent adds a top-level task after its subtasks |

Still to check by hand in the app: drag to nest and un-nest (including the parent's block preview) and the keyboard flows; the native drag image can't be checked in WebKit e2e.

---
🤖 Generated with [Claude Code](https://claude.com/claude-code)
