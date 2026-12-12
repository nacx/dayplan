## Reviewer: architecture
## Scope checked
I reviewed `git diff ca09ddf..HEAD` (9 commits) in /Users/nacx/src/git-worktrees/dayplan-task-statuses. The Go side covered proto, domain, core, store, connectapi and the harness promotion. The UI side covered status.ts, actions.ts, the TaskStore op, Popover, StatusMenu, StatusGlyph, TaskRow, TaskList, CalendarGrid and DayCell. I checked it against architecture.md, abstractions.md, conventions.md, ADRs 0005/0008/0011/0013/0014/0015/0019, and the feature's design.md, settled.md and implementation-notes.md. I ran read-only git and grep only. I relied on the lint, test and breaking results in checks.md and did not re-run them.

Overall the code matches the design:
- **Dependency rules hold:**
  - domain has no new imports.
  - core takes only domain types.
  - The adapter does the proto↔domain mapping through `phaseFromProto`, built the same way as `priorityFromProto`.
  - The store raises only its wide-int read bound (`store.go:276`), as the settled ARCH-1 entry asks.
  - The UI reaches the core only through the generated client.
- **Single write path:** `Service.SetPhase` reuses `setPhase` → `apply`, so `tree` runs the cascade and no new undo kind is added. The response carries `upserted` the same way StartTask's does.
- **UI store:** the new op goes through `#intent`/`#expected`/`#call`. The existing `cascade` mirror covers subtasks, because it keys on Done transitions, not on op kinds.
- **Popovers:** both hosts mount `StatusMenu` after `PageTrack`.
- **Acceptance helpers:** `Link`, `WantCode` and `WantBlocked` were promoted to the harness, and `SetPhase` was added next to `Start`/`Complete`. The task-statuses folder holds only helpers specific to this feature.

The three deviations in implementation-notes are architecturally sound:
- `pressedOn` lives in the host. Lifecycle guarantees the host's window capture listener registers before Popover's.
- `statusing.day` copies the existing `adding.day` pattern.
- The transition-following logic sits in the shared Popover rather than in a host. That is the right place for it.

`StatusGlyph.svelte` is a component the design did not name. It is a justified extraction with two users, TaskRow and StatusMenu.

## Findings
### ARCH-1 [minor] The check-box look is defined twice: TaskRow and StatusMenu
- Where: ui/src/lib/components/StatusMenu.svelte:142-176; ui/src/lib/components/TaskRow.svelte (the `.check` rules, including the new waiting `:is([data-status=…])` rules near :899-915)
- Rule: abstractions.md says to reuse or extend before writing anything new. The design's Reuse analysis expects the status look to come from one shared source (`lib/status.ts` plus shared glyphs).
- Evidence: StatusMenu has its own scoped copy (about 35 lines) of the row check's box styles for todo, doing, waiting and done. Size, radius, border colours, the doing `::after` square and the dashed waiting border are all repeated. If the look changes, both files need editing, and nothing fails if one is missed. implementation-notes slice 4 records this on purpose: TaskRow's button has to keep the border itself, because the AC-17 e2e reads `border-top-style` on the checkbox.
- Fix: move the box look into StatusGlyph behind an optional `box` mode. StatusMenu would render `<StatusGlyph status boxed />`, and TaskRow would keep its button-level border rules. Then only TaskRow's interactive states (hover, focus) live outside the shared component. Another option is to leave it, but add a comment in both places that points at the other copy. The copy is small, so leaving it in the loop is acceptable.

## Learnings candidates
- abstractions.md lists `isDone` / `isDoing` in `ui/src/lib/phase.ts` as confirmed ("priority-marker learn 2026-12-06"), but that file does not exist on main or on this branch's base (`ca09ddf`): priority-marker (#41) has not merged. The catalogue's own rule says such entries need the `(branch: priority-marker)` marker, and this one lacks it. A reviewer reading the catalogue would wrongly flag `status.ts` as missing a reuse.
- For the learn phase, add these to abstractions.md: `lib/status.ts` (`STATUSES`/`statusInfo`/`isWaiting`, the single status table), `StatusGlyph.svelte`, `StatusMenu.svelte`, Popover's new `role`/`restore` props and its anchor-follow during ancestor transitions, `RowActions.setPhase`/`transition`, and `TaskStore.setPhase`. Also record the host recipe for a row-anchored menu: `statusing` state, a close effect, `pressedOn` window capture, and mounting after `PageTrack`. The calendar host for link-ui would reuse that recipe.
