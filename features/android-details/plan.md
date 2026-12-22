# Plan: Android task detail (rename, notes, subtasks, links, repeat, reminders)
Branch: android-details · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-android-details

**Green** means all of these pass:
- `make lint`, `make test` and `make check` (clean tree).
- `make breaking BREAKING_BASE=origin/mobile`, from slice 0 on.
- `make android-test`: the bridge's Go tests, the JVM unit tests and the APK checks (CI's `android` job).

Other commands:
- Device slices also run their new instrumented tests on the AVD with `make android-test-device`. Run a single
  class with `-Pandroid.testInstrumentationRunnerArguments.class=…`. Before a device slice is done, run every
  test the test writer added for its ACs.
- `@Perf` tests run with `make android-perf` (slice 10).
- A fresh worktree needs `make ui-build` once.
- Go acceptance tests live in `test/acceptance/android-details/`, with one README row per AC and an
  `// AC-n:` comment on each test. Reuse the harness helpers (`harness.NewClient`, `WatchDay`, the
  `untilX` waiters), and promote any generic helper rather than copying it.
- The test writer and the lean implementer share the worktree. Commit by explicit pathspec only, and run
  `make license`/`format` only after checking `git status`.

Visual reference: option B in `design-options.html` (https://claude.ai/artifact/X4ux4Eyd2h4P9rEvqzfEyx). Where
the two differ, design.md → "Visual design" wins.

## Slice 0 — Contracts
- ACs: none (contracts for all)
- Goal: every type, RPC and signature that the acceptance tests and later slices compile against, with no
  behaviour.
- Files:
  - `api/dayplan/v1/planner.proto`:
    - add `WatchTask`, `WatchTaskRequest` and `WatchTaskResponse` exactly as in design.md → API design;
    - repoint the stale "GetTask reads it" comments (`DayTask`, `LinkCandidate`) to `WatchTask`;
    - run `make gen` (regenerates `api/gen`, `ui/src/gen` and `android/app/gen`).
  - `internal/core/core.go`: `TaskView`, plus `WatchTask` on `Planner` with its doc.
  - `internal/core/taskview.go`: `WatchTask` stub returning a plain "not implemented" error. Unused
    parameters are named `_`.
  - `internal/adapter/connectapi/server.go`: a `WatchTask` handler returning `CodeUnimplemented`.
  - Every other `core.Planner` implementation and fake gets the method (grep `WatchDays(`).
  - `internal/domain/reminder.go`: `PresetKind`, `ReminderPreset` and a `Presets` stub.
  - `internal/domain/notes.go`: a `ToggleTaskLine` stub.
  - `mobile/bridge/presets.go` and `notes.go`: `Presets`, `ReminderPresets` and `ToggleTaskLine` stubs.
  - `test/acceptance/harness/helpers.go`: `WatchTask` → `TaskWatcher{Next, Err}`, next to `WatchDays`.
  - `test/fixtures/reminder-presets.json` and `test/fixtures/notes.json`: their schema and a first case each.
  - Android:
    - `core/CoreHandle.kt`: `reminderPresets`, `toggleTaskLine` and the `ReminderPresets` data class, with
      `GoCore` and the fakes `TODO()`.
    - `today/Pending.kt`: the new `Edit` kinds and the `ViewKey`, `pendingFor`, `received(view, rev)` and
      `live` signatures, keeping the existing behaviour behind them.
    - `today/DetailUi.kt`: the types.
    - `today/DetailModel.kt`: the intents as `TODO()`.
    - `EditSink` (in `today/`).
    - `Notes.kt`: signatures.
    - the commonmark-java dependencies in `libs.versions.toml` and `app/build.gradle.kts`, pinned;
    - the new `strings.xml` entries;
    - `TodayTags`: the detail tags.
- Done when: green, and `./gradlew compileDebugAndroidTestKotlin` passes. Generated code is committed.
- Depends on: —

## Slice E1 — Extract TaskControls and Swipe
- ACs: none (refactor)
- Goal: move what the detail will reuse out of `TaskSheet.kt` and `TodayScreen.kt`, with no behaviour
  change.
  - `today/TaskControls.kt`: `StatusOption`, `NoteField`, `PriorityChoice`, the Move-to-day row and the
    Delete row, as `internal`. `TaskSheet` now uses them.
  - `today/Swipe.kt`: `SwipeState`, `SwipeBackground` and the commit logic. `TaskRow` now uses them.
- Existing call sites migrated: `TaskSheet`, and `TodayScreen`'s `TaskRow`.
- Done when: green, and the existing editing, gestures and calendar device classes pass unchanged.
- Depends on: 0

## Slice 1 — Task view in the core
- ACs: AC-10 (core), AC-19 and AC-20 (core liveness and `deleted`)
- Files:
  - `internal/core/taskview.go`: `taskView(id)` is built under `mu` from the graph:
    - the task with its notes;
    - `Relations`, `BlockedByPrereq`;
    - `Subtasks` as `DayTask`, via the day view's helper;
    - `Related`: one per distinct task, in links order;
    - `Series` of the task and related tasks, each once, via Snapshot's helper.

    A missing or deleted id gives `Deleted` with the revision. Then `sameTaskView`, and
    `WatchTask = validate + watchView`.
  - The adapter's `WatchTask` and `taskViewToProto`, keeping the notes.
  - The validation test (uuid).
  - Go unit tests (table-driven):
    - the shape (roles, related on other days, series side records, subtasks order with completed ones);
    - liveness on rename, link and reminder changes;
    - deleted, then revived by undo;
    - never-existed gives `deleted` on the first message;
    - an unchanged commit sends nothing.
  - A bench, `BenchmarkTaskView` (a task with 20 subtasks and 20 links among 10k tasks).
- Acceptance tests to turn green: `test/acceptance/android-details` WatchTask cases: AC-10 groups, AC-19
  (another client renames, adds a subtask, sets a reminder), and AC-20 (deleted, then revived).
- Done when: green, and `make bench` shows the build cost for the task view.
- Depends on: 0

## Slice 2 — Presets and checklist toggle in the domain
- ACs: AC-15 (core), AC-6 (toggle rule)
- Files:
  - `domain.Presets`: In 1 hour via `SnoozeAt(SnoozeOneHour)`; Later today 18:00 before 17:00; Tomorrow via
    `TomorrowMorning`; next Monday 09:00, or +7 days on a Monday.
  - `domain.ToggleTaskLine`: a literal port of `markdown.ts` `toggleTask`/`TASK_LINE`.
  - The bridge functions, with the unknown zone falling back to `time.Local`.
  - Fill both fixtures:
    - presets: around 17:00, Monday, Sunday, the year end and the DST days in Europe/Madrid;
    - toggle: markers `-*+` and `1.`, indentation, already checked, a non-task line, CRLF, the last line
      without a newline.
  - Go tests read the fixtures. `ui/src/lib/time.test.ts` and `markdown.test.ts` read the same fixtures
    (the TS code is unchanged).
  - `GoCore` maps the bridge. The JVM fake reads the fixtures.
- Acceptance tests to turn green: the Go and vitest fixture tests.
- Done when: green.
- Depends on: 0

## Slice 3 — Pending: new edit kinds, per-view settling, predictDetail
- ACs: AC-3, AC-5, AC-7, AC-8, AC-11, AC-14, AC-15 (prediction parts, JVM)
- Files:
  - `today/Pending.kt`:
    - entries keep their answer revision;
    - `pendingFor(view, rev)`;
    - `received(view, rev)` drops an entry only once every live view has reached it;
    - `live(views)`;
    - a `Notes` edit replaces the same id+session's earlier one.

    `TodayViewModel` reports DAY/WEEK as live, and its existing paths switch to the per-view calls.
  - `today/Predict.kt`:
    - `predict`/`predictTask` for `Rename`, `Link`/`Unlink` (port of `links.ts:63,83`), `Repeat`, `Remind`
      and `AddSub`, so rows also show them on the next frame;
    - `predictDetail(view, edits)`, including `Move(parent = P)` inside the subtasks and the
      `Delete`/`Restore` of a subtask.
  - `TodayViewModel` implements `EditSink` with its existing `edit()`.
  - `Labels.kt`: `reminderWhen` and `takeCodePoints`. `singleLine` counts code points, and `EntryBar` uses
    it.
- Unit tests to add:
  - `PendingTest`: two views arriving in both orders, a view that doesn't emit, notes session replacement,
    and `lastRevision` never moving backwards;
  - `PredictTest`: each new kind, on a row and on a detail;
  - `LabelsTest`: surrogate pairs at the cut.
- Acceptance tests to turn green: the JVM prediction cases from the test writer.
- Done when: green (no UI yet). This is the riskiest Kotlin slice, so it comes before any UI.
- Depends on: 0

## Slice 4 — Detail page: open, back stack, title, the sheet's controls
- ACs: AC-1, AC-2, AC-3, AC-13 (stack), AC-20 (phone), AC-22, AC-1/AC-2 on another day
- Files:
  - `DetailModel`:
    - the stack and `open`/`follow`/`back`;
    - `watchTask` with `keptStream` and `flatMapLatest` on the top id, deferred while that id has a pending
      `Add`/`AddSub`;
    - `TASK(id)` reported live to `Pending`;
    - `DetailUi` from `predictDetail`;
    - the intents for rename, status, cycle, priority, move to day and delete, read from the task view and
      using the task's own day. Delete clears the stack first;
    - a `deleted` view pops the stack and shows `Notice.TaskDeleted`.
  - `TaskDetail.kt` (option B):
    - the app bar with the round Back and the day;
    - the editable 22 sp title through `singleLine`;
    - the status chip that unfolds the 7 statuses, with the note field;
    - priority;
    - the Move to day… and Delete card (`TaskControls`);
    - empty cards for the later sections;
    - the push/pop slide;
    - `BackHandler`.
  - `TodayScreen`:
    - a row tap or a long-press released without moving calls `open(id)`;
    - the sheet state is removed;
    - `TaskSheet.kt` is deleted.
  - `TodayViewModel.revealOnToday` clears the stack.
  - Re-target android-editing's and android-calendar's sheet device tests to the detail, with the same
    assertions.
- Unit tests to add: `DetailModelTest` (fake core):
  - the stack;
  - deleted, and deleted on resubscribe;
  - deferral for a pending add;
  - intents on a task from another day.
- Acceptance tests to turn green: device AC-1, AC-2, AC-3, AC-20 and AC-22. Go acceptance AC-3
  (UpdateTask title seen through WatchTask).
- Done when: green, and every editing, gestures and calendar device class passes.
- Depends on: E1, 1, 3

## Slice 5 — Notes
- ACs: AC-4, AC-5, AC-6
- Files:
  - `Notes.kt`:
    - `renderNotes` (commonmark-java, GFM task lists, autolink → `AnnotatedString`): headings, emphasis,
      lists, code, quotes, `LinkAnnotation`;
    - a checkbox → source line map that agrees with `notes.json`;
    - `allowedLink` (http, https, mailto), opened with `ACTION_VIEW` + `CATEGORY_BROWSABLE`.
  - The notes card:
    - "Add notes" when there are none;
    - a tap edits the raw text (`MAX_NOTES` 100,000 code points);
    - autosave with a 300 ms debounce, an `edit_session` per focus, and a flush on leave;
    - a faint "Saved";
    - a field with the caret keeps its text against incoming views (AC-19's notes part);
    - a checkbox tap sends `Edit.Notes` with `core.toggleTaskLine`.
- Unit tests to add:
  - `NotesTest`: rendering spans, the line map from the fixture, and the allowlist (`javascript:`,
    `file:`);
  - `DetailModelTest`: the debounce and flush with a test clock, and the session.
- Acceptance tests to turn green: device AC-4, AC-5 and AC-6. Go acceptance AC-5 (another client reads the
  notes while editing continues).
- Done when: green.
- Depends on: 2, 4

## Slice 6 — Subtasks
- ACs: AC-7, AC-8, AC-9
- Files:
  - The subtasks card, top-level tasks only:
    - rows with a check (the same cycle);
    - a tap opens the subtask's detail (push);
    - a pencil renames through `singleLine`;
    - "Add subtask" (Enter keeps it open, hidden when the parent is completed);
    - drag reorder with `listGestures` and android-polish's lifted card and landing line, never nesting
      (`Drop(parent = P)`, day = the parent's own day);
    - `Swipe` right for Done, left for Delete with Undo.
  - A subtask's own detail has no Subtasks or Repeat card.
- Unit tests to add: `DetailModelTest`: the add, reorder and delete intents (Delete builds its snapshot
  from the task view).
- Acceptance tests to turn green: device AC-7, AC-8 and AC-9. Go acceptance AC-7/AC-8 (AddTask with a
  parent, DropTask within the parent).
- Done when: green.
- Depends on: E1, 4

## Slice 7 — Links
- ACs: AC-10, AC-11, AC-12, AC-13
- Files:
  - The links card:
    - the groups, ported from `links.ts:31`;
    - the other task's day when it differs;
    - an unfinished blocker emphasised, done ones dimmed;
    - an unlink control;
    - a tap follows the link (push).
  - `LinkPicker.kt`, unfolding in the card:
    - a Blocked by / Depends on switch;
    - a debounced search through `SearchLinkCandidates` (an empty query lists the shown day's tasks);
    - the disable rule from `LinkPopover.svelte:120` with "would create a loop";
    - a pick toggles or replaces the link and keeps the picker open.
- Unit tests to add: the DetailUi groups, and the disable rule.
- Acceptance tests to turn green: device AC-10 to AC-13. Go acceptance AC-11/AC-12 (LinkTasks,
  UnlinkTasks, `creates_cycle`).
- Done when: green.
- Depends on: 4

## Slice 8 — Repeat
- ACs: AC-14
- Files:
  - The repeat card (top-level tasks only, read-only when completed): `cadenceText` or "Doesn't repeat".
  - `RepeatEditor.kt`:
    - Daily and Weekdays apply at once;
    - Weekly on… (toggles, at least 1), Every N days (1–365), Every N weeks (1–52) and Monthly (1–31), with
      −/+ and Set (disabled out of range);
    - Stop repeating.
  - Intents: `SetRecurrence`/`StopRecurrence` via `Edit.Repeat`.
- Acceptance tests to turn green: device AC-14. Go acceptance AC-14.
- Done when: green.
- Depends on: 4

## Slice 9 — Reminder, permission, refused edits
- ACs: AC-15, AC-16, AC-17, AC-18, AC-19 (phone, whole), AC-21
- Files:
  - The reminder card (read-only when completed): `reminderWhen` or "No reminder".
  - `ReminderEditor.kt`:
    - the presets from `core.reminderPresets`, with times;
    - a `MonthGrid` extended with `min` and `marks = false`;
    - `TimeField.kt` (24 h, ±15 min, starting at the current reminder or 09:00);
    - Set disabled for a past minute, with a hint;
    - Remove;
    - the quiet note via `ReminderNotes.noteFor`/`ReminderNoteCard`.
  - Intents: `SetReminder`/`ClearReminder` via `Edit.Remind`.
  - Check that `ReminderAccess` prompts once after a first reminder is set from the detail; if it doesn't,
    add the core-state trigger.
  - Check that refused edits show "Couldn't save: <reason>" with the core's state (a cycle made meanwhile,
    a past minute).
- Acceptance tests to turn green: device AC-15 to AC-19 and AC-21 (AC-17 with a permission revoke; AC-18
  with a 2-minute alarm, android-alarms' helpers). Go acceptance AC-16 (custom set and clear).
- Done when: green.
- Depends on: 2, 4

## Slice 10 — TalkBack, reduced motion, performance
- ACs: AC-23, AC-24, AC-25
- Files:
  - Semantics:
    - a row click reads "Open details";
    - section headings;
    - links read their group, title, status and day, with "Unlink <title>" and "Open <title>";
    - subtasks get Rename, Delete, Move up and Move down actions (`rowMoves`/`keyboardDrop` inside the
      parent);
    - notes checkboxes and links are focusable;
    - presets read their label and time;
    - a cycle candidate is disabled with its reason.
  - Reduced motion: `areAnimatorsEnabled` gates the push/pop slide and the unfolds.
  - `@Perf` (benchmark build):
    - the detail opens with notes rendered in ≤ 100 ms at 10,000 characters and ≤ 300 ms at 100,000;
    - each detail edit composes in ≤ 16.7 ms in-app (`EditTiming`);
    - link search shows results in ≤ 100 ms at 10k tasks;
    - typing at 100,000 characters drops no keystrokes.
  - Check the APK size delta from commonmark (the target is < ~250 KB with R8). Record it.
- Acceptance tests to turn green: device AC-23 and AC-24, and AC-25 via `make android-perf`.
- Done when: green, plus `make android-perf` passes. The open budget on the Nord 4 is a human check.
- Depends on: 5, 6, 7, 8, 9

## Slice 11 — Docs, ADR, sync check and wrap-up
- ACs: AC-26
- Files:
  - `docs/adr/0045-android-task-detail.md`. Add "amended by 0045" to the status lines of 0039 and 0041.
  - `docs/architecture.md`: the task view, and per-view settling.
  - `test/acceptance/android-details/README.md`: every AC, with where it is tested.
  - AC-26: a sync acceptance test. The phone's core makes each edit and a paired Mac core reads it,
    following the android-editing `EditSyncTest`/`test/androidpeer` pattern.
  - Remove the leftover TODO stubs.
- Done when: green, plus a full `make android-test-device` run (every Today, sync, editing, gestures,
  calendar, polish and details class) is reported, and the app is launched on the AVD and checked through
  the accessibility tree (open a detail, follow a link, set a reminder).
- Depends on: 10

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 | 4 |
| AC-2 | 4 |
| AC-3 | 3 (prediction), 4 |
| AC-4 | 5 |
| AC-5 | 3 (prediction), 5 |
| AC-6 | 2 (rule), 5 |
| AC-7 | 3 (prediction), 6 |
| AC-8 | 3 (prediction), 6 |
| AC-9 | 6 |
| AC-10 | 1 (core), 7 |
| AC-11 | 3 (prediction), 7 |
| AC-12 | 7 |
| AC-13 | 4 (stack), 7 (links) |
| AC-14 | 3 (prediction), 8 |
| AC-15 | 2 (core), 9 |
| AC-16 | 9 |
| AC-17 | 9 |
| AC-18 | 9 |
| AC-19 | 1 (core), 9 (phone) |
| AC-20 | 1 (core), 4 (phone) |
| AC-21 | 9 |
| AC-22 | 4 |
| AC-23 | 10 |
| AC-24 | 10 |
| AC-25 | 10 |
| AC-26 | 11 |
