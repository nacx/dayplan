## Summary

Linking tasks could only be started with the `l` key, and only in the day list: a mouse user couldn't link at all, and the week and month views couldn't link even from the keyboard. The row glyphs that show links were faint grey, so blocked tasks were easy to miss.

**How:**
- The row's link glyph is now a button that opens the existing link popover. Clicking it again closes the popover. Rows without links show a faint chain only on hover or selection, so rows at rest gain no chrome.
- Blocked glyphs are rose and linked glyphs are blue, from new `--link-blocked` / `--link-linked` tokens in light and dark. They have ≥ 3:1 contrast and differ in shape and name, so color is never the only cue. Done rows dim them like the priority dot.
- The week and month views gain `l`, the glyph click, their own link popover and the `l` hint. A small `Linking` holder is shared by both views, and `Popover` gains an `inside?` predicate so the anchor's own toggle doesn't count as an outside press.
- Row entry points that take a task ID ignore tasks that are already gone, which replaces a row-side blank-title guard on the notes glyph.

Closes #33

## Review

2 review rounds; 14 findings raised, 1 fixed, 9 deferred, 4 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Architecture | Opus 5.5 | 1 | UI-only placement, the `Linking` holder and `Popover inside?` against the design, and overlap with in-flight branches | 0 / 2 / 0 |
| Consistency | Sonnet 5.5 | 1, 2 | Duplicated guards, popover wiring and e2e helpers across the two views and the specs | 0 / 3 / 0 |
| Practices | Opus 5.5 | 1, 2 | Toggle race, blank-title deletion, period-change and anchor lookup paths; Svelte/TS practices | 0 / 2 / 1 |
| Security | Opus 5.5 | 1 | Escaping of titles in names and tooltips, attribute spread, selectors, dependencies | 0 / 0 / 0 |
| Tests | Sonnet 5.5 | 1, 2 | AC coverage, coverage of the moved guard, and flakiness of the new e2e specs | 1 / 2 / 0 |
| Spec | Sonnet 5.5 | 1, 2 | Each AC traced through the glyph, list and calendar code; full range in the last round | 0 / 0 / 1 |
| UX | Sonnet 5.5 | 1 | Accessible names and the popover affordance of the glyph button | 0 / 0 / 2 |
| UI | Sonnet 5.5 | 1 | Component reuse, token use and styling of the glyph in rows and calendar cells | 0 / 0 / 0 |

### Approver verdict: **DONE** (round 2, Opus 5.5)

> The round-1 fix adds two e2e tests that pin the unknown-ID guards: a cleared title plus a glyph click deletes the task, moves the selection and opens nothing. No reviewer raised a blocking or major finding, and every acceptance criterion is met across the full range. The one e2e failure is a pre-existing test that didn't reproduce on re-run.

<details><summary>Deferred items (9)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | (3 findings) The unknown-ID guard is spelled two ways here and on main after reminders; one guard is checked twice through `select` | Keep one spelling per view when merging main |
| minor | Two ways of making a second trigger click close a row popover (`Popover inside?` here, `pressedOn` in the status menu) | Pick one when the next row-anchored popover lands |
| minor | Similar link-popover wiring in TaskList and CalendarGrid | Extract only if a third view needs it |
| minor | Duplicated e2e seed and row helpers (`seedComplete`, `seedPriority`, `row`, `writes`) | Move them to `fixtures.ts` when next touched |
| minor | Two header-comment lines run past 100 columns (TaskList, TaskRow) | Cosmetic |
| minor | Glyph names asserted in e2e only in the day list | Same component, already unit-tested |
| minor | `links.spec.ts` "Cmd+Z undoes a link…" flaked once (type-ahead then Enter) | Pre-existing test; passed 128/128 on re-run |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L300) | The blocked glyph uses the blocked color, apart from the high-priority dot, in light and dark |
| [AC-2](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L324) | The linked glyph uses the linked color, which is none of the blocked, priority or accent colors |
| [AC-3](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L370) | A blocked task that also has other links shows only the blocked glyph |
| [AC-4](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L388) | Blocked and linked differ in shape and name, and the tooltip counts the unfinished blockers |
| [AC-5](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L418) | A done row dims its link glyph like its priority dot |
| [AC-6](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L487) | Clicking the glyph selects the row and opens the same popover as `l` |
| [AC-7](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L569) | An unlinked row shows a faint glyph only when hovered or selected, and it opens the popover |
| [AC-8](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L605) | Linking by mouse turns the glyph blocked in place, and one undo removes the link |
| [AC-9](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L638) | A second click closes the popover; another row's glyph moves it there |
| [AC-10](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L671) | A glyph click doesn't expand, edit or change the task |
| [AC-11](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/links.spec.ts#L83) | The `l` keyboard flow, Esc and focus return work as before (existing link specs) |
| [AC-12](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L705) | `l` links the selected task in the week and month views, including a carried-over row |
| [AC-13](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L794) | Clicking a glyph in a week cell selects the task and opens the popover |
| [AC-14](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L817) | Unselected compact month rows show no glyph; a selected one does and it opens the popover |
| [AC-15](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L844) | The calendar popover closes when its task goes away or the period changes |
| [AC-16](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L877) | The week and month key hints list `l` → link |
| [AC-17](https://github.com/nacx/dayplan/blob/c6c9e1839d837428ae248f0ca2219998fab7d949/test/e2e/link-click.spec.ts#L445) | Both link colors are defined in light and dark with ≥ 3:1 contrast on every row background |

Edge cases: a glyph click during another row's title edit, and on a row whose title was cleared (list link glyph and week notes glyph), are covered too.

---
🤖 Generated with [Claude Code](https://claude.com/claude-code)
