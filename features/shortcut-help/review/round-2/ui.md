## Reviewer: UI
## Scope checked
Round-2 diff (4 files) plus a grep of the new tokens in /Users/nacx/src/git-worktrees/dayplan-shortcut-help/ui/src. I did not run the app or the e2e suite. I checked that the round-1 hard-coded sizes now use theme tokens, that the new tokens are defined and used, and that the e2e helper move into calendar.ts is a clean dedupe.
## Findings
No findings. The new tokens (`--text-3xs`, `--text-popover-title`, `--text-popover`, `--space-panel`) are defined in tokens.css and used in ShortcutHelp.svelte. The `font: 600 var(--text-sm) / 1 var(--font)` shorthand is valid CSS. The `calc(2 * var(--space-2))` values keep the old 12px. The e2e `shortcutsPanel` and `helpButton` helpers now live in one place, test/e2e/calendar.ts.
## Learnings candidates
- none
