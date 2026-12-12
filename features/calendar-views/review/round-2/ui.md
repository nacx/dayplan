## Reviewer: UI
## Scope checked
I reviewed the round-2 diff `38ea198..HEAD` for `ui/src`: Hints.svelte (new), CalendarGrid, TaskList, CommandBar, LinkPopover, tokens.css and windowfit.test.ts. I also grepped every `<kbd>` use. I ran no builds or tests; I took your checks.md result (lint, test, build and e2e all green) as given.
## Findings
No findings.

- **Component reuse:** the three copy-pasted hint footers and `kbd` styles are now one `Hints.svelte` and one global `kbd` rule in `tokens.css`. This removes duplication and creates none. `Hints.svelte` is the only new component, and no existing one covers key hints.
- **Design tokens:** `Hints.svelte` keeps the existing `--space-1`, `--text-muted` and `--separator` tokens. The leftover 12px, 20px and 11px values were moved as-is from the old footers.
- **`kbd` override:** the scoped `kbd` rule in LinkPopover.svelte still wins over the global one, because Svelte scoping raises its specificity. It overrides only margin, padding and colour.
- **Other `kbd` uses:** the `kbd` elements in CommandBar.svelte (lines 122, 129, 134) now take the global style, which is identical to the one removed.
- **States and layout:** hints still wrap with `flex-wrap`, and the footer is still `aria-hidden`. `reachable` defaults to `matches`, so TaskList's behaviour is unchanged.
## Learnings candidates
- abstractions.md → UI components should list `Hints.svelte` and note that the global `kbd` style lives in `tokens.css`.
