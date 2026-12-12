## Summary

Tasks couldn't repeat, so routines had to be typed again every time, and the API still carried an unused day-level `snoozed_until` field. This adds repeating tasks: a top-level task can repeat daily, on weekdays, weekly on chosen days, every N days or weeks, or monthly. Each occurrence is its own task. The day-level snooze leftovers are removed.

**How:**
- New `series` entity in the core and store (rule, anchor, open occurrence; migration 0005). Completing or deleting the open occurrence, or setting it to Done from the status picker, creates the next one in the same undo step. It copies title, notes, priority, subtasks (reopened) and outgoing links, on the first cadence day after both today and the occurrence's day.
- API: `SetRecurrence` / `StopRecurrence` intent RPCs. `Task` carries only `series_id`, and `Series` rows travel beside tasks (`series[]`, `removed_series_ids[]`), so changing or stopping a rule sends one row, whatever the series' age. `snoozed_until` (field 9) is removed and reserved by number and name; `buf.yaml` now allows deleting a field only when it is reserved. ADR 0022.
- UI: Shift+R, or the row's ↻ button, opens a small repeat popover (keys 1–6, `s` to stop). Rows show `↻ daily`, `↻ Mon Thu` and so on; compact week and month rows show only ↻. Optimistic, with the generated occurrence adopted into the undo step.
- Extracted `Day.DaysUntil`, and moved shared acceptance helpers into the harness.

Closes #9

## Review

4 review rounds; 38 findings raised, 22 fixed, 10 deferred, 6 rejected. Round 4 reviewed the rebase onto main with reminders and task statuses. The later rebase onto the link-glyph change only touched UI conflicts and was verified by the full test suite and e2e.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Architecture | opus 5.5 | 1–4 | Layering, single write path, series entity placement, undo/redo invariants, ADR consistency | 5 / 1 / 0 |
| Consistency | sonnet 5.5 | 1–3 | Duplicated helpers and rules across views and acceptance packages | 4 / 0 / 0 |
| Practices | opus 5.5 | 1–4 | Go/TS correctness: nesting guard, series integrity, input handling, comment width | 6 / 2 / 1 |
| Security | opus 5.5 | 1–2 | Trust boundary, input validation, computed dates staying within the API's range | 1 / 0 / 0 |
| Test | sonnet 5.5 | 1, 4 | AC coverage, test strength, no weakened acceptance tests | 0 / 2 / 0 |
| Spec | sonnet 5.5 | 1–4 | Every AC traced through the code, non-goals, scope creep | 3 / 2 / 4 |
| API | opus 5.5 | 1, 4 | Proto design, field numbering, validation, errors, buf lint/breaking | 2 / 0 / 0 |
| UX | sonnet 5.5 | 1 | Popover keyboard flow, focus, ARIA, validation feedback | 0 / 2 / 0 |
| UI | sonnet 5.5 | 1, 2, 4 | Component reuse, tokens, list/grid consistency | 1 / 1 / 1 |

### Approver verdict: **DONE** (round 4, opus 5.5)

> The integration with main holds up. API and UI found nothing; the other reviewers raised only minor findings, all verified, none blocking or major. Checks are green apart from a known load-sensitive perf spec that fails on main the same way.

<details><summary>Deferred items (7 distinct)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | Stale "schedule / postpone" line in docs/architecture.md | Predates this change; docs follow-up |
| minor | Repeat glyph SVG duplicated in the popover and the row | Low drift risk; extract a shared glyph later |
| minor | Out-of-range number disables Set with no inline hint | Polish; the steppers already clamp |
| minor | Stepper and number-field ARIA labels are vague | Polish, together with the hint |
| minor | The member check also scans on every first SetRecurrence, and its comment says otherwise | Correct and costs microseconds; skip never-used ids later |
| minor | No UI test that Done from the status picker adopts the generated occurrence | Works through the same generic path as complete |
| minor | No core/acceptance undo/redo test for Done from the status picker | Same step machinery as the tested complete path |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/series_test.go#L27) | Setting a cadence links the task to a series without moving its day |
| [AC-2](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/generate_test.go#L31) | Completing the open occurrence creates the next one, returned with its series |
| [AC-3](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/generate_test.go#L104) | A carried-over occurrence's next one lands after today, with no backlog |
| [AC-4](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/generate_test.go#L128) | Completing early skips past the occurrence's own day |
| [AC-5](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/generate_test.go#L138) | Every cadence lands on the right day, including monthly 31 in short months |
| [AC-6](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/generate_test.go#L183) | The next occurrence copies title, notes, priority and subtasks (reopened) |
| [AC-7](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/generate_test.go#L242) | The next occurrence copies outgoing links; incoming links stay |
| [AC-8](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/generate_test.go#L280) | Deleting the open occurrence skips to the next one |
| [AC-9](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/generate_test.go#L302) | Occurrences are independent; a moved one generates from its new day |
| [AC-10](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/generate_test.go#L343) | Only the open occurrence generates |
| [AC-11](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/series_test.go#L75) | Changing the cadence applies from the open occurrence's day |
| [AC-12](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/series_test.go#L114) | Stopping reports the series removed without re-sending its tasks |
| [AC-13](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/errors_test.go#L34) | Invalid rules, subtasks, done tasks and nesting a series task are rejected |
| [AC-14](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/undo_test.go#L26) | Undo/redo of every recurrence action, generated ids kept |
| [AC-15](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/restart_test.go#L23) | Generation still works after a restart |
| [AC-16](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/acceptance/recurring-tasks/snooze_test.go#L23) | `snoozed_until` is gone; number 9 and the name are reserved |
| [AC-17](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/internal/store/sqlite/store_test.go#L458) | The migration keeps existing data and drops the snooze column |
| [AC-18](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/e2e/recurring-tasks.spec.ts#L122) | Shift+R then 1 shows ↻ daily on the row |
| [AC-19](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/e2e/recurring-tasks.spec.ts#L145) | The inline editor sets "every 3 days" |
| [AC-20](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/e2e/recurring-tasks.spec.ts#L166) | The ↻ label and repeat button open the popover; Esc closes it |
| [AC-21](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/e2e/recurring-tasks.spec.ts#L223) | Completing shows tomorrow's occurrence; Cmd+Z removes it |
| [AC-22](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/e2e/recurring-tasks.spec.ts#L258) | `s` stops repeating at once |
| [AC-23](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/e2e/recurring-tasks.spec.ts#L284) | Subtasks can't repeat and show no repeat button |
| [AC-24](https://github.com/nacx/dayplan/blob/e9b4f46b3cc28f592ee7c82fd2c34aaa39484a32/test/e2e/recurring-tasks.spec.ts#L339) | Compact week rows show only ↻; the selected row shows the label |

Clicking the ↻ label and the hover repeat button was checked in e2e; in the real app it is left to a manual check.

---
🤖 Generated with [Claude Code](https://claude.com/claude-code)
