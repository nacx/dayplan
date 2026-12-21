## Reviewer: combined
## Scope checked
- Read the round-2 `context.md`, `diff.patch` (5 files, +55 −19), `checks.md`, the round-1 `verdict.md`, `settled.md`, `implementation-notes.md`, and the spec's AC list.
- Read in the worktree: `today/TodayRows.kt` (`rows`, `RowCache`), `today/Predict.kt` (`predict`, `predictTask`, `restore`), `today/TodayViewModel.kt` (state combine, `shownTask` and its 4 callers, `add`, `delete`, `undoDelete`), `today/TaskSheet.kt` (`NoteField`, `MAX_NOTE`), `shell/MainActivity.kt` (timeout branch, `Build` import), `TodayRowsTest.kt`, `PredictTest.kt`, the new `EntryTextTest.kt`, and `internal/domain/validate.go` (`LineBreaks`, TrimSpace checks).
- Ran greps for callers of `RowCache` and `predictTask` in main and test, for other `Build.VERSION` guards, and for `minSdk` (26). I re-ran no builds; I relied on checks.md (`make check`, `make android-test` and `make android-perf` all exit 0 at f051fc1).

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1, 2, 4 | met | Unchanged since r1. `add` still refuses blank input and adds at the end. |
| AC-3 | met | `add` is now `singleLine(title).take(MAX_TITLE).trim()`, so the title is truncated, then trimmed. The core's `TrimSpace(title) == title` therefore holds. |
| AC-5 – AC-9, AC-11 – AC-15 | met | Behaviour unchanged. `shownTask` now goes through `predictTask` (see PRAC-1 for one narrow gap). |
| AC-10 | met | The note field cleans every `domain.LineBreaks` character through `singleLine`. Covered by `EntryTextTest`. |
| AC-16 – AC-19 | met | The state is still built from `predict(view, edits)`. The cache only reuses rows for entries that are the same object. |
| AC-20, AC-23 | met | Unchanged. Device run 79/79 in r1. |
| AC-21 | settled / human | Human TalkBack check still pending (UX-3 deferred). |
| AC-22 | settled / human | `RowCache` and `predictTask` are now wired in. The notes record the timing re-taken on this code: median 7.5 ms. `make android-perf` 7/7. |

Earlier fix items:
- **FX-1: resolved.**
  - The VM holds one `RowCache`, resets it with the unpredicted core view, `now` and the zone, and passes it to `rows(...)`. Only the state combine uses it, and that runs sequentially on `calls`.
  - `shownTask` uses `predictTask`. The notes are corrected and the timing re-taken.
  - The cache is correct. A row depends only on its `DayTask` (its subtasks and `collapsed` drive `progress`) and on values held fixed until a reset: `view.series`/`day`, `now`, `zone`. A subtask edit rebuilds the parent `DayTask`, so the parent's progress row is rebuilt too.
- **FX-2: resolved.** The `SDK_INT < Q` branch comes before the API 29 call, and `Build` is imported.
- **FX-3: resolved.** `LINE_BREAKS` is identical to `domain.LineBreaks`. Both fields use `singleLine`, `add` truncates then trims, and a JVM test covers every character.

### PRAC-1 [minor] `predictTask` misses subtasks that came back with a pending parent Restore
- **Where:** `today/Predict.kt:44-60`, used by `TodayViewModel.shownTask` (line 227).
- **Rule:** A cheap predictor should agree with `predict` on every row the screen shows.
- **Evidence:**
  1. Delete a parent P that has subtask S. The delete confirms, and a view without P arrives, which settles the Delete edit.
  2. Tap Undo: the pending edit `Restore(P, snapshot)` shows P and S again through `predict`.
  3. Before the undo's own view arrives, tap S's check or open its sheet. `predictTask(view, edits, "S")` finds no S in the base view and no edit with S's id, so it returns null. The tap is silently ignored.

  The old `shownTask`, built on full `predict`, found S. The same edge exists for a subtask of a parent with a pending Delete, but that row is hidden. The window is one undo round-trip, a few milliseconds locally.
- **Fix (when convenient):** If the walk ends with `t == null`, look for S in the snapshot subtasks of the `Edit.Restore` edits, or fall back to `predict(...)`. Add a `PredictTest` case for "subtask of a restored parent".

### CONS-1 [minor] `singleLine` lives in a composable file but the VM uses it
- **Where:** `today/EntryBar.kt:58-63`, called from `TodayViewModel.add` and `TaskSheet.NoteField`.
- **Evidence:** The VM's input rule is defined in a UI file. This continues r1's deferred CONS-1 (limits spread across files).
- **Fix:** Fold it into the deferred CONS-1 tidy-up: put the text rules (`MAX_TITLE`, `MAX_NOTE`, `singleLine`) in one non-UI file.

No ARCH, TEST or blocking/major PRAC findings in the round range.
- TEST: `EntryTextTest` covers the note case FX-3 asked for. `TodayRowsTest.theCacheRebuildsOnlyEditedRows` and `PredictTest.predictTaskMatchesTheFullPrediction` cover the helpers. The JVM acceptance tests pass with the cache in the state path.

## Learnings candidates
- A cheap single-entity predictor (`predictTask`) must cover the structural edits of its container (a parent's Restore/Delete bring back or hide its children), or fall back to the full prediction when the entity isn't found. (android-editing r2 PRAC-1)
