## Reviewer: consistency & duplication
## Scope checked
I read the diff `ca09ddf..HEAD` for the Go domain, core, adapter and store changes, the acceptance harness, and the UI status, picker, row, list and calendar files. I searched for existing helpers with grep and by comparing neighbouring code. I did not run the checks.

## Findings
### CONS-1 [major] The picker open/close wiring is copied between TaskList and CalendarGrid
- Where: `ui/src/lib/components/TaskList.svelte:189-195, 455-472, 724-729, 843-854` and `ui/src/lib/components/CalendarGrid.svelte:121-131, 258-281, 610-615, 759-770`
- Rule: two or more near-copies with no extraction is a major finding (reviewer method, step 3). ADR 0008 says every row action works the same in every view.
- Evidence: both files carry the same pieces. These are the `statusing` state, the `pressedOn` guard with its capture-phase `onpointerdowncapture`, `openStatus`, `statusAt`, the `$effect.pre` that drops the picker when its row goes away, and the identical `<StatusMenu … onchoose={…actions.setPhase…; statusing = null}>` block. The "a second click closes" workaround is subtle and now lives in two places. A fix to one would have to be repeated in the other.
- Fix: extract a small controller, for example `ui/src/lib/statusPicker.svelte.ts` next to `grace.svelte`. It would own `statusing`, `pressedOn`, `open(id, anchor, restore, day?)` and `close()`. Alternatively, a `StatusPicker.svelte` wrapper could own the capture handler and the `StatusMenu` block. Both views would then only supply how they resolve the row element.

### CONS-2 [minor] The waiting-check look is declared twice
- Where: `ui/src/lib/components/TaskRow.svelte` (the `.check:is([data-status="feedback"], …)` rules) and `ui/src/lib/components/StatusMenu.svelte` (`.check` styles)
- Rule: duplicated logic.
- Evidence: `StatusMenu` redraws the check's looks by hand: done, doing (inner square) and the dashed waiting border. `TaskRow` keeps the real ones. The `:is([data-status="feedback"], [data-status="review"], [data-status="followup"])` list appears 4 times across the two files.
- Fix: put a `waiting` flag on `StatusInfo` and render `data-waiting`. Or move the check look into a shared `StatusCheck` component or style, so a fourth waiting status touches one place. Only worth doing if CONS-1's extraction touches these files anyway.

### CONS-3 [minor] The store validates the phase range by hand, not with `Phase.Valid()`
- Where: `internal/store/sqlite/store.go:276`
- Rule: reuse an existing abstraction. This diff adds `domain.Phase.Valid()`.
- Evidence: the store checks `phase < int(domain.PhaseTodo) || phase > int(domain.PhaseFollowUp)`. It has to be updated with the bound whenever a phase is added, which is the same duplication `Valid()` was introduced to avoid.
- Fix: use `!domain.Phase(phase).Valid()`. I did not check how `Priority` is handled on that line, so keep it consistent with it.

## Learnings candidates
- Go: the "inverse of the `xToProto` map, with a core-wrapped `ErrInvalid`" pattern (`priorityFromProto` → `phaseFromProto`) is followed correctly. If it is not in `conventions.md`, it could be documented.
- UI: no rule exists for the popover-owner pattern (`statusing`/`linking`, `pressedOn`, restore-focus). Adding one would make the next owner of a popover reuse a shared controller.
