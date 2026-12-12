## Reviewer: architecture
## Scope checked
Code mode, round 1. I reviewed `git diff 5d6fa8e..HEAD` in /Users/nacx/src/git-worktrees/dayplan-priority-filter: proto, core, connectapi, App.svelte, TaskList, CalendarGrid, PriorityCounter, actions.ts, grace.svelte.ts, priority-filter.svelte.ts, priority.ts, tree.ts, the tasks store and docs. I compared it against design.md, implementation-notes.md, settled.md, architecture.md, abstractions.md, conventions.md and ADR 0020 (docs/adr/0020-calendar-views.md). I read the round-1 checks.md (make lint and depguard are green). I ran no new commands beyond git diff and grep.

The code matches the design's components, contracts and placement:
- **PriorityFilter:** the `matches` arrow, `leaves`, and the `onchange` hook that `prioGrace.clear` runs through are all as designed.
- **Filter order:** the counts are taken from the text-filtered set (`all.filter(filter.matches)` in the list, `periodUnique` from `textRows` in the grid) before the priority predicate runs.
- **tree.ts:** `RowOpts.also` is ANDed in both match sites, so no tree logic is copied.
- **rowActions:** the `prio` argument is required, and the grace only starts for rows that were shown as a match.
- **TaskList hides:** `hide` and `hidePrio` share `moveOff`, and `prioGrace.leaving` is never used as forDay's `keep`.
- **CalendarGrid:** `hidePrio` is `leaves`-based.

Every layer boundary holds:
- The UI reaches the core only through the generated client.
- The adapter maps with `priorityFromProto`, and errors go through `toConnectError`.
- The core validates with `Priority.Valid()` → `ErrInvalid`, and `core.AddTask` takes `domain.Priority`.
- The generated code was regenerated, and the change adds no imports across depguard rules.

The deviations are all listed in implementation-notes.md and are architecturally sound:
- A bar-focused Esc clears only `/`, because CommandBar is untouched.
- The existing `hide` also passes `prioHit`.
- Grid `hidePrio` runs while the id is still in `leaving`.

The AddTaskRequest.priority field without presence is a documented exception that was approved at the design gate, so I don't re-raise it.

## Findings
### ARCH-1 [minor] ADR 0020's "one `Grace` and one `Filter`" wording is now literally false
- Where: docs/adr/0020-calendar-views.md:34-35; ui/src/App.svelte (the new `prioGrace = new Grace()` and `prio = new PriorityFilter(...)`)
- Rule: ADRs and promoted learnings (check 5); ADR 0020 Decision, "One mounted view"
- Evidence: The ADR says App owns "one `Grace` and one `Filter`". App now also owns a second `Grace` and a `PriorityFilter`. The ADR's intent still holds: view-wide state is App-owned and survives view switches. docs/architecture.md:49-53 records the new ownership. The ADR itself has no amendment note, so a reader of the ADR alone sees a contradiction.
- Fix: Add a one-line "Amended by priority-filter" note to ADR 0020 that points at docs/architecture.md:49-53: "App owns the view-wide state (ViewState, Filter, completion Grace, PriorityFilter and its prioGrace)". Or reword it in the learn phase, whichever this repo's ADR convention allows.

## Learnings candidates
- Three abstractions.md entries are stale after this change:
  - Line 67 (`Grace` / `Filter`: "One per app") should list `PriorityFilter` and the second `Grace` (`prioGrace`). It should also note that `Grace.clear()` exists.
  - Line 117 (`PriorityCounter`: "Display-only … three `role=img` levels … hidden when all are 0") should describe it as four `aria-pressed` buttons with `active`/`ontoggle`, shown while a level is active.
  - Line 52 (`tree.ts` `rows`) should mention `RowOpts.also`, the generic second predicate the views use to plug in extra filters.
- conventions.md "Enum request fields" (line 79) should be scoped to set/update requests. A create request whose omitted zero value equals the documented default may use plain `defined_only`. This is already in the feature's learnings inbox, so the item only confirms it.
