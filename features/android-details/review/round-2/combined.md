## Reviewer: combined
## Scope checked
- Read the round-2 context pack, `diff.patch` (95847051..001886f, a single commit "fix(android-details): review round 1"), the round-1 `verdict.md` and `combined.md` AC table, and the round-2 `checks.md`.
- Read the current `DetailModel.kt` (the stack, `views`, `detail`/`held`, `rename`/`typingTitle`/`flush`, `received`), plus `TaskDetail.kt` (`TitleField`, `NotesField`, `DetailOverlay` transitionSpec/BackHandler) and `TodayScreen.kt` (`NoticeBar`, `detailOpen`).
- Grepped for every collector of `detail`/`open` and every use of `typingTitle`/`typing`.
- I traced each round-1 FX item against the code and the new device tests. No commands were run beyond reading and grep: the review was read-only, and the device suite results come from `checks.md`.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1, 2, 4, 5, 7, 9, 10, 11, 12, 14, 15, 16, 18, 22, 23, 26 | met | unchanged since round 1 (see the r1 table). AC-22's reveal still `clear()`s, and `clear()` now also flushes titles |
| AC-3 | met | `TitleField` reports every keystroke through `typingTitle(id, …)`. `flush()` (DetailModel.kt:268) commits typed titles for their own id before `open`/`follow`/`back`/`clear` change the stack. Blank still reverts. Device test `r1_aTitleLeftWithoutDoneIsSaved` |
| AC-6 | met | `LinkAnnotation.Url(..., listener)` → `openNotesLink`: re-checks `allowedLink`, ACTION_VIEW + CATEGORY_BROWSABLE + NEW_TASK, catches ActivityNotFoundException. Test `r1_aNotesLinkOpensAsABrowsableIntent` |
| AC-8 | met | while a detail is open, the snackbar is docked inside `TaskDetail` (`notice?.invoke()` after the weighted scroll column) and the list's copy is suppressed. `r1_theSnackbarShowsAboveAnOpenDetail` clicks Undo with a real touch on root coordinates, so hit-testing respects z-order |
| AC-13 | met | `held` keeps the last page while the stack top's view is pending. Back from depth 1 shows held (depth 1) and then T (depth 0), a pop; follow is a push. `BackHandler(enabled = opened || detail != null)` |
| AC-17 | met | `Log.i(..., "notification permission granted/denied")` in the launcher callback (MainActivity.kt:345) |
| AC-19 | met | test now grants notifications first |
| AC-20 | met | `received` pops the stack and notifies. The notice shows on the page beneath, or on the list when the stack empties |
| AC-21 | met | same docked notice as AC-8 |
| AC-24 | met | `!motion` → no transition, and `held` removes the closed-state flash |
| AC-25 | met as settled | predict still runs on the collector; checks show DetailsTest green |

Round-1 fix items:
- **FX-1:** resolved.
- **FX-2:** resolved. Rename intents carry their id, and uncommitted titles and subtask renames are flushed per id.
- **FX-3:** resolved.
- **FX-4:** resolved. `WhileSubscribed(STOP_MS = 5_000)`. On resume, `views` restarts and the in-band `deleted` pops the stack while `held` covers the gap. No other eager collector of `detail` exists (grep).
- **FX-5:** resolved.
- **FX-6:** resolved.
- **FX-7:** resolved. Base run at c163f38: `ReminderSyncTest` fails one case per run on the base too. `CalendarA11yTest ac22` passed on the base and when run alone here.

### PRAC-1 [minor] A blank-reverted title leaves a stale entry that a later flush sends as a rename
- Where: TaskDetail.kt `TitleField.commit` (`onTyping(ui.title)` on a blank title); DetailModel.kt:227 `typingTitle` and :268 `flush`.
- Evidence: the user clears the title and taps away. `titles[id]` now holds the old title. The next flush (the notes autosave, Back, a link) calls `rename(id, oldTitle)`. If another client renamed the task in between, `knownTitle` is the new title, so the flush reverts the remote rename. This needs a blank-and-leave plus a concurrent remote rename, so it is narrow.
- Fix: on a blank revert, drop the entry (a `clearTyping(id)` intent, or `typingTitle` removing the entry when the text equals the shown title) instead of storing the old title.

### PRAC-2 [minor] The notes autosave can commit a half-typed title
- Where: DetailModel.kt:262 (`saveJob` → `flush()`), which now also renames every typed title.
- Evidence: losing focus on the notes field does not flush; the save fires 300 ms later. A user who types notes, then taps the title and types within 300 ms gets the partial title committed as its own rename (an extra edit and sync write). The window is small.
- Fix: the autosave job flushes the notes only; titles flush only on navigation.

### TEST-1 [minor] Test gaps and wording
- The leave-without-Done path for a subtask's `RenameField` has no test. A JVM `DetailsAcceptanceTest` case would be cheap.
- `r1_theSnackbarShowsAboveAnOpenDetail` asserts `detailShown()` with the message "the detail closed", and its `assertNotNull("A was touched", stored(a))` says nothing about the fix.
- FX-3's "follow pushes, Back pops" has no direct assertion; it is covered only by the existing AC-13/24 tests staying green.

### UX-ish [minor] Two snackbars during a page slide
- Both the entering and the exiting `TaskDetail` render `notice` during the AnimatedContent transition, so for about 300 ms two snackbars can show, each with a `TodayTags.UNDO` node. This is cosmetic. A `onNodeWithTag(UNDO)` issued mid-slide would see two nodes.

## Learnings candidates
- A model that buffers "typed but uncommitted" field values must clear the buffer on every path where the field gives up its edit (revert, not only commit), or a later flush replays stale text over newer remote state.
- A notice docked inside an AnimatedContent page is composed once per page that is visible during the transition: host it outside the animated content when it must be single.
