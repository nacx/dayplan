## Reviewer: combined
## Scope checked
- I read context.md, checks.md, spec.md and settled.md, and did the spec pass from the code alone. After that I read design.md and implementation-notes.md.
- Read the full diff of `ui/` and `docs/`: AddArea.svelte (new), DayCell, NewTaskLine, TaskList, focus.ts with its test, and docs/design.md.
- Traced in TaskList: `line`, `lineAt`, `lineAtEnd`, `openEnd`, `endKeydown`, `indentLine`, `submitBelow`, `closeBelow`, `add`, and `blockEnd` in tree.ts.
- Traced NewTaskLine's blur→tick→onclose ordering against the AddArea click. It runs mousedown, then blur, then a microtask, then click. So a repeated click on an empty end line closes it and opens it again (still one line). A click with a draft keeps the line and calls `focus()`.
- Read the whole e2e spec `test/e2e/list-inline-add.spec.ts` and the acceptance README.
- Ran `git diff e9d6ea1..HEAD` on the e2e spec to check the tests weren't weakened. There are 3 changes: `settled()`, the `linePlus` page-rooted `has:` fix, and focusing Thursday first. The last one is settled in settled.md. None loosens an assertion.
- Searched the codebase:
  - `container-type`: the only size container is AddArea `.fit`, so the `@container` rule can't match the list's area through an ancestor.
  - `focusOnMount` / `setSelectionRange`: the remaining copies are in TaskRow, StatusMenu and the popovers.
  - The conventions.md debt row (line 158).
  - `ScrollRegion` / `PageTrack` `fill`: both already exist.
- Checks: lint, unit, acceptance and check are green. The feature's e2e passes 21/21. The full e2e run failed only 4 `@perf` specs, and main fails the same specs worse under the same load (learning: @perf flakes under load). The real app was launched and the log is clean.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | pass | `openEnd` clears `view.selectedId` and sets `line={parent:null}`. The end line renders after the `each` (TaskList ~1114) and gets focus through `focusOnMount`. Tested by e2e AC-1 (×2, including committing an open title edit). |
| AC-2 | pass | `ScrollRegion fill` + `PageTrack fill` + AddArea `flex:1`. e2e AC-2 clicks more than 600px below the row. |
| AC-3 | pass | `submitBelow` turns `{parent:null}` into `{after:id}` and chains. `add` without `after` appends at the end of the day. e2e AC-3 checks after a reload, plus a carried-over case. |
| AC-4 | pass | `add(…, day, …)` uses the shown day. e2e AC-4 checks against the core for WED and TUE. |
| AC-5 | pass | Blank Enter does nothing (NewTaskLine `submit`). Esc goes through `lineKeydown` (blur, then select last row, which closes the line). An empty blur closes it. e2e AC-5. |
| AC-6 | pass | The end form is rendered after the whole `each`. `blockEnd(rows,"")` is null, so no line is rendered twice. e2e AC-6. |
| AC-7 | pass | Same render path. e2e AC-7 covers a shown completed task and one that is fading out. |
| AC-8 | pass | The empty message sits inside AddArea under `tasks.length===0 && !line`. `endKeydown` blurs on Esc when there are no rows. e2e AC-8 covers today and another day. |
| AC-9 | pass | `open={filter.filtering ? null : openEnd}`. e2e AC-9 covers clicks below the rows, in the middle of the area, and on "No matches.". |
| AC-10 | pass | `add` passes `prio.level`. e2e AC-10. |
| AC-11 | pass | `openEnd` calls `lineEl.focus()` (focusEnd) when `lineAtEnd`. e2e AC-11 checks both near and far clicks. |
| AC-12 | pass | Bar, `n` and Enter on the last row are untouched. e2e AC-12, and the existing add/edit specs are green. |
| AC-13 | pass | AddArea `.hint:not(.fit):hover`, with `hint={!filter.filtering && !line}`. e2e checks show, leave, click lining up with the plus, no hint while filtering or while the line is open, and the empty day. |
| AC-14 | pass, with a gap in the edge-case test (TEST-1) | DayCell passes `hint={!adding && !over}` and `fit`. e2e covers the week column and the month card, but not the "too short" case. |

