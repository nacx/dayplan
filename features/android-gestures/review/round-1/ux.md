## Reviewer: UX
## Scope checked
I read the context pack, spec, settled.md and the diff for strings.xml, Labels.kt, RowGestures.kt, DragLayer.kt, and the header, swipe and row sections of TodayScreen.kt. I checked them against the existing Today screen as the baseline. Nothing was run, because this is Android UI code and I did not launch the AVD. Settled items were not re-raised: swipe roles, no Undo for Done or drag, TalkBack actions only, and the header layout.

## Findings
### UX-1 [major] Swipe layer text and icon are white on light fills in dark theme (contrast)
- Where: android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt:816 and :826-831. The colours are defined in android/app/src/main/java/dev/nacx/dayplan/ui/theme/Color.kt:41,57,91,105.
- Rule: spec "Accessibility" / the Web-UI-style contrast checklist. The theme already defines `onError` as the readable colour on `error`, and the app has a dark-theme test (ThemeTest).
- Evidence: `SwipeBackground` hardcodes `Color.White` for the "Done" and "Delete" label (14sp) and the icon. In dark theme the Done fill is `syncOk` 0xFF6CC08B and the Delete fill is `error` 0xFFFF6B61. By my estimate, white on these is about 2.1:1 and 2.9:1. That is well under 4.5:1, and the theme itself pairs `error` with a dark `onError` (0xFF141416) there. In light theme, white on 0xFF3F8F5A is about 4.1:1, also slightly under AA for 14sp text.
- Fix: use `MaterialTheme.colorScheme.onError` for the Delete layer. For the Done layer, add an `onSyncOk` extra (dark text in dark theme, white in light theme), or darken the light fill so 4.5:1 holds in both themes. Use that colour for both icon and label.

### UX-2 [minor] Day label strings are hardcoded English and bypass strings.xml
- Where: android/app/src/main/java/dev/nacx/dayplan/today/Labels.kt:67-73
- Rule: copy consistency. The same diff adds `R.string.today` and uses it for the Today pill, and the rest of the new UI uses `stringResource`.
- Evidence: `dayLabel` returns the literals "Today", "Yesterday" and "Tomorrow", while the pill beside it reads from `R.string.today`. The two can drift apart, and the header won't localize.
- Fix: map the three cases to string resources in the composable. Alternatively, pass resolved strings into `dayLabel`, as `reminderLabel` does for its locale. If `Labels.kt` is deliberately English-only like the other label helpers, record that and treat this as a nit.

### UX-3 [minor] The `dayLabel` insertion split `reminderLabel`'s KDoc from its function
- Where: android/app/src/main/java/dev/nacx/dayplan/today/Labels.kt:64-75
- Rule: readability and consistency.
- Evidence: the `reminderLabel` doc comment ("A reminder chip's label seen on [today]…") now sits directly above `dayLabel`'s own KDoc. As a result `reminderLabel` has no doc, and the stray block is read as `dayLabel`'s.
- Fix: move `dayLabel` above that comment block, or move the comment back down to `reminderLabel`.

### UX-4 [minor] The Today pill's touch target is 32dp, below the 48dp used by its neighbours
- Where: android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt:441-444
- Rule: Android touch-target guidance. The sibling `DayButton` controls are 48dp (`size(48.dp)`, line 482).
- Evidence: the pill uses `defaultMinSize(minHeight = 32.dp)` with 6dp padding, and sits next to the 48dp ‹ › buttons. It is a primary navigation control.
- Fix: extend the clickable area to 48dp, for example `minimumInteractiveComponentSize()` on the clickable, and keep the visual pill at 32dp. This is a confirm-on-device item and not an AC failure.

## Learnings candidates
- Checklist item for Compose gesture layers: text and icons drawn on semantic fills (swipe backgrounds, chips) use the theme's `on*` colours, never `Color.White`, and contrast is checked in both themes.
