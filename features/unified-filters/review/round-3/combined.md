## Reviewer: combined
## Scope checked
- **Inputs read:** the round-3 context pack, checks.md, the whole diff.patch (366bbf90..5e1edbdc, 16 files), spec.md, the round-2 verdict, settled.md (user revisions of 2026-12-24, lines 18–20) and the relevant parts of the feature design.md.
- **Code examined:**
  - `ui/src/App.svelte`: header, filter icon, `stripOpen`, `filterCount`, and the keydown handler at l.175–195.
  - `ui/src/lib/task-filters.svelte.ts`: `SvelteSet` reactivity and `active`.
  - `FilterStrip.svelte` and its test.
  - Android `FilterSheet.kt` `FilterButton`, the `TodayScreen.kt` count line, and `strings.xml`.
  - `docs/adr/0047`, `docs/design.md`, the website docs, and `.factory/abstractions.md`.
- **Commands:** greps for digit-key handling (`PRIORITY_KEYS` in App, independent of the strip), for wording left over from "always shown"/"always visible", and for Android test changes (none in range).
- **Round 2:** it had no fix brief, so there are no FX items to re-check.
- **Scope of this round:** the user's revision of AC-13 (strip hidden behind a header icon; settled l.18), the Android badge beside the funnel (l.19), and Clear always present but disabled.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1–AC-12, AC-14–AC-25 | met (r1/r2; filtering logic untouched in r3) | The r3 diff touches no filter rule, `TaskFilters`, grace or added-task code. The e2e suites now call `showFilters` before using the strip. checks.md: make test-e2e 432 passed; Android FiltersTest/TodayTest/TodayA11yTest 28/28. |
| AC-13 (revised 2026-12-24) | met | **Strip hidden at start:** `let stripOpen = $state(false)` and `{#if stripOpen}<FilterStrip…>` (App.svelte). **One click shows it:** the `.filters` button with `aria-pressed={stripOpen}`. **Count shown whether the strip is open or not:** `aria-label` "Filters: N on" and a visible `.n` span while `filters.active`. **Digit keys work with the strip hidden:** App.svelte:188 calls `filters.togglePriority` outside the strip. The new e2e test "AC-13: the filter icon shows the strip and what is on" covers hidden at start, toggle open, the label with the strip hidden, the rows staying filtered, and Clear. |
| AC-17 (Android indicator) | met | `FilterButton` keeps the accent and now draws the count in an 18 dp circle beside the funnel (settled l.19), with a 48 dp minimum target and a merged node named `filters_chosen`. |

### TEST-1 [minor] No test presses a digit key while the strip is hidden
- **Where:** `test/e2e/unified-filters.spec.ts` (new AC-13 test, ~l.687) and every other digit-key test.
- **Rule:** checklist §3. Revised AC-13 starts from a hidden strip ("Given the mac day list, When the user presses 3…"), and the hidden strip is now the default state.
- **Evidence:** every test that presses `3`/`2`/`1`/`0` calls `showFilters(page)` first. The new AC-13 test opens the strip before pressing `3`. Nothing checks that the digit filters with the strip unmounted and that the icon then reads "Filters: 1 on". The code path is App-level (App.svelte:188), so the risk is low.
- **Fix:** in the new AC-13 test, press `3` before the first `toggle.click()`. Then check that the rows are filtered and the icon is named "Filters: 1 on".

### SPEC-1 [minor] spec.md and the feature design.md still describe the always-visible strip
- **Where:**
  - spec.md Goals: "The status filter is also one click away, with no menu to open first".
  - spec.md Behavior → Indication: "mac: the active option is highlighted in its always-visible control".
  - feature design.md l.53–66: "The strip is always shown"; "Clear ✕ … only while a filter is active".
- **Rule:** findings-format, "artefacts consistent with settled decisions". settled.md l.18 supersedes these, and only AC-13's text was revised.
- **Evidence:** the shipped docs (`docs/design.md`, `website/docs/mac/filtering.md`) are updated. The feature artefacts are not.
- **Fix:** bring the two spec.md sentences and the design.md strip bullets into line with settled l.18. This is documentation only.

### CONS-1 [minor] The brain still says `PriorityCounter` is "always rendered"
- **Where:** `/Users/nacx/src/dayplan/.factory/abstractions.md:265-266`.
- **Evidence:**
  - l.266: "always rendered, inside `FilterStrip`".
  - l.265: describes the strip as "under the header" with Clear, with no mention that the icon toggles it or that Clear is disabled when no filter is on.
- **Fix:** update during learn: the strip is mounted only while the header filter icon is on, and Clear is always present but disabled while nothing is selected.

### PRAC-1 [minor] The Linux WebKit drag regression is hidden by the default, not fixed
- **Where:** checks.md last row; settled.md l.20.
- **Evidence:**
  - settled l.20 records the calendar-drag month bottom-edge failure as a real regression, "to be root-caused and fixed, also with the strip open".
  - At HEAD it passes only because the strip starts hidden (65/65).
  - With the strip forced open it fails 3/3 on WebKitGTK and passes 9/9 on macOS WebKit.
  - The app is macOS-only, so no user is affected today. The fragility is real, though, and CI won't catch it again with the strip open.
- **Fix:** a separate root-cause PR (project flake rule). Optionally, also run calendar-drag once with the strip open, so the hidden default doesn't mask the cause.

Specialist areas (UI/UX), only noticed in passing:
- The `.filters` button has no hover style, unlike the "N done" toggle.
- Clicking Clear disables the focused button, so focus drops to the body. Before this round Clear was removed on click, so focus was lost the same way; this is not a regression.

The Android in-progress accent uses `line.indexOf(doing)` and is guarded by `at >= 0`. The "open" word separates the two numbers, so the match is correct for every count. No finding.

## Learnings candidates
- **Hidden-by-default UI:** when a control becomes hidden by default, every test of the shortcuts that bypass it should exercise the hidden state. Otherwise the suite only tests the opened layout, which users no longer start from.
- **Layout changes that make a failure disappear:** a CI failure that goes away because of a layout default (strip hidden) is masked, not fixed. Keep a probe run with the old layout until the cause is found.
- **Revised ACs:** when the user revises one AC after review, grep spec.md's Goals and Behavior and the feature design.md for the same claim. Here "always visible" and "one click from the header" survived in three places.
