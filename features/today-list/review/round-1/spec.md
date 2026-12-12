## Reviewer: spec compliance (SPEC)
## Scope checked
I read spec.md, settled.md and implementation-notes.md. I traced the ACs through the core, adapter and UI code, the acceptance tests and the e2e specs, and checked the diff stat. I read checks.md rather than re-running it: lint, unit, acceptance, e2e (33/33, no fixme), breaking and check are all green. I did not run the code myself, and the AC verdicts below rest on the notes, the file list, the green checks and targeted greps, not a line-by-line trace of every UI path.

| AC | verdict | evidence |
|----|---------|----------|
| AC-1 | met | test/acceptance/today-list/tasks_test.go; core AddTask in internal/core/planner.go |
| AC-2, AC-3 | met | UpdateTask in planner.go:~150-175; field mask handled in convert.go `updateFromProto`; tasks_test.go |
| AC-4 | met | `Task.Complete` and `InRange` in internal/domain/task.go; ADR 0015 |
| AC-5, AC-6 | met | tasks_test.go; planner.go Uncomplete/Delete |
| AC-7, AC-8, AC-9, AC-10 | met | internal/core/undo.go; test/acceptance/today-list/undo_test.go |
| AC-11 | met | errors_test.go; one caveat, see SPEC-1 |
| AC-12 | met | internal/core/page.go; snapshot_test.go |
| AC-25 | met | planner.go `newRank`; AddTask.after_task_id; tasks_test.go |
| AC-13 | met | test/e2e/add.spec.ts |
| AC-14 | met | test/e2e/edit.spec.ts, including the reload case |
| AC-15 | met | edit.spec.ts |
| AC-16 | met | notes.spec.ts |
| AC-17 | met | complete.spec.ts; `leaving` set and the `--grace` timer in TaskList |
| AC-18 | met | show-completed.spec.ts; the pref is stored by prefs.ts |
| AC-19 | met | delete.spec.ts |
| AC-20 | met | undo.spec.ts |
| AC-21 | met | keyboard.spec.ts, which covers every key in the table |
| AC-22 | met | never-wait.spec.ts |
| AC-23 | met | failure.spec.ts; Notice.svelte |
| AC-24 | met | rollover.spec.ts; Today in today.svelte.ts runs a 30 s check plus a midnight timer |

Edge cases are covered by the notes and tests:
- Blank add, empty title deleting the task, and unknown ids.
- Empty undo/redo history.
- Completing during the grace period then undoing.
- Midnight while editing.
- An empty today.
- The failed-undo-keeps-its-step case, which settled.md covers.

No non-goal was implemented: there is no drag-and-drop, search, clock times or persisted undo history. No unsettled deviation changes user-visible behaviour. The notes' deviations are either internal or listed in settled.md.

## Findings
### SPEC-1 [major] Title length limit counts bytes in the core but characters in the spec, UI and proto
- Where: internal/core/planner.go:431-437, internal/domain/task.go:43-44, api/dayplan/v1/planner.proto (title `max_len: 1000`), ui/src/lib/stores/tasks.svelte.ts (`MAX_TITLE_LEN`, used as the input `maxlength`)
- Rule: spec "Editing": "title ≤ 1000 characters. The UI stops input at the limit."; AC-11 and the Edge cases line "Over-long input → the UI caps it, the API rejects it".
- Evidence: the UI `maxlength` counts UTF-16 code units, and the proto `max_len` counts characters (protovalidate). `validTitle` rejects anything over 1000 bytes. A title of 400 CJK characters, or about 300 emoji, is accepted by the UI and the proto but is over 1000 bytes. The core returns invalid-argument, so the UI rolls back and shows "Couldn't save — change reverted". The user's own input is discarded although it is within the limit the spec states and the UI enforces. The notes limit has the same mismatch (100 000 bytes in the core against `maxlength` in the UI).
- Fix: make the limit consistent. Either count runes in `validTitle` and the notes check (`utf8.RuneCountInString`, and update the domain constant docs), or state in the spec that the limit is bytes and have the UI cap by UTF-8 byte length. Add a multibyte case at the limit to the core and acceptance tests.

## Learnings candidates
- Limits shared by the proto, the core and the UI should say in one place whether they count bytes or characters. Protovalidate `max_len` counts characters, and a core check with `len()` counts bytes.
