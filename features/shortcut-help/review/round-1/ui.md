## Reviewer: UI
## Scope checked
I read the round-1 context, diff.patch, settled.md and the abstractions UI table. I read ShortcutHelp.svelte, shortcuts.ts, the App.svelte, ScrollRegion, windowfit and tokens.css changes, and Popover.svelte. I grepped `ui/src` for leftover `Hints` references. I did not run lint or tests; checks.md reports them green.
## Findings
No findings.

- Component reuse: ShortcutHelp is built on the shared `Popover` (anchor, Esc, outside press, `inside` for the toggle). It uses the global `kbd` style. It adds no duplicate button, popover or layout primitive. The old `Hints.svelte` is deleted and no `Hints` references remain in `ui/src`.
- Design system: styling uses the existing tokens (`--space-*`, `--surface`, `--bar-shadow`, `--focus`, `--accent`, `--text-muted`, `--text-faint`, `--text-2xs`, `--z-popover`, `--motion-fast`, `--ease`). The same CSS approach as the sibling components is used (scoped styles).
  - The 24px size, 13px/12.5px/10.5px font sizes and the 12px/14px paddings are hard-coded. They are one-off sizes in a component whose layout the user approved from a prototype, so I did not raise them.
- Layout: the `?` button sits in main's existing 32px bottom padding, and Popover's `placePopover` keeps the popover inside the window.
- Frontend conventions: App owns the open state, `onclose` and `ontoggle` are required props, and a view switch closes the panel. The Esc handling relies on window-listener ordering, which is documented in a comment and covered by e2e.
- Visual states: the control is a toggle with no async path. `aria-expanded` and the focus-visible style are present, so loading, empty and error states do not apply.
## Learnings candidates
- `abstractions.md` → UI components still lists `Hints` ("The footer key hints. Never per-component hint markup"). That component is deleted. Replace the row with `ShortcutHelp` (corner `?` button plus Popover-based shortcuts panel) and `shortcuts.ts` (`shortcutsFor`, the per-view key list that must be updated with `docs/design.md`'s Keys tables).
