# Round 1 verdict: FIX
Verdict FIX: three fix items. Two are blocking bugs in the week agenda and the month grid that break AC-10 and AC-17 on paths the tests don't exercise: deleting a task in another day's section does nothing, and a month-cell drop after paging can land on the wrong day. The third (major) is that Week rows lack Day's TalkBack move actions. A fourth major finding, the header briefly showing Day mode during each week step or Day→Week switch, is deferred to the ux reviewer as a judgement call. Both specialist reports contain only minor findings. Checks are green apart from the AC-24 drag-jank run on the AVD, which can't run there and fails the same way on origin/mobile.

## Fix brief

### FX-1 (from PRAC-1) Delete must work on every Week section, not only the shown day's
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/TodayViewModel.kt`, `delete()` (~651) and `received(w: WatchDaysResponse)` (~775).
- **Problem:** In Week, `lastView` holds only the shown day's section. `delete(id)` calls `locate(lastView…)` and returns silently for any task in another day's section. So a swipe left, the sheet's Delete or TalkBack's Delete on, say, Thursday's row (shown day Tuesday) sends nothing and shows no Undo. Separately, `Edit.Delete(day = <shown day>)` hides a carried task only in today's section; its copy under its own day stays until the core confirms.
- **Expected outcome:**
  - In Week, delete finds the task's own section, as `shownTask`/`viewWith` already do. The predicted delete removes every copy of the task in the week at once (e.g. a null day in Week). The Undo snapshot, index and day refer to that section.
  - Add a JVM test and a device test that swipe-delete a row in a non-shown day's section, then tap Undo, and see both take effect. Each test must fail without the fix.

### FX-2 (from PRAC-2) Month-cell drop targets must hold only the shown month's cells
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/MonthGrid.kt` (`MonthTargets.cells`, `dayAt`, `Cell`'s `onGloballyPositioned`); `TodayScreen.kt`, which clears the map only when the grid folds.
- **Problem:** `cells` is keyed by date and never pruned while the grid stays open. After paging, or reopening the grid on another month, the old month's dates keep rects that overlap the new cells exactly. `dayAt` returns the first match in ConcurrentHashMap order, so a row dropped on a cell can move to a date in the previous month. No cell highlights when that happens.
- **Expected outcome:**
  - `dayAt` only ever returns a day of the grid currently shown. Clear or replace the map on a month change, or filter the result against `ui.cells`.
  - Add a device or JVM test that pages the grid and then drops on a cell, and checks the task lands on that cell's date. The test must fail without the fix.

### FX-3 (from SPEC-1) Week rows get Day's TalkBack move actions, within their own day
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/WeekAgenda.kt` (the `TaskRow` call passes no `moves`/`titleOf`); `TodayScreen.kt` `moveActions` (calls `actions.drop`, which uses the shown day); `TodayViewModel.kt` `nest`/`unnest` (predict on the shown day; `unnest` reads `lastView` for its next row).
- **Problem:** The spec and design say Week rows are the same rows as Day's, with the same TalkBack support. In Week, TalkBack offers no Move up/down, Make subtask of or Move out of, so reordering and nesting in Week are impossible without drag.
- **Expected outcome:**
  - Each Week row offers the same move actions as on Day, computed over its own section (`rowMoves(sectionRows, id, s.day)`, titles from that section).
  - The moves drop in the row's own day (`dropIn(id, s.day, d)`), never the shown day. Nest and unnest predict on and read the row's section.
  - Extend the a11y test to a Week row on a day other than the shown one.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-3 (merged with UX-3) | major | Each week step and each Day→Week switch shows the Day-mode header for several frames | Not verified on a device; the ux reviewer should look at it next round. Reason: the views stream emits null → `Starting`, which renders `HeaderUi` with mode DAY and no list until the first WatchDays value (70–77 ms in the perf run). Stepping days already passed through `Starting` before this feature. UX-3's mechanism (`mode == WEEK` with `week == null`) doesn't occur: Ready in Week always has `week` set. |
| PRAC-4 | minor | The picker stays open when its sheet closes because the task left | Rare (needs a sync to delete or move the task mid-pick); a one-line fix, `pickerMonth(null)` on `gone` |
| PRAC-5 | minor | In Week, a move to a day outside the week isn't predicted | The local core answers in milliseconds; the spec's "leaves at once" names the shown day's list |
| CONS-1 | minor | `LocalDate.now()` and `Locale.getDefault()` in screen and VM code | Polish; consistency only |
| UX-1 (combined) | minor | Add-line adds in Week aren't announced; the picker's ring marks the shown day | Polish |
| UX-1 (ux) | minor | The "+" icon on the week add row isn't tappable | Polish; the label is a full-width 48 dp target |
| UX-2 | minor | Week labels are assembled in day–month order | The app is English-only; `dayDate` uses the same concatenation, so Day and Week agree |
| API-1 | minor | The `DropTaskRequest.task_id` doc still says "shown in the view of day" | A doc fix; worth folding in with `make gen` if FX work touches the proto, otherwise next pass |
| AC-24 drag jank (checks) | minor | The AVD drag-jank run couldn't run | UiAutomation can't lift a row on this AVD, and baseline `GesturesPerfTest.ac30` fails identically; the compose-input drag tests pass; the Nord 4 human check remains |

## Rejected
| ID | Reason |
|---|---|
| UX-3 (as stated) | `TodayViewModel` builds Week's Ready with `mode = WEEK` and `week = sections` in the same emission, so the Day list never shows under the Week tab. The real window is the `Starting` frames already deferred as PRAC-3. |

## Learnings candidates
- When a screen shows several days at once, every VM action that read a single "last view" must find the view of the task's own day. List each action that touches it, port each one, and test each on a day other than the shown one (from PRAC-1 and FX-3).
- A position registry keyed by content (cell → bounds) is rebuilt when the content changes (paging), not only when its container goes away. Stale keys with overlapping bounds silently pick the wrong target (PRAC-2).
- A view switch that reopens a stream doesn't pass through a loading state rendered with the other mode's chrome. Keep the last state, or carry the mode into the loading state (PRAC-3).
