## Summary

After using the calendar build on the phone, three things got in the way on Today. Away from today, the Today pill and ‹ › wrapped the header onto an extra line. While dragging, the lifted row (and the thumb) covered the spot where the task would land. And the "Day · Week" text tabs took a row of their own.

**How:**
- Header: an icon-only Today control just left of ‹, and a two-icon calendar-page Day/Week switch beside the sync glyph. When the date doesn't fit, it steps down a ladder of shorter forms ("30 Dec", the year moved up to the context line, then smaller sizes, ending at "28/12–3/1"), chosen during composition from the window width. The header never grows at 360 dp and font scale 1.5, and TalkBack always hears the full date.
- Drag: the target is read 32 dp above the finger with a new snap rule (`snapTargetAt`, replacing `rowTargetAt`). It always reads from an item wholly above that point, and only keeps a candidate whose line ends above it, so the insertion line, the nest pill, Week's end-of-day heading or the hovered month cell stay clear of the card and the thumb. `dropInPlace` mirrors the Mac's no-op check, and month cells are read at the same point (`cellAbove`, replacing `dayAt`).
- The lifted task becomes a compact card ("+N subtasks", counted from the model) that floats above the landing indicator. While dragging, the counts line names the landing in words ("→ Thu 24 Dec · after P · Wrap the presents").
- Vibrations go through `HapticTrace` so tests can see them (none added). `docs/design.md` describes the new header and drag.

## Review

3 review rounds; 12 findings raised, 6 fixed, 6 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, correctness, tests) | Opus 5.5 | 1, 2, 3 | every AC traced through the header, drag reading, card and landing code; the fixes, regression tests and device-run causes | 6 / 4 / 0 |
| UX | Sonnet 5.5 | 1 | header, view switch, Today control, landing label and reduced motion, against the spec | 0 / 2 / 0 |

### Verdict: **DONE** (round 3, Opus 5.5)

> Round 2's only fix item is resolved: the remaining device failure has a written cause backed by logcat, a pre-existing test-helper race outside this change's drag path. A full device run of the Today package at this head passes (123/0). The card count and one-indicator fixes hold, and every acceptance criterion is met.

<details><summary>Deferred items (6)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | The one-indicator autoscroll test covers Day only | Week's cell rule has the same shape as Day's |
| minor | The landing label's polite live region rewrites on every target change | TalkBack users move tasks with the move actions, not touch drags |
| minor | The landing label's ellipsis can cut the moved title at large text | The label isn't required whole; polish |
| minor | The nest zone under the last row uses that row's height, not 48 dp | Only the zone's size below the last row |
| minor | The header width ignores horizontal safe-drawing insets | Landscape isn't targeted |
| minor | The 140 ms glide after the lift can briefly overlap a line | Needs a full-row move within 140 ms of the lift |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L252) | At 360 dp / font 1.5 and 411 dp / 1.0, no header state is taller than Day on today |
| [AC-2](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L337) | The date label is never cut or covered, and every header control is ≥ 48 dp |
| [AC-3](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L356) | The Today control returns to today, this week or today's month, and is named "Go to today" |
| [AC-4](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishA11yTest.kt#L103) | TalkBack hears the full date when the visible one is shortened |
| [AC-5](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L429) | When reordering, the insertion line clears the card and the thumb on every frame and the drop lands there |
| [AC-6](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L463) | Nesting shows the hint and target clear of the card and thumb, in Day and Week |
| [AC-7](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L506) | In Week, another day's gap and end of day stay visible and the drop lands there |
| [AC-8](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L560) | A hovered month cell stays visible, and only one indicator shows while autoscrolling under the grid |
| [AC-9](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L652) | Autoscroll reaches the first and last gaps with the indicator visible |
| [AC-10](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L696) | Releasing where no indicator shows changes nothing |
| [AC-11](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L803) | The card shows the title and how many subtasks move, collapsed parents included |
| [AC-12](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L882) | One vibration on lift, none on target changes, the swipe tick unchanged |
| [AC-13](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L962) | One tap switches Day/Week, keeping the date |
| [AC-14](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishTest.kt#L990) | No pinch or header swipe switches the view |
| [AC-15](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishA11yTest.kt#L139) | TalkBack reads "Day view"/"Week view" with selection, "Go to today", and the landing politely |
| [AC-16](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishA11yTest.kt#L255) | With animations off, the lift, switch and Today control change at once |
| [AC-17](https://github.com/nacx/dayplan/blob/486e74cd18d7fca9d84a36cbab8eae6757c7024a/android/app/src/androidTest/java/dev/nacx/dayplan/today/PolishPerfTest.kt#L117) | Day ↔ Week ≤ 100 ms and a drop composed in the next frame on the benchmark build |

The week-drag jank budget (≤ 1 % on the Nord 4) is a manual check: injected touches don't lift rows on the emulator, as on `mobile`.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
