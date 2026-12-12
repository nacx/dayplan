## Reviewer: test quality (TEST)
## Scope checked
I mapped AC-1..AC-28 to tests (grep of `AC-n` markers, the acceptance README, and the e2e, unit and Go test files). I diffed the acceptance tests from bee1e4a to HEAD for weakening, checked for flakiness patterns (sleeps, `waitForTimeout`, unseeded random, remaining `fixme`/`skip`), and read windowfit.test.ts and the AC-6 perf test. I ran `go test -race ./internal/core/... ./test/acceptance/calendar-views/...`, which passed. I did not re-run the UI unit tests or e2e; checks.md reports 116/116 e2e and `make test` at exit 0.

AC coverage: AC-1..AC-27 each have a test at the level the design chose. AC-24 is covered by the core unit tests `TestMoveTaskCarriesSubtasks` and `TestUndoMoveSessionCascadeMerge`, plus the store prediction tests. The acceptance README names that test, as the design requires.

Acceptance-test integrity: I found no unjustified weakening. After bee1e4a, the e2e and Go acceptance diffs only un-skip tests (`test.fixme` becomes `test`, `skip(t)` removed) or add tests. The AC-8, AC-14 and AC-15 wording changes are recorded in settled.md as a user choice. The AC-8 test body only changed indentation.

## Findings
### TEST-1 [major] AC-28 (window fits the view) has no AC-labelled test and no wiring test
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/windowfit.test.ts; /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/App.svelte:70
- Rule: spec AC-28, plus the AC to test mapping in design.md, "Window fit".
- Evidence: windowfit.test.ts has good tests of `fittedSize`, `placed` and `WindowFit`: centre kept, clamping, no refit on the same view, no runtime. None of them cites AC-28. The only test labelled `// AC-28` is the scroll-reset e2e at calendar-views.spec.ts:128, which does not test resizing. No test shows that `App` calls the fitter on a mode change, on the month's 5-versus-6 week count, or on launch before `Window.Show()`. The six-week height growth is tested only at the pure `fittedSize` level. The acceptance README stops at AC-27 and has no AC-28 row.
- Fix: Add the AC-28 row to test/acceptance/calendar-views/README.md, pointing at windowfit.test.ts (pure sizing and placement) and the scroll e2e. Add an `// AC-28:` comment to the windowfit tests. If feasible, add one component-level or e2e test that stubs the Wails `Window`, switches view, and asserts one fit call per distinct mode or week count, with none for a repeat of the current view. If that is not feasible, record in the README that the wiring is verified by hand in the real app.

### TEST-2 [minor] Stale fixme wording left in spec headers
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/test/e2e/calendar-views.spec.ts:20-21; /Users/nacx/src/git-worktrees/dayplan-calendar-views/test/e2e/calendar.ts:153
- Rule: conventions hygiene.
- Evidence: The header says "Tests are `test.fixme` until the slice named in their annotation builds them". No fixme remains. The `slice(n)` annotations and the comment in calendar.ts are leftover scaffolding.
- Fix: Drop the sentence. Optionally remove the `slice()` helper and its uses.

### TEST-3 [minor] Real timers in two store tests
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/stores/tasks.test.ts:198, 1198; ui/src/lib/actions.test.ts:70
- Rule: flakiness checklist.
- Evidence: `await new Promise((r) => setTimeout(r, 10))` is a real-time wait. The 0 ms waits in actions.test.ts:70 and tasks.test.ts:1198 are only microtask flushes. Whether line 198 predates this feature was not checked.
- Fix: If line 198 is new, replace it with a deterministic flush (`await Promise.resolve()` or fake timers), as the other tests in the file do.

## Learnings candidates
- A feature that adds an AC mid-build (here AC-28) needs the acceptance README row and the test comments added at the same time. Otherwise the AC to test map goes stale.
