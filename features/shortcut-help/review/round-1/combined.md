## Reviewer: combined
## Scope checked
I read context.md, spec.md (and did the AC pass before opening design.md), design.md, settled.md, implementation-notes.md, checks.md and the brain rules this feature touches (conventions.md:51/56/68/113/117/121, abstractions.md:112/138, architecture.md:76). I read the whole diff `fc71b51..b685d22`: App.svelte, ShortcutHelp.svelte with its test, shortcuts.ts with its test, TaskList/CalendarGrid, windowfit.ts, tokens.css, the docs and ADR 0026, test/e2e/shortcut-help.spec.ts, calendar.ts and the rewritten specs. I also read Popover.svelte, keys.ts, the views' keydown guards and the tokens. Commands run: git diff and grep (for Escape handlers, stale hint references, duplicate e2e helpers, raw px values) and a check of the minimum window size in main.go. Specialists this round are security, ux and ui, so I only note UI/UX points in passing.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | Hints.svelte is deleted and neither view renders it; the `?` button is fixed in the corner (ShortcutHelp.svelte:50-60, :97-112). e2e AC-1 covers list, week, month and a reload. |
| AC-2 | met | shortcutsFor("list") has the old HINTS set of 18 shortcuts plus `?`. The labels "next status" and "pick status" are in settled.md. Subgrid aligns the columns. e2e checks the contents and the alignment within 1 px. |
| AC-3 | met | grid() adds ⇧↑↓ "week" in the month only, and the ←→ label is the view mode (shortcuts.ts:75-109). Unit and e2e tests cover it. |
| AC-4 | met | App.svelte:156 `?` toggles the panel. e2e AC-4 also checks that `/` still opens the filter. |
| AC-5 | met | `isTextField` returns early (App.svelte:132). e2e covers the bar, a title edit, the notes and a week cell's new-task line. |
| AC-6 | met | The Esc branch comes first and calls preventDefault; the views skip keys with defaultPrevented. Popover `inside` handles the icon click. e2e pins the filter, priority filter and selection preconditions. "Still acts on what it hits" is not asserted, but the capture listener prevents nothing. |
| AC-7 | met | The Popover takes no focus. e2e covers ↓ while open and after a click inside the panel. |
| AC-8 | met | `$effect` on view.mode (App.svelte:118-122). e2e covers both the key and the tab. |
| AC-9 | met | aria-label "Keyboard shortcuts" plus aria-expanded; the panel is a dialog of dt/dd. Unit and e2e tests cover it. |

Checks: lint, test, build and check are green. test-e2e exits 1 only on the `@perf` specs, which also fail on main fc71b51 under the same load. The learnings call this known load noise, so it is not a regression.

### CONS-1 [major] The e2e spec defines its own copy of the shared `helpButton` locator and the panel locator
- Where: test/e2e/shortcut-help.spec.ts:43-50; test/e2e/calendar.ts:166 (`helpButton`, exported) and :175 (the inline `panel` locator in `shortcuts()`).
- Rule: conventions.md:113 says "A helper used by two or more specs lives in fixtures.ts … grep the specs for a helper's name before defining one". conventions.md:121 says shared locators are defined in `fixtures.ts`/`calendar.ts` from the first spec that needs them (reminders r1 CONS-1).
- Evidence: shortcut-help.spec.ts has a private `helpButton` that is identical to the `helpButton` this same feature exports from calendar.ts, which calendar-views.spec.ts imports. The dialog locator `getByRole("dialog", { name: "Keyboard shortcuts", exact: true })` is written twice, once in shortcut-help.spec.ts:49 and once in calendar.ts:175.
- Fix: import `helpButton` from `./calendar` in shortcut-help.spec.ts. Export a `shortcutsPanel(page)` locator from calendar.ts, use it in `shortcuts()` and in the spec, and drop the local copies.

### CONS-2 [major] ShortcutHelp's new style declarations use raw type sizes and spacing instead of tokens
- Where: ui/src/lib/components/ShortcutHelp.svelte:110 (`13px`), :127 (`padding: 14px … 12px`), :135 (`font-size: 12px`), :150 (`gap: 14px …`), :160 (`padding-left: 12px`), :165 (`font-size: 10.5px`), :185 (`font-size: 12.5px`); also tokens.css:21.
- Rule: conventions.md:51 (confirmed by the user on 2026-12-12) says new declarations use tokens for color, type size, spacing, radius and motion; anything smaller than `--text-2xs` gets a token first. The 24 px geometry and the 1 px hairline are allowed to stay raw.
- Evidence: this is a new file, so the convention's exemption for existing literals doesn't apply. `13px` is exactly `--text-sm`. 10.5px is below `--text-2xs` and has no token. 12, 12.5 and 14 are off-scale. The tokens.css comment edited in this diff now says `--text-2xs` is used for "the shortcuts panel", but the panel uses it only for the view-name span (:139). Its headings use 10.5px and its labels 12.5px.
- Fix: use existing tokens (`--text-sm` for the glyph, `--text-xs`/`--text-2xs` for the title, headings and labels, `--space-*` for padding and gaps), or add a named token first for any size that has to stay off-scale. Make the tokens.css comment match. The UI specialist may report this too; merge the findings.

### PRAC-1 [minor] After a click inside the panel and Esc, focus returns to the `?` button, so a later ␣/↵ may act twice
- Where: Popover.svelte onMount teardown (focus goes back to the anchor when `focused`); ShortcutHelp.svelte:64-69.
- Evidence (speculative): a click inside the panel focuses its root. Esc then closes it, and Popover restores focus to the `?` button. The views only skip text fields, so the next ␣ cycles the selected row's status, and the focused button may also activate on keyup and reopen the panel. The design accepted "␣ would toggle the panel" for focus that WebKit's click behaviour leaves on the button, but not this programmatic restore. To confirm: extend AC-7's e2e to press Space after the Esc and assert that the panel stays closed. A possible fix is to pass `restore` as an element that isn't a button, or to skip restoring focus for this non-modal popover.

## Learnings candidates
- The brain is stale; the learn phase must update it as design.md's "Brain updates" says. These entries still name the removed code: conventions.md:51 ("Footer key hints render through `Hints`", "key hints" on `--text-2xs`), :56 (`Hints` fixed in main's column), :117 ("the `HINTS` bar"), abstractions.md:112 (`hints` locator) and :138 (`Hints` row), architecture.md:76 step (e). conventions.md:52/:68 also need App's Esc as the first owner and the exception for the focus-less informational popover.
- e2e helpers that a feature exports to calendar.ts/fixtures.ts must also be imported by that feature's own new spec, not copied into it (CONS-1). This repeats the reminders r1 CONS-1 pattern inside a single feature.

(The verdict is not included here: specialists security, ux and ui are running this round. I will merge their findings and give the verdict when continued.)
