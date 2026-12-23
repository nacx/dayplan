## Reviewer: combined
## Scope checked
Full feature range c163f38..9584705 (round 1). I read context.md, spec.md (the AC table was written before design.md), settled.md, implementation-notes.md, ADR 0045, conventions.md and architecture.md. I read the Go side in full (taskview.go, convert.go, server.go, notes.go, reminder.go Presets, bridge/presets.go, the proto). I read the Kotlin side in full: DetailModel, Pending, Predict, EditSink, TaskDetail/DetailOverlay, Notes, ReminderCard, LinksCard, the SubtasksCard rename/add lines, the TodayScreen and TodayViewModel diffs, MainActivity (ReminderAccess) and GoCore. I checked the acceptance tests for weakening (`git diff` from each test-writer commit to HEAD); every change is setup-only or settled. I checked Compose 1.13.1 sources for FocusTargetNode.onDetach and the NodeChain detach order. checks.md was read, not re-run.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | TodayScreen.kt:1028 row click → `openDetail`; :900 long-press without moving; DetailOverlay BackHandler (TaskDetail.kt:356); list hoisted under the overlay |
| AC-2 | met | DetailModel.setStatus/setPriority/moveToDay/delete through Intents.kt + EditSink; delete() `clear()` then `sink.delete` (DetailModel.kt:276-286) |
| AC-3 | met (see PRAC-2) | TitleField (TaskDetail.kt:236-266), `titleInput` caps code points and removes newlines; blank reverts |
| AC-4 | met | Notes.kt noteBlocks (commonmark + task list + autolink); "Add notes" placeholder TaskDetail.kt:405 |
| AC-5 | met | DetailModel.notes → pending.add then 300 ms flush (DetailModel.kt:216-236); Predict sets has_notes |
| AC-6 | met | `allowedLink` http/https/mailto only (Notes.kt); toggle via bridge ToggleTaskLine (DetailModel.kt:248) |
| AC-7 | met | addSubtask (DetailModel.kt:289), AddSubtaskLine keeps the line open; hidden when the parent is done |
| AC-8 | **partially met** | complete/reorder met. The swipe-left delete's Undo snackbar is drawn under the opaque detail page (SPEC-1) |
| AC-9 | met | `isSubtask` hides Subtasks/Repeat (TaskDetail.kt:173-179) |
| AC-10 | met | detailUi groups (DetailModel.kt:440-447), `blocking` emphasis, day only when it differs |
| AC-11 | met | LinkPicker pick → link/unlink + re-search (LinksCard.kt) |
| AC-12 | met | `disabled = BLOCKED_BY && createsCycle && k != BLOCKED_BY` (DetailModel.kt:386); LinksCard.kt:281 `enabled = !disabled` |
| AC-13 | met functionally (see PRAC-1) | follow/back stack (DetailModel.kt:166-178) |
| AC-14 | met | RepeatCard ranges and Set enabling; Go TestAC14_* |
| AC-15 | met | domain.Presets behind the bridge; ReminderEditor recomputes presets when it opens |
| AC-16 | met | ReminderEditor custom day/time, `future` check every second, Remove |
| AC-17 | met (Observability line missing, SPEC-2) | ReminderAccess prompts when `next` changes (MainActivity.kt:337-351) |
| AC-18 | met | the re-arm path is unchanged (android-alarms); device test ac18 |
| AC-19 | met | TitleField/NotesField keep their own text while focused; live view via WatchTask |
| AC-20 | met | `received()` pops + `Notice.TaskDeleted` (DetailModel.kt:150-157). At depth > 0 the notice is hidden (SPEC-1) |
| AC-21 | **partially met** | the state reverts (pending.drop), but "Couldn't save: <reason>" is hidden under the page while the detail is open (SPEC-1) |
| AC-22 | met | `revealOnToday` → `detail.clear()` (TodayViewModel.kt:555); the stack lives in the VM |
| AC-23 | met | "Open details" click label; ControlSection headings; link/subtask/preset/candidate semantics |
| AC-24 | met | DetailOverlay `!motion` → no transitions (TaskDetail.kt:364) |
| AC-25 | met as settled | in-app EditTiming budgets; loose e2e guards. 600 ms for the 100k open is acceptable: in-app 43 ms ≪ 300 ms, and the e2e wait includes the progressive tail |
| AC-26 | met | Go TestAC26 + DetailsSyncTest |

