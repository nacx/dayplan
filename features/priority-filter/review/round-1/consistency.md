## Reviewer: consistency & duplication
## Scope checked
I read the diff 5d6fa8e..HEAD across Go core and adapter, UI (priority-filter, PriorityCounter, TaskList, CalendarGrid, App, actions, grace, tasks store), e2e and acceptance helpers. I compared each new unit against existing code and against conventions.md and abstractions.md using grep and diff. I did not run the test suite.

## Findings
### CONS-1 [minor] The "new task takes the active filter's level" default is written three times
- Where: ui/src/lib/components/CalendarGrid.svelte (`const level = () => prio.level ?? Priority.UNSPECIFIED`); ui/src/lib/components/TaskList.svelte (the `store.add(trimmed, day, after, parent, prio.level ?? Priority.UNSPECIFIED)` call); the same idiom inline in the CalendarGrid add path.
- Rule: abstractions.md says to extend an existing abstraction rather than copy a rule. The ≥2 near-copies rule applies, but the copies are one-liners, so this stays minor.
- Evidence: PriorityFilter already owns `level`, `matches` and `leaves`. The "default priority for a new task" rule is spelled out separately in each view.
- Fix: add `get addPriority(): Priority { return this.#level ?? Priority.UNSPECIFIED; }` to `PriorityFilter` in ui/src/lib/priority-filter.svelte.ts. Use it in all three places. Then `Priority` no longer needs importing in TaskList and CalendarGrid for this purpose.

### CONS-2 [minor] Digit keys and level labels are duplicated between PriorityCounter and priority.ts
- Where: ui/src/lib/components/PriorityCounter.svelte (the `LEVELS` table with `key: "3"` etc.); ui/src/lib/priority.ts (`PRIORITY_KEYS`, existing `LABELS` / `priorityLabel`).
- Rule: single source of truth; abstractions.md reuse.
- Evidence: the key-to-level mapping exists in `PRIORITY_KEYS` and again as `key` fields in `LEVELS`, which feed the tooltip text. The hint rows `{ keys: ["3","2","1","0"], label: "priority" }` are repeated in TaskList and CalendarGrid. The names high/medium/low are also in `priorityLabel`. "no" versus "none" differs only for the accessible name.
- Fix: derive the tooltip key from `PRIORITY_KEYS`, for example by inverting it in priority.ts. Alternatively add a test that the two tables agree. Optionally export the shared hint entry from priority.ts.

### CONS-3 [minor] Short priority-constant block copied into a second acceptance package
- Where: test/acceptance/priority-filter/helpers_test.go:37-43; the original is at test/acceptance/priority/helpers_test.go:37-43.
- Rule: the ≥2 near-copies rule; the harness package holds the shared helpers.
- Evidence: the `none`/`low`/`medium`/`high` aliases of `dayplanv1.Priority_*` are identical in both packages. The priority-filter `client` and `seed` consts differ from the other package's `clientA`/`clientB`, so they are not a copy.
- Fix: optional. If a third copy appears, move the aliases into test/acceptance/harness (for example `harness.PrioHigh`). For now, say in the helper's comment that it mirrors the priority package.

## Learnings candidates
- none. Reuse was sound: `Grace`, `Filter`, `rowActions`, `store.rows` (an `also` predicate) and `priorityCounts` were all extended rather than copied. The new `PriorityFilter` follows the `Filter` pattern. No "Do NOT imitate" patterns were used. The abstractions catalogue should get entries for `PriorityFilter`, `PRIORITY_KEYS` and the e2e `seedWith` / `counter` helpers in the learn phase.
