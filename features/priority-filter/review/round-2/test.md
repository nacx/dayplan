## Reviewer: test quality
## Scope checked
I read the round-2 diff (a82f709..HEAD), which touches `test/e2e/priority-filter.spec.ts`, `CommandBar`, `TaskList`, `CalendarGrid` and `docs/design.md`. I compared it against the AC map in `design.md` and the round-2 `checks.md`. I did not re-run any tests, because `checks.md` shows `make test`, `make lint` and `make check` clean (conductor run) and the one e2e perf failure passed on rerun. I checked acceptance-test integrity with `git diff` on the e2e file only. I did not run `git log` on the files.
## Findings
### TEST-1 [major] The new bar-side Esc has no unit test, and the week and month wiring has no e2e
- Where: `ui/src/lib/components/CommandBar.svelte:104-108`; `ui/src/lib/components/CalendarGrid.svelte:638`; `test/e2e/priority-filter.spec.ts:712-740`
- Rule: design.md AC → test map (AC-13 at e2e level). settled.md line 28 records this behaviour as a user decision in round 1.
- Evidence:
  - `CommandBar` gains `onclear` and a branch (`typing` vs filtering/empty). There is no `CommandBar.test.ts`.
  - The only coverage is the new list-view e2e "AC-13: Esc in the bar clears both filters". It checks the list only: the high filter with `/deploy`, then a new task's text.
  - `CalendarGrid.svelte` passes `onclear={() => prio.clear()}`, but no test presses Esc in the bar in the week or month view.
  - If that prop were dropped from the grid, every test would still pass.
- Fix: add a short week-view e2e. Use the same flow as the list test with the level active and an empty bar: Esc should clear the level. Optionally add a `CommandBar` component test that covers three cases:
  - `onclear` fires on Esc with a filter active.
  - `onclear` fires on Esc with an empty bar.
  - `onclear` does not fire on Esc with new-task text.
### TEST-2 [minor] Edited existing e2e tests changed their flow, and the coverage they lost is not replaced
- Where: `test/e2e/priority-filter.spec.ts:567-572` (AC-7); `test/e2e/priority-filter.spec.ts:325-327` (AC-12)
- Rule: acceptance-test integrity, check 3.
- Evidence:
  - The tests were reworked to avoid the new Esc semantics, and no assertion was dropped.
  - The AC-7 test replaced "Esc keeps the level" with Meta+a and two Backspaces. This still proves the `/` text is cleared with the level kept.
  - The AC-14 test now also asserts the level is cleared and re-presses `3`. That strengthens it.
  - This is justified by the round-1 user decision, so it is not blocking.
  - `Meta+a` is macOS-only, which matches the project's macOS-only stance.
- Fix: none required.
## Learnings candidates
- none
