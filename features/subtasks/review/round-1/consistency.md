## Reviewer: consistency & duplication
## Scope checked
I listed the units the diff adds in Go (core, connectapi, harness), the UI (tree.ts, subtasks.ts, order.ts, TaskList) and the acceptance helpers. I grepped the worktree for near-copies and read abstractions.md and conventions.md. I did not read the full conventions file or the design.md reuse analysis, and I did not inspect the Svelte components or the Go core beyond the excerpts I read. I ran no tests.
## Findings
### CONS-1 [major] Task text-match predicate now exists twice, and `Filter.matches` is orphaned
- Where: /Users/nacx/src/git-worktrees/dayplan-subtasks/ui/src/lib/tree.ts:63 and /Users/nacx/src/git-worktrees/dayplan-subtasks/ui/src/lib/filter.svelte.ts:41-45
- Rule: abstractions.md lists `Grace` / `Filter` as the owner of "the `/` filter query and `matches`". Two near-copies exist, and the design did not extract one.
- Evidence: `matches(t, query)` in tree.ts is the same logic as `Filter.matches`, with the query passed in. It tests `!q || title.toLowerCase().includes(q) || notes.toLowerCase().includes(q)`. A grep of non-test code found no callers of `filter.matches`. TaskList.svelte:132 and :576 call the tree.ts version with `filter.query`. If the matching rule changes, for example to also search subtask titles, the two copies can drift apart.
- Fix: keep one implementation. Make `Filter.matches` delegate to the tree.ts `matches`, or remove it if nothing needs it, and update the abstractions.md `Filter` row.
### CONS-2 [minor] `done(t)` / `isDone` helper repeated across four places
- Where: /Users/nacx/src/git-worktrees/dayplan-subtasks/ui/src/lib/subtasks.ts:78, /Users/nacx/src/git-worktrees/dayplan-subtasks/ui/src/lib/order.ts:318, /Users/nacx/src/git-worktrees/dayplan-subtasks/ui/src/lib/tree.ts:70,113, and `isDone` in /Users/nacx/src/git-worktrees/dayplan-subtasks/ui/src/lib/stores/tasks.svelte.ts:1196
- Rule: abstractions.md says to check the catalogue and reuse before writing something new.
- Evidence: The order.ts copy and its comment ("order.ts stays free of the store") are older than this diff. subtasks.ts adds a new private `done`, and tree.ts inlines `phase === Phase.DONE` twice.
- Fix: Optionally move `isDone` to a small store-free module, such as the tree or subtasks module, and import it everywhere. Alternatively, have tree.ts and subtasks.ts import the order.ts helper by exporting it.
### CONS-3 [minor] Six handlers repeat the same `{Task, Revision, Upserted}` response construction
- Where: /Users/nacx/src/git-worktrees/dayplan-subtasks/internal/adapter/connectapi/server.go (Complete, Uncomplete, Start, Stop, Move, Nest and Unnest responses)
- Rule: abstractions.md says `connectapi/convert.go` holds all proto↔domain conversion.
- Evidence: Each handler builds `Task: taskToProto(res.Task, res.Relations), Revision: res.Revision, Upserted: tasksToProto(res.Change.Upserted, res.Change.Relations)`. The responses are different generated types, so a shared helper would have to return the three values or the field set. Duplication this regular is tolerable, but a small helper such as `upsertedOf(res core.Result)` would remove the repeated arguments.
- Fix: Optional. Add an `upsertedOf(res)` helper in convert.go.
## Learnings candidates
- abstractions.md has no entries for the new subtask abstractions. These are `ui/src/lib/tree.ts` (`rows`, `matches`, `nestTarget`, `blockEnd`), `ui/src/lib/subtasks.ts` `cascade` (a prediction mirror of `Service.tree`, with the "change both together" caveat), the Go `Service.tree` / `checkParent` / `put` / `children`, `applied`, and `optionalID`. It also still says the filter's `matches` lives on `Filter`. Add these in the learn phase.
- Convention candidate: a pure UI prediction mirror of a core rule should say so in its header comment and be listed next to `rankBetween`. `subtasks.ts` already does the first part.