### TEST-1 [major] The "area too short for the hint" path in the cells (`fit` container query) has no test
- **Where:** `ui/src/lib/components/AddArea.svelte` (the `.fit` size container and `@container (min-height: calc(16px + 1.45em))`) and `test/e2e/list-inline-add.spec.ts` "AC-14: month cards show the hover hint where it fits".
- **Rule:** checklist §3.1 says every AC and every listed edge case gets a test. The spec's edge case reads: "A month card or busy week column whose empty area is shorter than the hint → no hint (AC-14)". AC-14 itself says "a month card whose empty area is tall enough".
- **Evidence:**
  - The only negative cell case in the spec file is Friday's card with "+2 more". That card is hidden by `hint={!adding && !over}` in DayCell, not by the `fit` container query.
  - Nothing exercises a cell that has no "+N more" toggle but has less than one hint row of room, such as a month card holding exactly `cap` rows (its area at `min="tight"`).
  - The design added the size container and the `@container` threshold for exactly that case (ARCH-6). If the query were wrong or missing, the hint would spill over or get clipped in a full card, and the tests would still pass.
- **Fix:** add an e2e case (for example, a month card seeded with exactly the cap number of tasks, so it shows no "+N more", in a viewport where the area left over is shorter than about 34px). Assert that the area's height is below the ghost's height and that `drawn(ghost)` stays false on hover. Optionally, also check that a click there still opens the line (the edge case says "the click still works as before").

### TEST-2 [minor] The outdent change in `indentLine` (back to the end-of-day form) has no test for the case it fixes
- **Where:** `TaskList.svelte` `indentLine`, where the outdent now sets `{parent:null}` when `blockEnd(rows,to)` is the last shown row. This was settled at the design gate and applies to the bar's Tab path too.
- **Evidence:** Existing subtasks e2e covers Tab/Shift+Tab on lines, but no test covers the case where a hidden or filtered task follows P. That case is the point of the change: Tab then Shift+Tab, add, and the task should land after the hidden one at the end of the day, where before it went right after P.
- **Fix:** an e2e case with hidden completed tasks after the last shown block: open the end line by a click, press Tab and then Shift+Tab, add "N", and check the core order shows N at the end of the day.

### CONS-1 [minor] The brain still lists the `focusOnMount` debt and other caret-at-end copies
- **Where:** `.factory/conventions.md:158` still lists `NewTaskLine:69` as a copy. The design said "the debt row is updated to say so".
- **Evidence:** `TaskRow.svelte:426-427` and `StatusMenu.svelte:103-104` do the same thing as `focusEnd` (focus, then caret at the end). The popovers' `focusOnMount` (focus only) stays as it is, by design.
- **Fix:** at the brain update, point the row at `ui/src/lib/focus.ts` and list TaskRow and StatusMenu as `focusEnd` candidates to migrate when they are next touched. No code change this round.

### ARCH-1 [minor] The `@container` threshold repeats `--line` (1.45) and the line padding as raw values
- **Where:** `AddArea.svelte`, the `@container (min-height: calc(16px + 1.45em))` rule.
- **Evidence:** `var()` isn't allowed in container conditions, so the raw value can't be avoided. But the comment doesn't name `--line` (tokens.css:30) or NewTaskLine's 8px padding, so changing the token would quietly break the fit check. The `.row` min-height in the same file does use `var(--line)`.
- **Fix:** expand the comment to say "1.45 = --line (tokens.css), 16px = NewTaskLine's vertical padding; var() is not allowed in container queries".

Out of scope, noted only (the UI specialist owns it): the ghost uses the list row's geometry (8px padding) inside compact month cards. The e2e check that the ghost and the line's plus line up in the month passes.

## Learnings candidates
- A test of "hidden when it doesn't fit" must reach the fit mechanism itself (here the container query). When a cell has two separate reasons to hide the hint (`hint=false` for "+N more", and the `fit` query), each reason needs its own negative case. Otherwise a test that looks like it covers both only covers one.
