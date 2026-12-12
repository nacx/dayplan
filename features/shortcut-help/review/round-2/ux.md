## Reviewer: UX
## Scope checked
Round-2 diff (a536ac6): the tokenised styles in ShortcutHelp.svelte, the new tokens in tokens.css, and the e2e helper consolidation. I read the diff and checked the token values in tokens.css. I did not run the app or the e2e suite.
## Findings
No findings. The token swaps keep the same rendered values: --text-sm is 13px, --space-panel is 14px, calc(2*--space-2) is 12px, --text-popover-title is 12px, --text-popover is 12.5px, and --text-3xs is 10.5px. The panel's look, labelling and behaviour are unchanged, and the dialog and button accessible names are still asserted through the shared `shortcutsPanel` and `helpButton` helpers.
## Learnings candidates
- none
