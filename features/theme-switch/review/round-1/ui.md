## Reviewer: UI
## Scope checked
I read the UI part of `diff.patch`: `App.svelte`, `ThemeMenu.svelte` and `tokens.css`. I compared them with `ShortcutHelp.svelte` and `Popover.svelte`, and checked `abstractions.md` → UI components and `settled.md`. I ran no commands beyond reads and greps.

## Findings
### UI-1 [minor] Corner round button duplicates ShortcutHelp's `.help` CSS and hard-codes its 24px size
- Where: `/Users/nacx/src/git-worktrees/dayplan-theme-switch/ui/src/lib/components/ThemeMenu.svelte:214-244` (the `.appearance` rule), compared with `ShortcutHelp.svelte` `.help`
- Rule: Design tokens (`abstractions.md` → UI components): sizes come from tokens. `--corner-strip` already encodes the 24px button.
- Evidence: `.appearance` copies about 20 lines of `.help` (fixed position, 24px circle, `--surface`, `--bar-shadow`, hover, focus-visible, expanded). It also writes `24px` into `right: calc(var(--space-corner) + 24px + var(--space-2))`. If the button size changes, the two components drift apart.
- Fix: Add a `--corner-button: 24px` token next to `--space-corner` and `--corner-strip`, and use it in both components. Extracting a shared `CornerButton` can wait for a third corner button.

## Learnings candidates
- none

Everything else in the UI scope is fine:
- **Reuse:** `Popover` is reused (`role="menu"`, `inside`, `align="end"`), and `Notice` is used through `store.notify`. No component duplicates an existing one.
- **Tokens:** `tokens.css` keeps the dark values in one place. `color-scheme` is set per theme and the old `prefers-color-scheme` media query is gone. No hard-coded colours were added.
- **Visual states:** the menu has no loading, empty or error states, and needs none.
- **Layout:** the fixed corner button sits inside the existing `--corner-strip` padding.
- **Dependencies:** no new libraries.
