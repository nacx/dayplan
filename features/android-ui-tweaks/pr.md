## Summary

On the phone (a 393 dp OnePlus Nord4), four things looked wrong. "Medium" wrapped onto a second line in the task detail's priority selector. The Day/Week switch glyphs didn't read well. Drag & drop in the list and of subtasks didn't look or feel right, and the two looked different. The Week view's "Today" chip was heavy and made its heading taller than the other days'.

**How:**
- **Priority:** the selector is a four-dot scale across the card. Each label stays on one line: it switches to the short form "Med" only when the full word doesn't fit, and TalkBack always reads the full name.
- **Day/Week switch:** a sliding pill with the letters D | W (48 dp tabs, "Day view" / "Week view").
- **Today pill:** smaller and fully rounded, with its own line height, on a fill that keeps white text at 5.2:1.
- **Drag & drop:** the landing spot opens as a dashed gap the rows slide away from, drawn only (layout and hit testing keep the un-slid places). The target is read 64 dp above the finger, and a candidate is kept only when the gap *as drawn* clears the thumb. The lifted task shows as a compact chip.
- **Shared drag visuals:** extracted into `DragVisuals.kt`. The subtask drag in the detail now reads its landing with the list's snap rule and the same chip and gap.
- **Drop behaviour** is unchanged. The android-polish tests now check the gap instead of the old line and the nest tint.

## Review

3 review rounds; 9 findings raised, 7 fixed, 2 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1, 2, 3 | AC traces, the gap's guard and slide, the switch and divider geometry, the full device and perf runs at HEAD | 6 / 2 / 0 |
| UX | Sonnet 5.5 | 1 | Priority and switch semantics, touch targets, the pill's shape, reduced motion | 1 / 0 / 0 |

### Reviewer verdict: **DONE** (round 3, Opus 5.5)

> The round-3 change is whitespace only, and the open check from rounds 1–2 is met: the full device suite and the perf run are recorded, every Day-list suite passes, and every perf budget holds except three drags that already fail on mobile. The remaining batch-only failures pass alone and aren't caused by this change. AC-6 is a human check.

<details><summary>Deferred items (2)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | The subtask gap covers "Add a subtask", and the card's clip cuts it for done tasks | Revisit after the on-device look check |
| minor | Batch-only flakes and pre-existing failures: PolishTest ac1/ac6, UiTweaksTest ac5, CalendarViewsTest ac17, ThemeTest ac18, ReminderSyncTest ×2, and three autoscroll perf drags (GesturesPerfTest ac30, CalendarPerfTest ac24, PolishPerfTest ac17) | They pass alone, or fail or hang on mobile too; they get a root-cause fix in a separate PR on mobile |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/815e69dbc4e61e11f04e0a0719776fa5a9ff449e/android/app/src/androidTest/java/dev/nacx/dayplan/today/UiTweaksTest.kt#L248) | At 393 dp and font 1.0, 1.15 and 1.3, None, Low, Medium and High each show their full word on one line |
| [AC-2](https://github.com/nacx/dayplan/blob/815e69dbc4e61e11f04e0a0719776fa5a9ff449e/android/app/src/androidTest/java/dev/nacx/dayplan/today/UiTweaksTest.kt#L264) | At font 1.5 and 2.0, and at 360 dp, labels never wrap or get cut, and keep their full spoken names |
| [AC-3](https://github.com/nacx/dayplan/blob/815e69dbc4e61e11f04e0a0719776fa5a9ff449e/android/app/src/androidTest/java/dev/nacx/dayplan/today/UiTweaksTest.kt#L281) | Tapping Medium selects it and stores it |
| [AC-4](https://github.com/nacx/dayplan/blob/815e69dbc4e61e11f04e0a0719776fa5a9ff449e/android/app/src/androidTest/java/dev/nacx/dayplan/today/UiTweaksTest.kt#L342) | The switch changes Day/Week in one tap, is named "Day view" / "Week view", has 48 dp targets, and its thumb sits inside the track |
| [AC-5](https://github.com/nacx/dayplan/blob/815e69dbc4e61e11f04e0a0719776fa5a9ff449e/android/app/src/androidTest/java/dev/nacx/dayplan/today/UiTweaksTest.kt#L374) | The switch keeps the header no taller at 360 dp and font 1.5 |
| [AC-6](https://github.com/nacx/dayplan/blob/815e69dbc4e61e11f04e0a0719776fa5a9ff449e/test/acceptance/android-ui-tweaks/README.md) | The switch matches the approved look on the device (human check) |
| [AC-7](https://github.com/nacx/dayplan/blob/815e69dbc4e61e11f04e0a0719776fa5a9ff449e/android/app/src/androidTest/java/dev/nacx/dayplan/today/UiTweaksTest.kt#L462) | Today's Week pill is fully rounded and smaller than before, and the heading is no taller than another day's |
| [AC-8](https://github.com/nacx/dayplan/blob/815e69dbc4e61e11f04e0a0719776fa5a9ff449e/android/app/src/androidTest/java/dev/nacx/dayplan/today/UiTweaksTest.kt#L539) | The list's gap opens where the task lands, stays clear of the chip and thumb, and the rows (dividers too) slide with it |
| [AC-9](https://github.com/nacx/dayplan/blob/815e69dbc4e61e11f04e0a0719776fa5a9ff449e/android/app/src/androidTest/java/dev/nacx/dayplan/today/UiTweaksTest.kt#L793) | The subtask drag uses the same chip and gap and lands where shown |
| [AC-10](https://github.com/nacx/dayplan/blob/815e69dbc4e61e11f04e0a0719776fa5a9ff449e/test/acceptance/android-ui-tweaks/README.md) | The existing drag, drop, nesting and other-day suites still pass |

The JVM tests cover the pure parts: label fit, which rows slide, where the gap opens, and the slide. AC-6 is checked by eye on the Nord4.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
