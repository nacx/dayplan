## Reviewer: UX
## Scope checked
I read the spec, settled.md, the checks, and the changed UI code: `WeekAgenda.kt`, `MonthGrid.kt`, the header, tabs and date row in `TodayScreen.kt`, the `TaskSheet.kt` picker, and `strings.xml`. I compared them with the existing Day screen and `EntryBar` patterns. I did not run the app, because this is an Android UI, so there is no CLI `--help` to quote. Judgments below come from the code and the checks.md results (152/152 device tests, a11y tests present).

## Findings
### UX-1 [minor] The "+" icon on the week's add row is not tappable
- Where: `/Users/nacx/src/git-worktrees/dayplan-android-calendar/android/app/src/main/java/dev/nacx/dayplan/today/WeekAgenda.kt:352-373`
- Rule: spec, Week agenda ("a way to add a task to the end of that day, in place"); Material touch-target conventions.
- Evidence: Only the `Text` label carries `.clickable(onOpen)`. The 14 dp padding, the 16 dp `Icon` and the 12 dp spacer to its left (about 42 dp) do nothing when tapped. A user who taps the "+" glyph gets no response, and that glyph is the affordance's visual anchor.
- Fix: Put the `clickable(role = Button, onClick = onOpen)` on the whole row while it is closed, instead of on the label alone. Keep the icon with `contentDescription = null`.

### UX-2 [minor] Week range and date labels are assembled in English order
- Where: `/Users/nacx/src/git-worktrees/dayplan-android-calendar/android/app/src/main/java/dev/nacx/dayplan/today/Calendar.kt:42-56`; `WeekAgenda.kt:315`
- Rule: consistency with the existing `dayDate` helper. I did not check how it orders day and month, so confirm that.
- Evidence: `weekLabel`, `longDay` and the day heading build "21 Dec – 27 Dec" and "Tuesday 22 Dec" by string concatenation, so the order is fixed to day-then-month. In the US locale, "Dec 21 – 27" would be expected. The spec says "the locale's weekday and date" for Day. Day's existing label may already use a `DateTimeFormatter`, in which case Week and Day would differ in a non-English locale. The app is English-only today.
- Fix: If `dayDate` uses locale patterns, use `DateTimeFormatter.ofLocalizedDate` or a skeleton pattern here too. Otherwise leave it as it is.

### UX-3 [minor] Mode switch can briefly show the Day list under the Week tab
- Where: `/Users/nacx/src/git-worktrees/dayplan-android-calendar/android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt`, the `state.mode == ViewMode.WEEK && week != null` branch
- Rule: spec, Views and switching ("one tap, no new screen").
- Evidence: If the state has `mode == WEEK` but `week == null` (the week's sections not loaded yet), the code falls through to the Day list or Day's empty state while the Week tab is shown as selected. I did not confirm this window exists. I did not read the view model, and the checks show Day↔Week at 70 ms.
- Fix: Confirm in `TodayViewModel` that `mode` and `week` change in the same emission. If they can differ, keep the previous list until `week` arrives.

## Learnings candidates
- none
