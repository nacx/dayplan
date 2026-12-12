## Reviewer: test quality (TEST)
## Scope checked
I reviewed the round 3 diff (56790b0..HEAD): `TaskRow.svelte`, `TaskRow.test.ts` and `fixtures.ts`. I read the design and spec AC map and `settled.md`, and checked the round 3 `checks.md`. I did not re-run the tests; I relied on `checks.md` (make test and make lint clean, 283 UI unit tests). I did not check the acceptance-test history for earlier rounds, since this range only touches the unit test and a fixtures comment.

## Findings
### TEST-1 [minor] Blank-title click on a collapsed row is not tested
- Where: `/Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.test.ts:166`
- Rule: test strength for the spec edge case "clicking the glyph while the row's title is being edited".
- Evidence: the new test covers only the expanded + editing + blank branch. It asserts `oncommit("  ", "none")` and that `onexpand` is not called, so it fails if the `blank` guard is removed. The collapsed + editing + blank branch goes through `end("notes")`, and no test covers it. Nothing at e2e level covers the blank case either. I did not confirm how the parent treats a blank title committed with `"notes"`. A test would confirm that no regression is possible there.
- Fix: optionally add a unit case with `glyphRow("Some notes", false, true)` and a blank input. It should assert `oncommit("  ", "notes")` and `onexpand` not called. This pins the existing behaviour.

## Learnings candidates
- none
