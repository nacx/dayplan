## Summary

On the phone, a row showed that a task had notes, links, subtasks, a cadence or a reminder, but none of them could be opened or changed, a task couldn't be renamed, and subtasks could only be made by dragging. All of it needed the Mac. A tap on a row now opens the task's detail, a full page that edits everything the Mac does, so no task edit needs the Mac.

**How:**
- Core: a new latest-value view, `WatchTask`. It carries one task with its notes, its subtasks, the other end of each link (any day) and their series. A deleted task is reported in the stream (`deleted`) from the first message. Reminder presets (`domain.Presets`) and the notes checkbox toggle (`domain.ToggleTaskLine`) are Go rules behind the bridge, kept equal to the Mac's by shared fixtures. ADR 0045.
- Phone: `DetailModel` keeps a back stack of opened tasks (follow a link, Back) and reads every task from its own view, so a linked task on another day is fully editable. It sends through Today's one send path (`EditSink`). Pending edits now settle against each live view (the list and the detail).
- The page replaces the action sheet. It has the title edited in place, status and priority, notes rendered as Markdown (commonmark-java: tap to edit, autosave, checkboxes toggle, only http/https/mailto links open as browsable intents), subtasks (add, rename, check, drag to reorder, swipe), links with a search picker, the six repeat cadences, and reminder presets or a custom time (asking for notification permission once). Move to day… and Delete are at the end.
- Extracted for reuse: the sheet's controls (`TaskControls.kt`), row swipes (`Swipe.kt`) and the task intents (`Intents.kt`) shared by Today and the detail.

## Review

2 review rounds; 20 findings raised, 7 fixed, 13 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, correctness, tests) | Opus 5.5 | 1, 2 | every AC traced through the task view, the detail model and page, the notes renderer and the editors; the round-1 fixes and their tests | 6 / 10 / 0 |
| Security | Opus 5.5 | 1 | notes Markdown from synced peers, link opening, the new RPC's input, the new dependencies, logging | 1 / 0 / 0 |
| API | Opus 5.5 | 1 | `WatchTask` against the existing view streams: naming, validation, in-band deletion, bounds, buf lint/breaking | 0 / 1 / 0 |
| UX | Sonnet 5.5 | 1 | the page's flows and states: editors, picker, autosave feedback | 0 / 2 / 0 |

### Verdict: **DONE** (round 2, Opus 5.5)

> All seven round-1 fix items are resolved and verified against the code: snackbars dock on the open page (a real-touch test reaches Undo), renames carry their task's ID and are committed on leaving, the page is held across a stack change so following pushes and Back pops, the stream is collected only while visible, the prompt's outcome is logged and links open as browsable intents. No blocking or major issue remains.

<details><summary>Deferred items (13)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | A blank-reverted title leaves a stale typed entry a later leave can send | Needs a concurrent remote rename; one-line fix when the field is next touched |
| minor | The notes autosave also commits a half-typed title | A ≤ 300 ms window; split the flush when next touched |
| minor | No test for a subtask rename committed on leave; two unclear assertion messages | Behaviour verified by reading |
| minor | Two snackbars for ~300 ms while a page slides | Cosmetic |
| minor | The pure bridge calls (checkbox toggle, presets) run on the main thread | Small pure calls |
| minor | The link picker shows the previous search's results until the new answer | The core still refuses invalid links |
| minor | The disabled reminder Set gives TalkBack no reason | Polish |
| minor | A subtask completed in the detail hides at once (no 2 s grace) | Polish |
| minor | Two "deleted" notices when a parent is deleted under its subtask's detail | Polish |
| minor | ms → Timestamp conversion duplicated in `remind/` | The package rule forbids sharing it; extract to `core/` if it recurs |
| minor | Ambiguous doc comment on `WatchTaskResponse.subtasks` | Wording; fix at the next proto change |
| minor | The link picker has no empty-results line | Polish |
| minor | "Saved" blinks when notes editing starts | Polish |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/android/app/src/androidTest/java/dev/nacx/dayplan/today/DetailsTest.kt#L116) | a tap (or a long-press released) opens the detail; Back returns to the list at the same scroll |
| [AC-2](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/android/app/src/androidTest/java/dev/nacx/dayplan/today/DetailsTest.kt#L188) | status with note, priority, Move to day… and Delete (with Undo) work from the detail |
| [AC-3](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/view_test.go#L127) | a rename is saved and seen elsewhere; a blank title reverts |
| [AC-4](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/notes_test.go#L30) | notes reach the detail whole and render as Markdown |
| [AC-5](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/view_test.go#L167) | notes save as they're typed, without a save action |
| [AC-6](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/notes_test.go#L47) | a checkbox tap toggles its line; only web and mail links open |
| [AC-7](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/subtasks_test.go#L71) | subtasks are added in order and renamed |
| [AC-8](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/subtasks_test.go#L108) | subtasks complete, reorder within the parent, and delete with Undo |
| [AC-9](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/view_test.go#L213) | a subtask's detail has no Subtasks or Repeat |
| [AC-10](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/view_test.go#L231) | links show in their four groups with the other task's day |
| [AC-11](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/links_test.go#L31) | links are added from the picker and removed |
| [AC-12](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/links_test.go#L106) | a candidate that would close a loop (three tasks) is refused |
| [AC-13](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/android/app/src/androidTest/java/dev/nacx/dayplan/today/DetailsTest.kt#L641) | following links stacks details; Back unwinds them one by one |
| [AC-14](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/repeat_test.go#L53) | a cadence is set, changed and stopped; out-of-range values are refused |
| [AC-15](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/reminder_test.go#L57) | the reminder presets give the right instants (Later today only before 17:00) |
| [AC-16](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/reminder_test.go#L158) | a custom reminder is set, changed and removed; a past time is refused |
| [AC-17](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/android/app/src/androidTest/java/dev/nacx/dayplan/today/DetailsReminderTest.kt#L188) | setting a reminder asks for notifications once (no prompt when granted) |
| [AC-18](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/android/app/src/androidTest/java/dev/nacx/dayplan/today/DetailsReminderTest.kt#L208) | a reminder set in the detail notifies on the phone at its minute |
| [AC-19](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/sync_test.go#L89) | another client's changes show in the open detail |
| [AC-20](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/view_test.go#L341) | a task deleted elsewhere closes its detail; completed elsewhere it stays |
| [AC-21](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/sync_test.go#L106) | a refused edit leaves the core's state and a notice |
| [AC-22](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/android/app/src/androidTest/java/dev/nacx/dayplan/today/DetailsReminderTest.kt#L248) | a notification tap closes the detail and reveals its task |
| [AC-23](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/android/app/src/androidTest/java/dev/nacx/dayplan/today/DetailsA11yTest.kt#L82) | TalkBack: "Open details", headings, link and subtask actions, presets, disabled candidates |
| [AC-24](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/android/app/src/androidTest/java/dev/nacx/dayplan/today/DetailsA11yTest.kt#L214) | with animations off the detail opens and follows links at once |
| [AC-25](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/android/app/src/androidTest/java/dev/nacx/dayplan/today/DetailsPerfTest.kt#L136) | opening, edits and link search meet their budgets (timed in-app) |
| [AC-26](https://github.com/nacx/dayplan/blob/001886f5dcd9856931bec0f59cdea7c030c8afd5/test/acceptance/android-details/sync_test.go#L35) | every detail edit reaches the Mac through sync |

Each AC also has JVM tests of the detail model and device tests of the page; AC-25 runs on the benchmark build (the Nord 4 budget is a human check).

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