### SPEC-1 [blocking] Every snackbar is hidden behind the detail page while it is open (subtask Undo, "Couldn't save", "This task was deleted")
- Where: android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt:420 (`NoticeBar` inside the list's Surface) and :442 (`DetailOverlay` drawn last in the same Box); TaskDetail.kt:153-156 (the page is `fillMaxSize().background(colorScheme.background)`, which is opaque).
- Rule: spec "Deleting a subtask is a swipe left on it, with the existing 8 s Undo snackbar"; AC-8 "Undo restores it in place"; AC-21 "the detail shows … the existing 'Couldn't save: <reason>' notice"; AC-20 notice.
- Evidence: the overlay is composed after, and therefore drawn over, the Surface that hosts the snackbar. While any detail is open, a sighted user never sees the Undo for a subtask they just swiped away, never sees a refusal notice, and never sees "This task was deleted" when a followed task is deleted (the previous detail stays on top). The device tests pass only because `tapUndo()`/`snackbarText()` work on the semantics tree (EditingSupport.kt:184-199), which ignores occlusion.
- Fix: draw the notice above the detail. Hoist NoticeBar out of the list Surface so it is composed after DetailOverlay, or let the overlay host it. Keep the snackbar's placement above the entry bar or the page bottom.

### SPEC-2 [major] The permission prompt's outcome is never logged
- Where: shell/MainActivity.kt:342 (`RequestPermission()` callback `{ accessChanged() }` drops the result).
- Rule: spec Observability: "The permission prompt's outcome from the Reminder section logs once at info level (granted or denied)". Learning "Observability lines are traced like ACs".
- Evidence: no `Log.i` in the app names a notification-permission outcome (grep of `Log.` across android/app/src/main).
- Fix: log `granted`/`denied` once at info in the launcher callback (no task data).

### ARCH-1 [major] The detail's task stream runs in the background (Eagerly), against the "collect only while visible" convention
- Where: today/DetailModel.kt:127 (`stateIn(scope, SharingStarted.Eagerly, null)`).
- Rule: conventions.md:47 "UI state from streams is collected only while visible (`WhileSubscribed`, `collectAsStateWithLifecycle`)"; architecture.md (Today `WhileSubscribed(5_000)` so the streams and the core's day watcher stop in the background).
- Evidence: open a detail and press Home. The WatchTask stream (and through `watchView`, the core's day watcher, watch.go:53-54) stays open for as long as the process lives. Every background sync commit rebuilds and delivers a view to Kotlin. The stated reason (implementation notes, slice 4: deletion must be handled while not collected) doesn't need Eagerly. The stream sends `deleted` in-band from its first message, so a resubscription on return pops the page and shows the notice.
- Fix: `WhileSubscribed(5_000)` (or equivalent), so the deleted-on-return path runs when the overlay collects again; keep AC-20/AC-22 green.

### PRAC-1 [major] Following a link or going Back passes through "no detail" for one or more frames: the list flashes, the slide plays in the wrong direction, and Back is briefly unhandled
- Where: today/DetailModel.kt:98-127.
- Evidence: `detail = combine(views, ids, …)` sees the new `ids` at once, while `views` (flatMapLatest on `calls`) still holds the old task's view. The check `v.task.id != id` yields `null`. Then the new inner flow emits `null`, and only after the WatchTask round trip (19–26 ms in-app, 43 ms at 100k notes, per checks.md) does the new page arrive. In DetailOverlay (TaskDetail.kt:358-368) the sequence is page → null → page:
  - **Follow T→U:** T plays the *pop* exit (slides out right) while U enters from the right.
  - **Back U→T:** U slides out right and T then enters as a *push* from the right, not from the left.
  - **With "Remove animations":** the list behind shows for those frames.
  - **During the gap:** `BackHandler(enabled = detail != null)` is off, so a quick second Back falls through to the activity.

  This hits AC-13's primary flow on every follow/back.
- Fix: while the stack is non-empty, keep showing the last DetailUi until the new top's view arrives. For example, don't map a stack/view mismatch to null; hold the previous value, or cache the views of stacked IDs. Keep the BackHandler enabled whenever the stack is non-empty.

### PRAC-2 [major] A title typed without Done is never saved to its task when the page is left (Back control, system Back, link or subtask open)
- Where: TaskDetail.kt:242-262 (commit only on Done or `onFocusChanged`); DetailModel.kt:194-197 (`rename(title)` has no task id and renames `shown()`, the stack top at call time). The same applies to `RenameField` in SubtasksCard.kt:276-298 → `renameSubtask` looked up in `shown()`.
- Rule: spec Rename "The edit is saved when the field loses focus or Enter (IME Done) is pressed"; scenario "They fix a typo in a title".
- Evidence: a typical flow is: type in the title, press system Back (it closes the IME, but focus stays on the field), press Back again → `DetailModel.back()` flushes notes only (DetailModel.kt:173-178), and the page is removed. There are two possibilities:
  - If no focus event reaches the field's `onFocusChanged` on removal (Compose 1.13 marks every node of the chain detached before FocusTargetNode.onDetach clears focus, NodeChain.kt:375-381), the typed title is lost.
  - If one does arrive, it arrives after `ids` changed, so `rename` targets the new top (another task) or nothing.

  Either way the edit never reaches its own task. Notes don't have this problem because DetailModel tracks `typed` and flushes it on back/follow/clear.
- Fix: make rename carry its task id (`rename(id, title)`, like `renameSubtask`). Commit a pending title/subtask rename when the page leaves, e.g. hold it in DetailModel like `typed` and flush it in `back/follow/clear`. Add a device test: type a title, leave by Back without Done, and assert the stored title.

### TEST-1 [major] The tests can't catch the two defects above
- Where: DetailsTest ac8/ac20/ac21 use `snackbarShown()`/`tapUndo()` (semantics-only, EditingSupport.kt:184-199). No test leaves the page with an uncommitted title.
- Rule: checklist §3 (strength: would the test fail if the behaviour broke?).
- Evidence: SPEC-1 and PRAC-2 pass the current suite.
- Fix: one test asserts the snackbar is visible over an open detail (e.g. the snackbar node's bounds aren't covered by the page: check that it is hosted above the overlay, or use a screenshot/`captureToImage` pixel check of the snackbar region). One test covers PRAC-2's leave-without-Done path.

### PRAC-3 [minor] The bridge is called on the main thread
- Where: DetailModel.kt:252 (`handle.toggleTaskLine` on up to 100k characters) and :414 (`reminderPresets`, Go `LoadLocation`).
- Evidence: conventions.md:47 says never call the core on the main thread. These are pure bridge functions, so the risk is small, but the toggle copies the notes across JNI twice on the UI thread.
- Fix: run them on `calls`, or note the exception in conventions.

### PRAC-4 [minor] The link picker opens with the previous search's candidates
- Where: DetailModel.kt:129-132 `found` is shared and never cleared on open/follow.
- Evidence: the candidates from an earlier picker (another task, whose `linked`/`disabled` were computed against that task) show until the new search answers. The core still refuses invalid links.
- Fix: clear `found` when the picker opens or the top changes.

### UX-ish [minor] Small accessibility and behaviour gaps (for the UX specialist)
- The disabled reminder Set has no TalkBack reason (spec TalkBack: "The disabled Set states why"); ReminderCard.kt Set node.
- A subtask completed in the detail disappears at once when completed tasks are hidden, with no 2 s grace as on the list's check.
- Deleting a parent elsewhere while its subtask's detail is open pops twice with two "This task was deleted" notices.

### CONS-1 [minor] Duplicate ms→Timestamp conversion
- Where: Predict.kt:525 `timestampOf` and remind/SnoozeReceiver.kt:73 compute the same conversion. `remind/` can't import `today/`.
- Fix: if it recurs, move it to `core/`.

## Learnings candidates
- A full-page overlay over a screen that hosts app-wide notices must host or out-layer those notices. Compose semantics-based test actions (`performSemanticsAction`, `hasTag`) ignore occlusion, so visibility needs a layering or pixel assertion.
- Edits committed "on focus loss" in Compose must not rely on `onFocusChanged` when the field's page is removed. Intents carry their target id, and the model flushes uncommitted field edits on navigation (as `typed` notes do).
- A model whose UI state is keyed by a stack of IDs must not map "stack changed, view not yet arrived" to the closed state: hold the last value until the new view arrives, or AnimatedContent and BackHandler see a close/open pair.

Report ends here without a verdict (specialists this round: security, api, ux). Checks-gate note for the verdict: `make android-test-device` exited 2. The failures are documented as outside this feature (CalendarViewsTest.ac9 fixed in #84, the ReminderSyncTest flake, CalendarA11yTest passing alone). The verdict should ask for a baseline confirmation on origin/mobile for the ReminderSyncTest/CalendarA11yTest failures rather than treating them as fixed here.
