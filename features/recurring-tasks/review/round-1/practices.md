## Reviewer: correctness & best-practices (PRAC)
## Scope checked
Diff ca09ddf..e55ab9b. I read core (series.go, planner.go apply/Complete/Delete/Undo/Redo, undo.go, links.go, tree.go widening), domain (recurrence.go, day.go, task.go), the sqlite migration and store, the adapter (convert.go, server.go), the proto request rules, the UI store (tasks.svelte.ts overlay, mirror and series folding), recurrence.ts, RepeatPopover, TaskRow, TaskList and CalendarGrid. I checked each change against the go, typescript and protobuf review checklists and the brain conventions, and skipped everything already in settled.md and the "accepted" items in implementation-notes.md. Commands run: `go vet ./internal/...` in the worktree, which was clean. HEAD is e55ab9b, the same commit where checks.md records `make lint` exit 0, so the changed files have no new lint violations.

## Findings
### PRAC-1 [major] The list still lets you nest a repeating task, so the core rejects it and the UI rolls back and shows an error
- Where: ui/src/lib/components/TaskList.svelte:487-491 (`indent`), ui/src/lib/stores/tasks.svelte.ts:992-1000 (`#expected` "nest")
- Rule: Conventions TS "Optimistic updates are canonical" and "UX mechanics" (tenets 1 and 9). implementation-notes.md:76 says the UI should not offer to nest a recurring task (indent, or drag under a row whose series is in the map).
- Evidence: `indent` checks only `nestTarget(rows, id, hasChildren)` and then calls `store.nest(id, parent)`. Nothing checks `store.seriesOf`. The `nest` prediction has no series guard either. Failure: select a top-level `↻ daily` task that sits below another top-level task and press Tab. The row moves under the task above at once. Core `checkSeries` returns FAILED_PRECONDITION ("task … of a repeating series can't be a subtask"). The overlay rolls the row back and shows an inline error notice, even though the UI knew in advance this could not succeed. Tasks with subtasks just get a nudge for the same kind of impossible nest (`nudge(id)`). The drag-to-nest drop (MoveTask with a parent) builds the same request with no series check, so it very likely fails the same way. That path should be confirmed with a drag e2e.
- Fix: make the nest predicate treat a task with `store.seriesOf(t)` as not nestable and nudge, like the has-children case. Add the same guard to the drag drop that targets a parent, or to `#expected` for `nest`/`move` with a parent. Add one vitest or e2e case: Tab on a repeating row nudges and sends no NestTask.

### PRAC-2 [minor] `checkSeries` does not check that the open occurrence still belongs to the series, so a series can come back that can never generate
- Where: internal/core/series.go:319-336
- Rule: Spec Terms: "A series has at most one open occurrence at a time", and stopping or restoring must keep generation consistent. The `checkSeries` doc claims it covers "an undo or redo across another client's change".
- Evidence: the rows-after loop checks only that `ser.Open` is live and top-level. Two-client failure:
  1. Client A stops series S, whose open occurrence is T. `lastOpen[S]=T`, and T keeps SeriesID S.
  2. Client B calls SetRecurrence on T. S is inactive, so a new series S2 is created and T.SeriesID becomes S2.
  3. Client A undoes the stop. `keepOpen` restores S with Open=T, and `checkSeries` passes because T is live and top-level.
  
  S is now active with Open=T, but T.SeriesID is S2. `generate` looks up `active(T.SeriesID)`, which is S2, so S never generates again. Meanwhile S's past occurrences show `↻ <old cadence>` again. The user can only clear this by noticing it and pressing Stop on one of them. This is different from the accepted "nested former member" case: here the open pointer itself is inconsistent.
- Fix: in the `seriesAfter` loop, add `case open.SeriesID != id:` returning ErrPrecondition ("the open occurrence %q of series %q belongs to another series"). Add a core unit test for the sequence above.

### PRAC-3 [minor] Copied subtasks inherit the template subtask's SeriesID
- Where: internal/core/series.go:220, internal/domain/task.go:176-191 (`Occurrence` copies `t.SeriesID` for every call)
- Rule: Spec "Recurrence on subtasks" non-goal and "Only top-level tasks can repeat". implementation-notes.md:80 accepts stale-member subtasks only as they are, not spreading to new copies.
- Evidence: `c.Occurrence(s.newID(), next.ID, …)` copies `c.SeriesID`. Normally it is "", but a former member nested while its series was stopped (the accepted case) keeps SeriesID S. Each later generation of its parent then mints a new subtask carrying S. If one of those copies is ever unnested while S is active, it becomes a top-level task showing S's glyph and label even though S never generated it. `checkSeries` doesn't stop this, because unnest makes the task top-level.
- Fix: in `Occurrence`, set `SeriesID` only when `parent == ""` (or clear it for subtask copies in `generate`). Update the doc comment and add a domain test.

### PRAC-4 [minor] The number fields can show non-digits that the draft ignores
- Where: ui/src/lib/components/RepeatPopover.svelte (monthly and every-N inputs: `value={numbers…}` with `oninput={(e) => (numbers.x = e.currentTarget.value.replace(/\D/g, ""))}`)
- Rule: TS checklist (state and display consistency); design "minimal+polished".
- Evidence: with the field at "3", typing "a" sets `numbers.x` to "3" again. The `$state` value doesn't change, so Svelte doesn't write `value` back, and the input still shows "3a". Enter then applies 3, which is not what the field shows. This is plausible with a stray key, since the field is text with `inputmode="numeric"`.
- Fix: also write the cleaned value back to the input (`e.currentTarget.value = cleaned`) in the handler, or use `bind:value` with a getter/setter that strips non-digits.

## Learnings candidates
- When the core adds a precondition that rejects a UI intent ("a task of an active series can't be a subtask"), the same slice adds that predicate to every UI entry point for the intent (Tab indent, drag-under, the line's Tab), so the UI nudges instead of sending a request it knows will fail. implementation-notes.md:76 recorded this as "should", but no slice owned it.
