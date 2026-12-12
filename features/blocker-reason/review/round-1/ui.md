## Reviewer: UI
## Scope checked
I read the UI diff for StatusMenu, TaskRow and StatusGlyph. I read it against the abstractions.md UI components table, the theme tokens in `ui/src/styles/tokens.css`, and the existing popover and line patterns. I ran grep checks that the tokens used (`--link-blocked`, `--separator`, `--text-2xs`, `--surface-hover`) exist and that `isBlockedStatus`/`isWaiting` come from the shared helpers. I did not run the app or the tests.
## Findings
### UI-1 [minor] Expanded status line draws the To do and In progress glyphs inline
- Where: ui/src/lib/components/TaskRow.svelte:955-964
- Rule: component reuse (typescript.md checklist, "reuse existing components"). StatusGlyph is the shared glyph component, and StatusMenu already carries a copy of TaskRow's check styles.
- Evidence: the new `.stline` block hard-codes SVGs for `todo` and `doing`. It uses `StatusGlyph` only for the other statuses. The row's check and the picker already draw these shapes elsewhere. This adds a third copy of the shapes, alongside the already-flagged "change both together" copy.
- Fix: optional. Move the todo and doing shapes into StatusGlyph, or into a small shared snippet, so the three places stay in sync. Not blocking.
### UI-2 [minor] Hard-coded pixel values in new styles
- Where: ui/src/lib/components/StatusMenu.svelte (`.line` padding `5px … 8px`), ui/src/lib/components/TaskRow.svelte (`.stline input` padding `2px 6px`, radius `4px`)
- Rule: design system tokens (use spacing and radius tokens rather than hard-coded sizes).
- Evidence: these sizes are literals rather than `--space-*` / `--radius`. The `17px + var(--space-3)` indent is the existing pattern (TaskLinks.svelte:100), so that one is fine. The literals match the neighbouring link-popover and row styling, so this is low impact.
- Fix: use tokens where an equivalent exists. Otherwise leave as is.
## Learnings candidates
- none. The new components follow the existing Popover, row and link-popover patterns. No duplicate component was introduced, no new library was added, and the picker, row and expanded-row all have their visual states.
