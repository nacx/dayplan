# Plan: Hide the keyboard shortcuts behind a ? help icon
Branch: shortcut-help · Worktree: /Users/nacx/src/git-worktrees/dayplan-shortcut-help

UI-only feature: every AC is tested end to end in `test/e2e/shortcut-help.spec.ts` (written by the test writer after slice 0 from the spec and the design's DOM contract), listed in `test/acceptance/shortcut-help/README.md` (no Go acceptance tests: there is no API change). "Green" = `make lint`, `make test`, `make test-e2e` (perf specs re-run alone on failure, per learnings) and `make check`. A fresh worktree runs `make ui-build` once first.

No separate extraction slice: the design's one **Extract** (the views' `HINTS`/`hints` → `shortcutsFor`) can't be a no-behaviour-change refactor, since the data is regrouped and relabelled for the panel and its only old consumer (the footer) is deleted by this feature. The data lands in slice 1 and the old copies are deleted in slice 2.

## Slice 0 — Contracts
- ACs: none
- Goal: the types, the function and the component exist with the design's signatures; nothing is wired.
- Files: create `ui/src/lib/shortcuts.ts` (`Shortcut`, `ShortcutGroup`, `shortcutsFor(mode)` returning `[]`, doc comments as in design.md); create `ui/src/lib/components/ShortcutHelp.svelte` (props `mode`, `open`, `ontoggle`, `onclose`; renders nothing yet); license headers.
- Done when: `make lint`, `make test`, `make check` pass.

## Slice 1 — Corner ? button and the shortcuts panel
- ACs: AC-2, AC-3, AC-9
- Goal: the corner button opens and closes (click on it, press outside) a Popover with the view's grouped shortcuts; the footer is still there.
- Files: `ui/src/lib/shortcuts.ts` (the data table from design.md, labels "next status" / "pick status"); `ui/src/lib/shortcuts.test.ts`; `ui/src/lib/components/ShortcutHelp.svelte` (button per the corner CSS contract, `aria-label`/`aria-expanded`/`aria-haspopup`/`title`, `Popover` with `label="Keyboard shortcuts"` and `inside` = the button, title + view name, groups as `<dl>` with `kbd`, key column `minmax(86px, max-content)` right-aligned); `ui/src/lib/components/ShortcutHelp.test.ts`; `ui/src/App.svelte` (`let help = $state(false)`, renders `<ShortcutHelp mode={view.mode} open={help} ontoggle=… onclose=…>` once in `main` after the views).
- Reuse: `Popover.svelte` with `inside` (as `LinkPopover.svelte:171`), global `kbd`, header button styles.
- Unit tests to add: `shortcutsFor` per mode (groups and order; month adds ⇧↑↓ week; ←→ labelled week/month; `?` shortcuts in View; list has c/⇥/s, grid has n/t); ShortcutHelp: closed renders only the button with `aria-expanded=false`; open renders the dialog with every group and `aria-expanded=true`; button click calls `ontoggle`; press outside calls `onclose`, press on the button doesn't.
- Acceptance (e2e) tests to turn green: AC-2, AC-3, AC-9.
- Done when: green (above).
- Depends on: 0

## Slice 2 — Remove the footer and migrate its tests
- ACs: AC-1
- Goal: no key hints are shown; every test, doc comment and README that relied on the footer follows the panel.
- Files: delete `ui/src/lib/components/Hints.svelte`; `TaskList.svelte` and `CalendarGrid.svelte` drop `<Hints>`, `HINTS`/`hints` and the `Hint` import; `ui/src/lib/windowfit.ts` `MONTH_CHROME` minus the footer's measured height (measure in the running app before deleting it) and its comment; comments in `ScrollRegion.svelte:17-21`, `App.svelte` style comment (`:287-290`); e2e: `test/e2e/calendar.ts` (`hints()` → a helper that opens the panel, comment at :37), `calendar-views.spec.ts:202-307` (`hintsAtBottom` and the fixed sets use the `?` button; remove "short list has its key hints right below the last row"), `link-click.spec.ts:876-885`, `task-statuses.spec.ts:323-327,423-431` ("⇧S pick status"), `priority.spec.ts:185-189`, `priority-filter.spec.ts:145-150,501` (open the panel, then assert), `markdown-notes.spec.ts:70-73` (`clickElsewhere` clicks the header's count text); acceptance READMEs `calendar-views/README.md:60`, `link-ui/README.md:42`, `task-statuses/README.md:47`, `priority/README.md:40` (hints now in the shortcuts panel, see shortcut-help).
- Reuse: —
- Unit tests to add: none (windowfit tests updated if they pin `MONTH_CHROME`).
- Acceptance (e2e) tests to turn green: AC-1.
- Done when: green, including the full `make test-e2e`.
- Depends on: 1

## Slice 3 — Keys: ? toggles, Esc closes, view switch closes
- ACs: AC-4, AC-5, AC-6, AC-7, AC-8
- Goal: keyboard parity and the non-modal behaviour.
- Files: `ui/src/App.svelte` `keydown` (`?` toggles `help`; `Escape` with `help` open closes it and `preventDefault`s, with a comment that this depends on App's window listener being added before the views'), the key-list comment, `$effect(() => { void view.mode; help = false; })`.
- Reuse: App's existing `keydown` and the `$effect` on `view.mode` pattern.
- Unit tests to add: none beyond slice 1 (behaviour lives in App, covered by e2e).
- Acceptance (e2e) tests to turn green: AC-4, AC-5, AC-6 (Esc with `/` and priority filters active, no row selected, focus off the bar; icon; outside), AC-7 (↓ with the panel open; click inside, ↓, Esc), AC-8 (key and tab switches).
- Done when: green.
- Depends on: 1

## Slice 4 — Docs and ADR 0026
- ACs: none (docs for AC-1..AC-9)
- Goal: the repo docs match the behaviour.
- Files: create `docs/adr/0026-shortcut-help-popover.md` (decision, the "Popover keys" exception, tenet 2 amendment); `docs/tenets.md` tenet 2 wording; `docs/design.md` Layout (`:12-15`), "Only the content scrolls" (`:84-89`), Keys table (`?` row; Esc row: closes the shortcuts panel first); re-check ADR 0026 is still free on main and every local branch before committing.
- Done when: `make lint`, `make check` pass.
- Depends on: 3

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 | 2 ✓ (0315be1) |
| AC-2 | 1 ✓ (8bf3d2f) |
| AC-3 | 1 ✓ (8bf3d2f) |
| AC-4 | 3 ✓ (f275f7c) |
| AC-5 | 3 ✓ (f275f7c) |
| AC-6 | 3 ✓ (f275f7c) |
| AC-7 | 3 ✓ (f275f7c) |
| AC-8 | 3 ✓ (f275f7c) |
| AC-9 | 1 ✓ (8bf3d2f) |
