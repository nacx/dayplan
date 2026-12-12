## Reviewer: consistency & duplication (CONS)
## Scope checked
I read the round-2 diff (c00cde2..HEAD) across Go core, domain, proto and generated code, acceptance tests and the UI store and Notice component. I compared the new `#resync` against `start`, `cover`, `#loadRest` and `#consume` in `ui/src/lib/stores/tasks.svelte.ts`, and checked `conventions.md`. I grepped for `sleep`, backoff, `setTimeout` and the length limits (`MAX_TITLE_LEN`, `MAX_NOTES_LEN`). I did not read `settled.md`, `design.md` or `checks.md`, and I did not run the checks.

## Findings
### CONS-1 [major] `#resync` re-implements the watch, page, buffer and replay sequence that `start` and `#loadRest` already own
- Where: `ui/src/lib/stores/tasks.svelte.ts` `#resync` (about lines 245-290), against `start` (about 158-178) and `#loadRest` (about 196-217)
- Rule: reuse of an existing abstraction. `conventions.md` ("Startup follows watch → baseline → snapshot (`start`)") says there is one canonical startup path. Three or more near-copies without an extraction is a major finding.
- Evidence: the store now has three copies of this sequence:
  - `start` opens `watchChanges`, takes the baseline with `it.next()`, fetches pages, sets `#buffered = []`, runs `#consume` and replays the buffer.
  - `#resync` repeats the same watch and baseline steps, then the same `getSnapshot` loop over `pageToken`.
  - `#resync` also copies the `#buffered` replay (`for (const ev of buffered) this.#applyEvent(ev)`) from `#loadRest`'s `finally` block.
  - The page loop appears in `#loadRest` and again in `#resync`. The two differ only in that `#resync` collects pages into a fresh `Map` and `#loadRest` merges them into `#base`.
  - A later change to startup, such as how the range is computed or how buffered events are filtered by revision, has to be made in all three places.
- Fix: extract two private helpers.
  - `#subscribe(signal)` opens the stream, awaits the baseline, sets `#buffered = []` and starts `#consume`.
  - `#fetchPages(range, token?, onPage)` runs the snapshot paging loop.
  - Add a `#flushBuffered()` for the replay.
  - `start` and `#resync` then differ only in the signal, the base replacement and the `#settle` call.
  - Keep them in the same file, inside `TaskStore`.

### CONS-2 [minor] Length limits are duplicated by hand in Go and the UI, and are now counted differently
- Where: `ui/src/lib/stores/tasks.svelte.ts:61,64` (`MAX_TITLE_LEN`, `MAX_NOTES_LEN`), against `internal/domain/task.go` (`MaxTitleLen`, `MaxNotesLen`)
- Rule: the "Validation" convention in `conventions.md` (two layers), plus the API "never hand-write duplicates" principle.
- Evidence: the constants are mirrored by hand (the comment says "(domain.MaxTitleLen)"). This change moves the Go side to counting code points, and the inputs' `maxlength` counts UTF-16 units. So an astral-plane character (an emoji) counts 2 in the UI and 1 in the core. This only makes the UI stricter, never looser, so nothing breaks. It is not a defect, only a note.
- Fix: no action needed now. Optionally note in the `MAX_*` comments that `maxlength` counts UTF-16 units.

## Learnings candidates
- Frontend: add a rule that the `TaskStore` snapshot, watch and replay sequence lives in one place (`start`) and that resubscribe and resync paths must reuse its helpers.
