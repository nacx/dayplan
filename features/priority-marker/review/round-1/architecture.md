## Reviewer: architecture
## Scope checked
I reviewed the production diff d0e8f45..HEAD in /Users/nacx/src/git-worktrees/dayplan-priority-marker: App.svelte, CalendarGrid.svelte, TaskList.svelte, TaskRow.svelte, the new PriorityCounter.svelte, priority.ts, the new phase.ts, order.ts and stores/tasks.svelte.ts. I checked it against design.md, settled.md, implementation-notes.md, and the brain's architecture, abstractions and conventions. I grepped `ui/src` for leftover phase predicate copies and for pure helpers that import the store. I did not re-run the round-1 checks recorded in checks.md (lint, test, e2e, check and build all passed).

## Findings
### ARCH-1 [minor] One inline copy of the done test is left in links.ts
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-marker/ui/src/lib/links.ts:54
- Rule: design.md Reuse analysis, "Open/done test: **extract** → `lib/phase.ts`". The extraction exists so pure helpers share one phase predicate.
- Evidence: the change moves `isDone`/`isDoing` into `ui/src/lib/phase.ts` and drops `order.ts`'s private copy. But `links.ts:54` still has its own `prereq.phase !== Phase.DONE`. It is the last hand-written done test in the pure helpers. The phase writes at `tasks.svelte.ts:738,745` are assignments, not tests, so they don't count. The design named only order.ts's copy, so this is not a deviation from it. It is just an extraction left one call site short.
- Fix: optional. Use `!isDone(prereq)` from `./phase` in `links.ts`, when the file is next touched or now.

No other findings:
- **Dependency rules:** no new calls to the core. Counts are derived from loaded store tasks. Generated code is untouched, and nothing below the client changes.
- **Placement:** `priorityCounts` sits next to the other priority helpers. `PriorityCounter` is display only, and its data arrives through the existing header snippet path. The CalendarGrid dedupe is extended (`periodUnique`) rather than copied.
- **Interfaces:** no interfaces were added, which is right since nothing crosses a layer seam.
- **Extraction:** `phase.ts` is pure. The store imports and re-exports it, and `order.ts` and `priority.ts` import `./phase`, never the store, so no import cycle. `actions.ts` still imports the predicates through the store re-export, which matches the design.
- **Rendering:** the header is rendered outside PageTrack, so the slide peek doesn't duplicate the counter.
- **Deviations:** the one code deviation, `.priority svg { pointer-events: none }`, is listed in implementation-notes.md and settled.md. It is local to the component and architecturally sound.
- **ADRs:** none are touched or contradicted.

## Learnings candidates
- abstractions.md needs these entries:
  - `isDone` / `isDoing` in `ui/src/lib/phase.ts`, the pure phase predicates. Pure helpers import them from here, never from the store; the store re-exports them.
  - `priorityCounts` / `PriorityCounts` in `ui/src/lib/priority.ts`.
  - `PriorityCounter.svelte`, display only for now; priority-filter (#30) is agreed to make it clickable and add "none".
  - Under "UI components", the TaskList/CalendarGrid `header` snippet arguments, now `(counts, PriorityCounts)` and `(PriorityCounts)`.
- abstractions.md "Row glyph button idiom" still names `.quiet` for the empty priority ring and says ending an edit "shows the priority dot". After this feature the ring is `.empty`, always visible. While the title is edited, `span.glyph.slot` holds the dot's place. Glyph SVGs get `pointer-events: none` so a drag pressed on the dot still drags. This item is already in the feature's learnings inbox.
