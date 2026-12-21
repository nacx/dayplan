## Reviewer: combined
## Scope checked
I reviewed round 2 (`04cc4a1..8470449`), the round-1 fix commit. I kept the AC table on the full feature range (`72283e5..8470449`).

What I read:
- Feature and round files: context.md, the round-2 diff.patch and checks.md, the round-1 verdict.md and combined.md (for the full-range AC table), and spec.md (AC-9).
- Code: `MainActivity.kt` (the screen switch, the `today` ViewModel scope and the new `onStop`), and in `TodayScreen.kt` the lifecycle effects at :241/:249 and `SwipeBackground`. Also `TodayViewModel.kt` (`onStopped` / `onForeground` and the Starting state), `TodayUiState.kt`, `Labels.kt`, `ui/theme/Color.kt`, `strings.xml`, `GesturesTest.kt`, `GesturesAcceptanceTest.kt` and `LabelsTest.kt`.

Commands:
- Searched for the callers of `dayLabel`, `onStopped`, `onForeground` and `DayplanColors(`, for `ON_START` / `LifecycleEventEffect`, and for activity launches from the Sync package.
- Recomputed the WCAG contrast ratios with a short Python script: white on 0x2E7D4F is 5.05:1, 0x141416 on 0x6CC08B is 8.37:1, 0x141416 on 0xFF6B61 is 6.60:1, and white on 0xC4322B is 5.47:1.

Checks are green at HEAD, including the device run of the new `ac9_syncAndRotationKeepTheDay`. Proto and API wording and the UX visuals are left to the api and ux specialists running this round.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `Header` now resolves the near-day labels from `R.string.today/yesterday/tomorrow`; other days use `dayLabel`. Starting uses `state.today` from the VM clock (FX-5). |
| AC-2 – AC-8 | met | unchanged since round 1 (see the round-1 table) |
| AC-9 | met | `MainActivity.onStop` calls `today.onStopped()` only when `!isChangingConfigurations`. `onForeground()` calls `goToday()` only when that flag is set, then clears it. The reminder path (`revealOnToday`) is unchanged. Covered by the JVM test (a start without a stop keeps yesterday; stop then start shows today) and by device tests (back from Sync and `scenario.recreate()` keep tomorrow; the existing background/return ac9 test still passes). |
| AC-10 – AC-21 | met | unchanged since round 1 |
| AC-22, AC-24 | met | swipe layers are unchanged in behaviour; the colours are now readable (FX-2) |
| AC-23, AC-25 – AC-29 | met | unchanged since round 1 |
| AC-30 | met (AVD) | unchanged; the Nord 4 drag is still a human check |

All five round-1 fix items are resolved:
- **FX-1 (PRAC-1):** resolved, as described in the AC-9 row. The device rotation test does exercise the fix: `Activity.recreate()` sets `isChangingConfigurations`, and the `viewModels` ViewModel survives the recreation.
- **FX-2 (UX-1):** resolved.
  - The Delete layer uses `colorScheme.onError` on `error`: 5.47:1 in light, 6.60:1 in dark.
  - The Done layer uses `extras.swipeDone` / `onSwipeDone`: white on 0x2E7D4F (5.05:1) in light, 0x141416 on 0x6CC08B (8.37:1) in dark.
  - The icon and the label share the same on-colour.
- **FX-3 (CONS-1, UX-2, UX-3):** resolved. The new `yesterday` and `tomorrow` strings are used in `Header`. The `reminderLabel` KDoc is back above `reminderLabel`, and `dayLabel` has its own KDoc saying it is the JVM stand-in. `LabelsTest` is unchanged and green.
- **FX-4 (API-1):** resolved. The `planner.proto` DropTask comment now says "at the top level a completed task never changes day (under a parent a task takes the parent's day)". All generated outputs are regenerated, and `make breaking` and `make lint` pass.
- **FX-5 (PRAC-2 part):** resolved. `TodayUiState.Starting(day, today)` is filled from `LocalDate.now(clock)`, and `Header` gets `state.today`.

I found no new blocking or major issues in the fix range.

Things I checked and accepted:
- If the app is backgrounded while the Sync screen is up, the flag stays set until Today next starts, so going back to Today later shows today. This follows the spec's intent: the user did leave and return to the app. It is not a finding.
- The same applies when the user opens the system settings from the reminder note and comes back: that is a real stop and return.
- The `swipeDone = syncOk` / `onSwipeDone = White` defaults in the `DayplanColors` constructor, and the `Starting(today = day)` default, are never used because every instance passes explicit values. I am not raising either.

I have no SPEC, ARCH, CONS, PRAC or TEST findings for this round.

## Learnings candidates
- A "the app came back" reset needs a flag set in `Activity.onStop` only when `!isChangingConfigurations`, and consumed by the next start. A composable lifecycle effect on its own also fires on in-app screen switches and on recreation, because a new observer is replayed the current state. Test it with `scenario.recreate()` and an in-app round trip, next to the real background/return test. (This confirms the round-1 candidate.)
