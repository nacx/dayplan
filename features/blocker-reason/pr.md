## Summary

A task could only be blocked by another task, so waiting on a person, a review or an outside event meant creating a placeholder task to link to. This adds **Blocked** as a status, and lets any status carry a short one-line note saying what it's blocked or waiting on ("Blocked · Legal sign-off", "Review · Ana's review"). It all lives in the existing status picker, with no new dialog.

**How:**
- Domain and core: a new `PhaseBlocked` and two task fields, `StatusNote` and `ReopenPhase` (migration 0006). Their lifetime lives in the pure transitions: an explicit status change clears the note, completing keeps it, and **reopening restores the status held before completion** (cascades included). This replaces "reopen goes to To do" for every status.
- API: `PHASE_BLOCKED`, `Task.status_note` and `Task.reopen_phase` (output only), an optional `note` on `SetPhase` (status and note change in one undo step), and a new `SetStatusNote` intent. The derived `blocked` now also counts the Blocked status. ADR 0025 records the rules and amends 0018, 0019 and 0022.
- UI: the Shift+S picker gets 7 statuses and a note line. Picking Blocked moves straight to the note, and Tab reaches the note for any status. The row shows the note inline after the tag, and the expanded row edits it in place.
- Extracted: one completion path (`Service.complete`) and the TS transition mirrors in `lib/phase.ts`, which the store's predictions and the subtask cascade now share.

Closes #28

## Review

1 review round; 9 findings raised, 0 fixed, 8 deferred, 1 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Architecture | Opus 5.5 | 1 | Layer rules, completion path, transition placement and ADRs across domain, core, store, adapter and UI | 0 / 1 / 0 |
| Consistency | Sonnet 5.5 | 1 | Duplication against harness helpers, TS mirrors and existing mappers | 0 / 1 / 0 |
| Practices | Opus 5.5 | 1 | Go/TS correctness of the transitions, note validation, picker keys and blur guards | 0 / 2 / 0 |
| Security | Opus 5.5 | 1 | Note input validation in both layers, SQL parameters, UI rendering sinks, stored phase range checks | 0 / 0 / 0 |
| Test | Sonnet 5.5 | 1 | AC coverage across acceptance, e2e and unit tests, test integrity and flakiness | 0 / 0 / 0 |
| Spec | Sonnet 5.5 | 1 | Every AC and edge case traced through the code, plus non-goals | 0 / 0 / 1 |
| API | Opus 5.5 | 1 | Proto additions, validation and presence, REST binding, docs; `buf lint`, `buf format` and `buf breaking` | 0 / 0 / 0 |
| UX | Sonnet 5.5 | 1 | Picker keys and focus, tag/note tooltips and descriptions, the expanded status line | 0 / 2 / 0 |
| UI | Sonnet 5.5 | 1 | Component reuse, design tokens and the popover and row patterns | 0 / 2 / 0 |

### Approver verdict: **DONE** (round 1, Opus 5.5)

> No reviewer raised a blocking or major finding. The minor findings are either real but cheap to defer, or contradicted by an approved design decision. All checks pass; the only red result is two known reorder-perf frame-budget flakes that pass when run alone.

<details><summary>Deferred items (8)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | `core.Planner` port doc comments still describe the old reopen/status rules | Comments only; the proto docs (the public contract) are correct |
| minor | Pasted U+2028/U+2029/U+0085/\v/\f in a note surfaces only as a server error | Rare; the prediction rolls back with a notice, nothing is corrupted |
| minor | Raw U+2028/U+2029 bytes in two test literals | Readability; tests are valid; switch to escapes when touched |
| minor | Phase short names duplicated across two acceptance packages | Move to the harness when a third package needs them |
| minor | Expanded status line draws the To do / In progress glyphs inline | Optional; could move into StatusGlyph |
| minor | Hard-coded px padding and radius in the new styles | Matches neighbouring popover and row literals |
| minor | Full note not reachable by keyboard focus on the tag | Follows the existing tag pattern; the expanded row shows it; worth a VoiceOver check |
| minor | Picker footer hints don't change while the note line has focus | Optional polish |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/note_test.go#L30) | Shift+S, 6, a note and Enter make the task Blocked with that note, and it survives a restart |
| [AC-2](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/e2e/blocker-reason.spec.ts#L340) | Picking Blocked and pressing Esc (or clicking outside) leaves it Blocked with no note |
| [AC-3](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/e2e/blocker-reason.spec.ts#L367) | Any other status applies and closes the picker at once |
| [AC-4](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/note_test.go#L66) | Tab in the picker edits the note of any status without changing it |
| [AC-5](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/e2e/blocker-reason.spec.ts#L480) | The expanded row edits the note in place: Enter or blur saves, Esc reverts |
| [AC-6](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/note_test.go#L100) | Saving an empty or whitespace-only note removes it |
| [AC-7](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/note_test.go#L144) | Over 200 characters or a line break is rejected; the note is stored trimmed |
| [AC-8](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/lifetime_test.go#L35) | Changing the status clears the note; one undo brings both back |
| [AC-9](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/lifetime_test.go#L88) | Completing keeps the note, and the done row shows it |
| [AC-10](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/lifetime_test.go#L113) | Reopening restores the status held before completion, with its note |
| [AC-11](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/lifetime_test.go#L183) | A task with no recorded earlier status reopens to To do, keeping any note |
| [AC-12](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/lifetime_test.go#L197) | An explicit status on a done task sets exactly that status and clears the note |
| [AC-13](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/lifetime_test.go#L228) | Subtasks reopened by their parent restore their own status and note |
| [AC-14](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/lifetime_test.go#L282) | From Blocked, Space/s go to In progress (note cleared) and x completes (note kept) |
| [AC-15](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/blocked_test.go#L30) | The API reports blocked for the Blocked status or an unfinished blocker task |
| [AC-16](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/e2e/blocker-reason.spec.ts#L121) | The picker lists 7 statuses with keys 1–7, and Blocked has its own glyph |
| [AC-17](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/e2e/blocker-reason.spec.ts#L591) | A truncated note is shown in full on hover and in the tag's accessible description |
| [AC-18](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/e2e/blocker-reason.spec.ts#L239) | A Blocked task can still be edited, moved, nested, linked and completed |
| [AC-19](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/e2e/blocker-reason.spec.ts#L443) | Week and month views set and edit the note; compact rows show it only when selected |
| [AC-20](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/undo_test.go#L26) | Every status or note change is one undo step, and redo reapplies it |
| [AC-21](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/undo_test.go#L110) | Other clients receive the note and the blocked state through the change stream |
| [AC-22](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/acceptance/blocker-reason/errors_test.go#L32) | Unknown tasks are NOT_FOUND; a bad phase, a too-long or omitted note are INVALID_ARGUMENT; same value is a no-op |
| [AC-23](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/e2e/blocker-reason.spec.ts#L664) | The `/` filter doesn't match the note |
| [AC-24](https://github.com/nacx/dayplan/blob/0adf7fbdc6205d0a08d41122931c17154dce5d14/test/e2e/blocker-reason.spec.ts#L296) | A change shows at once and rolls back with a notice when the server rejects it |

Reopening now restores the earlier status in every case, so three acceptance tests and two e2e specs from earlier features were updated to the new rule.

---
🤖 Generated with [Claude Code](https://claude.com/claude-code)
