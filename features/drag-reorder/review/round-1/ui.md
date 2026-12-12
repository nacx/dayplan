## Reviewer: UI
## Scope checked
I read the UI diff for bfa446f..HEAD: TaskList.svelte, TaskRow.svelte, dnd.ts, flip.ts, motion.ts, the store changes and package.json. I compared them against the abstractions.md UI components table, tokens.css and the existing component patterns. I did not run the app or any commands beyond reading and grepping.
## Findings
### UI-1 [minor] Dragging opacity is a hard-coded literal
- Where: /Users/nacx/src/git-worktrees/dayplan-drag-reorder/ui/src/lib/components/TaskRow.svelte:376
- Rule: Design system: use theme tokens rather than hard-coded values (tokens.css is "every color, space, type, radius and motion value").
- Evidence: `.row.dragging { opacity: 0.4; }`. tokens.css defines no opacity token (grep found none), so there is nothing to reuse. Colors, spacing and motion in the rest of the diff use tokens (`--accent`, `--space-3`, `--motion`, `--ease`).
- Fix: Add a token such as `--drag-fade` to tokens.css, or leave it. Low impact.
## Learnings candidates
- abstractions.md UI components is stale. It does not list the new `ui/src/lib/dnd.ts` (the one drag mechanism, per ADR 0007), `flip.ts` or `motion.ts` (reader for the motion tokens, `cssMs`/`cssVar`). Add them so later features (#8, #11) reuse them.

No component duplication was found. Drag and drop is added to the existing TaskRow and TaskList and builds on the existing glyph style. The new dependency is the pragmatic-drag-and-drop package that ADR 0007 already chose. Reduced motion is handled through the `--motion` token being 0, and there is a keyboard alternative (Alt+Arrow). The list has no new async visual states.
