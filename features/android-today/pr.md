## Summary

The Android app ran the Go core but only showed today's date and an open-task count. This adds the first real screen: a read-only Today list that matches the desktop's order and at-a-glance signals, stays live as anything changes in the core, and never waits. Two bugs that were already there are fixed along the way: the core computed "today" in UTC on the phone, and the Kotlin client cut every stream after 10 s.

**How:**
- New core read model `WatchDay` (latest-value stream): the local day's view, ready to render (core order, every subtask, carried over, blocked by a prerequisite, has notes, live series, counts), sent only when it changes, rolled over at midnight by the shared day watcher, bounded by shape and a 2000-task cap (ADR 0039, amending 0011/0014/0028/0038). Kotlin keeps no product rules: it filters completed tasks, applies a pending collapse until a view at the write's revision confirms it, and formats.
- Compose Today screen: header counts with a show-completed toggle, one row per task with status, priority, tag/note, cadence, reminder chip, carried-over, notes and link glyphs, and a collapse chevron that writes through `SetCollapsed`. Each row is one TalkBack item. Theme colors are mapped from the desktop tokens.
- Bridge: `Open` takes the device's time zone and sets the process zone once, with `time/tzdata` embedded. Client: server streams no longer have connect-kotlin's 10 s default timeout.
- Debug-only sample-day seed (`adb shell am broadcast -n dev.nacx.dayplan.debug/dev.nacx.dayplan.debug.SeedReceiver`), and a `benchmark` build type so `make android-perf` measures release code.

## Review

2 review rounds; 11 findings raised, 2 fixed, 9 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1, 2 | Every AC against the core view, adapter, bridge zone, view model, screen, seed and tests; then the round-1 fixes | 2 / 4 / 0 |
| Security | Opus 5.5 | 1 | Debug seed reachability, the new stream's exposure, zone input, prefs storage, logging, build changes | 0 / 0 / 0 |
| API | Opus 5.5 | 1 | `WatchDay` contract, buf lint/format/breaking, handler behavior, revision semantics, docs | 0 / 2 / 0 |
| UX | Sonnet 5.5 | 1 | Today screen states, controls and TalkBack semantics; the seed command | 0 / 3 / 0 |

### Verdict: **DONE** (round 2, Opus 5.5)

> Both round-1 fix items are resolved and verified: TalkBack now reads each row's title, status note and every fact (the test asserts on what the platform reads), and coming back from the background keeps the last view and the scroll position (a JVM test fails without the fix). All checks are green; no blocking or major findings remain.

<details><summary>Deferred items (9)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | The done toggle is under 48 dp and has no explicit label | Still announced as a switch with its state; polish |
| minor | Unused `show_completed` string | Goes with the toggle label above |
| minor | The seed prints no result on the adb side | Logcat lines are what the spec asks; debug-only |
| minor | Dangling "·" in the counts string; the date has no heading semantics | Polish |
| minor | `WatchDayResponse.revision` doc overstates the guarantee | Doc-only; the client handles the case |
| minor | `Task.notes` doc doesn't say day views leave notes empty | Doc-only |
| minor | `DayTask.task` doc names a nonexistent GetTask | Doc-only |
| minor | The seed's emptiness check covers 10 years back to 1 year ahead | Debug-only; a miss only adds a sample day |
| minor | After midnight, yesterday's view shows for ~2 frames on return | Same window as the old loading flash; the next view replaces it |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/test/acceptance/android-today/day_test.go#L30) | The header counts open / in progress / done over today's top-level tasks |
| [AC-2](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/test/acceptance/android-today/day_test.go#L62) | Today holds today's tasks, unfinished earlier ones and ones completed today, in core order |
| [AC-3](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayTest.kt#L113) | Completed tasks are hidden by default and the done count toggles them |
| [AC-4](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayTest.kt#L145) | The show-completed choice survives a restart |
| [AC-5](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/test/acceptance/android-today/day_test.go#L89) | Subtasks follow their parent in rank order and progress counts every subtask |
| [AC-6](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/test/acceptance/android-today/day_test.go#L142) | A stored collapse hides the subtasks |
| [AC-7](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayTest.kt#L202) | The chevron hides or shows subtasks at once and stores the collapse in the core |
| [AC-8](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/test/java/dev/nacx/dayplan/today/TodayAcceptanceTest.kt#L223) | A failed collapse returns to the core's state with no dialog |
| [AC-9](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayTest.kt#L245) | Each status has its check, tag and one-line note |
| [AC-10](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayTest.kt#L296) | Each priority has its own dot |
| [AC-11](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/test/acceptance/android-today/day_test.go#L159) | Only tasks planned before today show as carried over |
| [AC-12](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/test/acceptance/android-today/day_test.go#L179) | The notes glyph and the series cadence show where they apply |
| [AC-13](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/test/acceptance/android-today/live_test.go#L32) | Blocked vs linked glyphs, and a prerequisite completed elsewhere unblocks live |
| [AC-14](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayTest.kt#L423) | Reminder chips show their time (and day), accented within the hour |
| [AC-15](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/test/acceptance/android-today/live_test.go#L84) | Changes from another client appear without any action |
| [AC-16](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/test/java/dev/nacx/dayplan/today/TodayAcceptanceTest.kt#L317) | A dropped stream recovers with backoff, keeping the last rows, with no error |
| [AC-17](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayTest.kt#L489) | An empty day reads "Nothing planned for today." |
| [AC-18](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayTest.kt#L505) | No progress indicator, nothing on the main thread, the date before the list |
| [AC-19](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/test/acceptance/android-today/live_test.go#L158) | Past midnight, the view moves to the new day and carries the task over |
| [AC-20](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayA11yTest.kt#L77) | TalkBack reads each row as one item with every fact; chevron, live counts and toggle |
| [AC-21](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/androidTest/java/dev/nacx/dayplan/today/SeedTest.kt#L88) | The debug seed fills a sample day once and skips after |
| [AC-22](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayPerfTest.kt#L99) | Budgets with 10k tasks: first rows, scroll, remote change (local only, `make android-perf`) |
| [AC-23](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayThemeTest.kt#L80) | Indicators use the token colors in light and dark |
| [AC-24](https://github.com/nacx/dayplan/blob/6d926bd04b7bad3e6c30a8e7e94088c73bc621e0/test/acceptance/android-today/day_test.go#L217) | A day over the cap shows whole entries plus "N more tasks not shown"; counts cover all |

TalkBack by ear and scroll smoothness on a real phone (≤ 1% dropped frames; the emulator budget is ≤ 3%) are human checks.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
