## Reviewer: spec compliance
## Scope checked
Read spec.md, settled.md and implementation-notes.md. Traced the link/unlink/search path from the core (internal/core/planner.go, links.go) through the adapter to the UI (LinkPopover, TaskList, TaskRow, links.ts, tasks.svelte.ts). I did not re-run the gates and relied on checks.md, which reports lint, test, build, check and 50 e2e passing with AC-16..23 included. I did not run the code myself.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | planner.go LinkTasks, `relations` applied on Snapshot and events; acceptance links_test |
| AC-2 | met | Blocked derived live on every read; UI mirror `isBlocked` (links.ts) |
| AC-3 | met | Soft link is not counted by `domain.Blocked`; roles DEPENDS_ON and NEEDED_BY |
| AC-4 | met | `validPair` rejects a == b with ErrInvalid (planner.go) |
| AC-5 | met | `checkCycles` in `apply` returns ErrPrecondition; soft links are exempt |
| AC-6 | met | one link per pair (`PairOf`), replace via `linkChange(before, after)` |
| AC-7 | met | `old == l` returns without calling `apply`, so no undo step; UnlinkTasks with no link also returns early |
| AC-8 | met | UnlinkTasks via `linkChange(p, &old, nil)` |
| AC-9 | met | `step.linksBefore/After`, `inverse` swaps both |
| AC-10 | met | `Service.relations` hides links to deleted tasks; undoing the delete restores them |
| AC-11 | met | `getBoth` returns NotFound |
| AC-12 | met | Snapshot `Related` (planner.go); UI `#loadRange` folds `related` into the store |
| AC-13 | met | `affected()` widens the event to live neighbours; relations are carried in the event |
| AC-14 | met | SearchLinkCandidates: unfinished, top-level, excludes self, clamped to 20, closest day first |
| AC-15 | met | no pending or action gating added |
| AC-16 | met | `l` in TaskList.svelte; LinkPopover stays open and clears the filter in `choose()`; e2e links.spec.ts:131 |
| AC-17 | met | Tab toggles the kind; TaskRow `{#if blocked}{:else if linked}`; e2e :161 |
| AC-18 | met | `roleOf` toggle in LinkPopover `choose()`; e2e :200 |
| AC-19 | met | `disabled()` with the "would create a cycle" note; a linked candidate is never disabled; e2e :223 |
| AC-20 | met | TaskLinks.svelte; related tasks resolve outside the loaded days; e2e :257 |
| AC-21 | met | link and unlink ops go through `#intentMany` as one undo step; e2e :284 |
| AC-22 | met | `store.blocked()` derives from the view; e2e :311 |
| AC-23 | met | Popover Esc and outside pointerdown call `onclose`; e2e :326 |

The edge cases are covered:
- No matches: a quiet "No matching tasks" line shows only after the first answer.
- Rollback: link and unlink go through the existing optimistic-op path, so rejections roll back with the usual notice.
- Subtasks: the core API treats them like any task, and search excludes `ParentID != ""`, so the UI never offers them.
- Non-goals: none implemented. Blocked tasks are not locked, the Dock badge is unchanged, and there is no jump-to and no cross-day `/` filter.

## Findings
### SPEC-1 [minor] Footer hint `l link` was not asked for
- Where: ui/src/lib/components/TaskList.svelte (footer, `<span><kbd>l</kbd> link</span>`)
- Rule: spec Behavior / scope creep (minor, user-visible)
- Evidence: The spec only requires `l` to open the popover; the footer hint is extra. It is consistent with the existing hints and harmless.
- Fix: Keep it and note it in the spec, or drop it.

### SPEC-2 [minor] `predictLink` for an identical link returns a new map
- Where: ui/src/lib/links.ts predictLink
- Rule: AC-7 (an identical link is a no-op and records no undo step)
- Evidence: The core is idempotent, but the UI mirror's `predictLink` always builds a new Map, even when the same kind and direction already exist. The popover never issues that case (same kind toggles to unlink), so I found no way to reach it from the UI. It would only matter if a later caller links directly. I did not check how `#intentMany` handles an unchanged prediction.
- Fix: Return `view` when the existing link already has the same role, or confirm that `#intentMany` doesn't record a step for an unchanged prediction.

### SPEC-3 [minor] Link glyph may linger briefly after an optimistic delete of the only linked task
- Where: ui/src/lib/components/TaskList.svelte (`linked={store.linksOf(task.id).length > 0}`)
- Rule: spec Deleted tasks: links are hidden everywhere while the task is deleted
- Evidence: `linksOf` returns the dependent's stored links. An optimistic delete of the other end does not edit the dependent's `links` in the view. Unconfirmed from the code alone: if so, the dependent keeps its link glyph until the server event arrives, because TaskLinks skips unresolved links but `linked` does not. `isBlocked` handles a missing prerequisite correctly.
- Fix: Confirm in the UI, for example with an e2e that deletes the only linked task and checks the glyph. If it lingers, count only links whose other end resolves in the view.

## Learnings candidates
- none
