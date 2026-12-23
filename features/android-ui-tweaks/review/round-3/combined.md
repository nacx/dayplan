## Reviewer: combined
## Scope checked
- What I read: the round-3 context pack, diff.patch (1 file, +12 −12), spec.md (AC table written from it), the round-1 and round-2 verdicts, round-2 combined.md, and the round-1, round-2 and round-3 checks.md.
- What I checked:
  - `git diff -w --stat ff92829 815e69d` is empty, so the round-3 commit changes whitespace only. HEAD is 815e69d.
  - I read `TodayScreen.kt:985-1012`: the slid `Column` body is now indented one level.
  - I checked which device test classes exist. UiTweaksTest is the class gradle was killed in, and checks.md says every Day-list suite ran before it. UiTweaksTest was then run in full at HEAD.
  - I read `ThemeTest.ac18_*` (lines 55-110) and the feature's `Color.kt` change. The feature adds only `pillFill`, used by the Week pill, so it can't affect the shell background ThemeTest samples.
  - I read `UiTweaksTest.ac5` (lines 374-401). It uses the same `waitForIdle` plus bounds-read pattern as PolishTest.ac1/ac6, which hit the same "performMeasureAndLayout during measure" harness race.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | pass | Unchanged since r1: `UiTweaksTest.ac1` and the JVM `labelsFit` tests. |
| AC-2 | pass | Unchanged: `ac2` at 393 dp (1.5, 2.0) and 360 dp. |
| AC-3 | pass | Unchanged: `ac3`. |
| AC-4 | pass | Unchanged since r2: 48 dp `Role.Tab` segments; `checkThumb` passes in both states. |
| AC-5 | pass | `UiTweaksTest.ac5` passes alone twice at HEAD; it failed once in the batch on the harness race (see below). PolishTest passed in the full run at ff92829. |
| AC-6 | open (human) | Nord4 check against the approved prototype is pending (phone not connected). |
| AC-7 | pass | Unchanged: `ac7` in light and dark. |
| AC-8 | pass | `ac8_day` divider-strip check passes and was mutation-checked in r2. Every Day-list suite passed at ff92829. |
| AC-9 | pass | Unchanged since r2. |
| AC-10 | pass | Full device suite at ff92829 (815e69d differs only by whitespace): every Day-list suite passed. The remaining batch failures (ThemeTest.ac18, ReminderSyncTest ×2) pass alone at HEAD. Perf at HEAD: 22 of 22 pass, leaving out the 3 autoscroll drags that already fail on mobile 656161a. |

Earlier fix items:
- FX-3 (r1/r2): resolved. Device and perf results are now recorded per suite in `review/round-2/checks.md` and `review/round-3/checks.md`.
- FX-7 (r2): resolved, at `TodayScreen.kt:996-1008`.
- FX-1, FX-2, FX-4, FX-5, FX-6: still resolved. This round changed only whitespace.

### PRAC-1 [minor] Batch-only failures outside r1's pre-existing list
- **Where:**
  - `ThemeTest.ac18_switchingWhileOpenRestylesAndKeepsTheCount`, which failed with "is #141416 … want one of [#141416, #202024]". The value read on the final frame is one the test accepts.
  - `UiTweaksTest.ac5`, which failed on the harness race "performMeasureAndLayout called during measure layout".
- **Rule:** the checks gate and the user's "fix flakes at their cause" rule.
- **Evidence:**
  - Both pass alone at HEAD.
  - ThemeTest samples the shell background, which this feature doesn't change (it only adds `pillFill`). Its message shows a race between the wait timing out and the next frame, not a wrong color.
  - ac5's race is the same one as the pre-existing PolishTest.ac1/ac6 and uses the same pattern.
  - ReminderSyncTest also failed in r1's full run, because it shares another session's test peer.
- **Fix:** add these three tests to the separate root-cause PR on mobile. That PR already covers PolishTest.ac1/ac6, CalendarViewsTest.ac17 and the three perf drags. No change in this feature.

## Learnings candidates
- A test added by a feature that copies a pattern already known to hit a harness race (here `waitForIdle` and then reading bounds) inherits that flake. Name the shared root cause in the follow-up flake PR rather than treating the new test as a regression.
