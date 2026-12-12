## Summary

There was no way to see only the tasks of one priority. The `/` filter matched text only, so finding "what's high priority" (or "what still has no priority") in a busy day, week or month meant scanning every dot. The per-priority counter in the header now filters: click a count, or press `3`/`2`/`1`/`0`, to show only high, medium, low or unprioritised tasks, in every view and combined with `/`.

**How:**
- `PriorityFilter` (one level at a time) is App-owned next to `Filter` and `Grace`, so it survives view switches and navigation. The views count before applying it, so every count shows what switching to it would give. `tree.rows` gains an `also` predicate, so subtasks follow the same rule as `/` (matching subtasks show under a dimmed context parent).
- The counter's levels become `aria-pressed` buttons, and a fourth "none" level is added. The active level gets a quiet pill and the others fade. Esc clears both filters, from the rows or from the command bar (CommandBar gains a required `onclear`).
- A row whose priority changes out of the filter stays for the usual ~600 ms grace (a second `Grace` instance, cleared on a level change), and only for rows that matched before, so context parents never flash their subtasks.
- API: `AddTaskRequest` gains an optional `priority` (field 7, `defined_only`; omitted means none), so a task added while filtered takes the active level in one RPC and one undo step. ADR 0020 notes the new App-owned state.

Closes #30

## Review

3 review rounds; 13 findings raised, 6 fixed, 7 deferred, 0 rejected. One more change came from the author during review: Esc in the command bar also clears the priority filter.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Architecture | Opus 5.5 | 1 | Layering of the API/core/adapter change, the filter's placement and step order, and ADR 0020 | 0 / 1 / 0 |
| Consistency | Sonnet 5.5 | 1, 2, 3 | Duplicated level/key tables and hint entries, reuse of `Grace`, `Filter`, `tree.rows` and the e2e helpers | 0 / 4 / 0 |
| Practices | Opus 5.5 | 1, 2, 3 | Grace/selection flows, overlapping graces, `Priority.UNSPECIFIED` handling, required callback props | 3 / 0 / 0 |
| Security | Opus 5.5 | 1 | The new `priority` input through protovalidate, the adapter and the core; the digit-key lookup | 0 / 0 / 0 |
| Tests | Sonnet 5.5 | 1, 2, 3 | e2e coverage per AC and per view call site, acceptance-test integrity, fake-clock timing | 2 / 2 / 0 |
| Spec | Sonnet 5.5 | 1, 2, 3 | Each AC and edge case traced through the code over the full range; scope creep | 0 / 0 / 0 |
| API | Opus 5.5 | 1 | `AddTaskRequest.priority` field number, validation and docs; buf format, lint and breaking | 0 / 0 / 0 |
| UX | Sonnet 5.5 | 1, 2 | Counter as a control, key hints, Esc behaviour in the bar and on the rows | 1 / 0 / 0 |
| UI | Sonnet 5.5 | 1 | Counter markup, tokens, states and accessibility | 0 / 0 / 0 |

### Approver verdict: **DONE** (round 3, Opus 5.5)

> All checks are green: make check, lint, test and the full e2e suite. The round-2 fix made `onclear` required and covers the week view's bar Esc with an e2e test. None of the four round-3 reviewers found anything, and the spec reviewer rated every AC and edge case met over the full range, with no scope creep.

<details><summary>Deferred items (7)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | "New task takes the active level" written three times | One-line idiom, all copies correct |
| minor | Digit keys and labels duplicated between `PriorityCounter` and `PRIORITY_KEYS` | Small static tables, covered by e2e |
| minor | Priority aliases copied into a second acceptance package | Two copies only; move to the harness if a third appears |
| minor | ADR 0020 "one Grace and one Filter" wording | Amended in this PR |
| minor | Swipe-preview e2e tests had no tag | Cosmetic; a comment was added |
| minor | `3 2 1 0` hint entry duplicated in two views | Follows the per-view hint-array pattern |
| minor | AC-7/AC-12/AC-14 e2e flows adapted to the new Esc behaviour | No assertion lost; AC-14 got stronger |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L128) | Clicking the high count shows only high rows and presses that level |
| [AC-2](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L146) | `2`, `1`, `0`, `3` select medium, low, none and high |
| [AC-3](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L167) | Clicking the active level, or its key, again shows every row |
| [AC-4](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L186) | A fourth "none" level counts and filters tasks without a priority |
| [AC-5](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L473) | Week and month cells show only the level, and "+N more" counts only matches |
| [AC-6](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L522) | The filter stays on across ← and → |
| [AC-7](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L543) | It combines with `/`, and either can be cleared alone |
| [AC-8](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L208) | Counts ignore the active level |
| [AC-9](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L223) | The counter stays while filtering, and an empty list shows "No matches." |
| [AC-10](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L244) | With show completed on, done tasks of the level show, dimmed |
| [AC-11](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L264) | A re-prioritised row stays for the grace, then hides; ⌘Z restores it |
| [AC-12](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L314) | A task added while filtered gets the level; one ⌘Z removes it |
| [AC-13](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L588) | Esc clears both filters |
| [AC-14](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L351) | Digits typed in a title or in `/` don't change the filter |
| [AC-15](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L393) | Each level is a button with `aria-pressed` and a descriptive name |
| [AC-16](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/acceptance/priority-filter/add_test.go#L28) | AddTask takes an optional priority: set, omitted, rejected, and one-step undo |
| [AC-17](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L429) | Subtasks follow the `/` rule under a dimmed context parent |
| [AC-18](https://github.com/nacx/dayplan/blob/7c1e235a6304b9ccb9916d7a2ae1cf0a96394db2/test/e2e/priority-filter.spec.ts#L628) | Opening a task from a reminder clears a filter that would hide it |

Also tested: swipe previews show the filtered rows, the week-view grace and add paths, and Esc in the bar in the list and week views.

---
🤖 Generated with [Claude Code](https://claude.com/claude-code)
