# Round 1 verdict: FIX
There are three major defects in primary flows and one blocking AC gap, all checked against the code. The blocking gap: while a detail is open, every snackbar is drawn underneath the page, so AC-8's subtask Undo and AC-21's notice can't be seen. The three majors:
- A title typed without Done is never saved to its task when the page is left.
- Following a link or going Back passes through an empty state, so the list flashes and the slide runs the wrong way.
- The task stream keeps running in the background.

The permission-outcome log line is missing too. No specialist raised a blocking or major finding. SEC-1 is included because it is a cheap fix that brings the code back to the design and removes a possible crash.

## Fix brief
### FX-1 (from SPEC-1, TEST-1) Snackbars must show above an open detail
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt:420` and `:442`, and `TaskDetail.kt` (`DetailOverlay`).
- **Problem:** `NoticeBar` sits inside the list's Surface, and `DetailOverlay` is drawn after it in the same Box with an opaque full-size background. While any detail is open, these notices are hidden from sighted users:
  - the subtask-delete Undo (AC-8)
  - "Couldn't save: <reason>" (AC-21)
  - "This task was deleted" when there is still a detail underneath (AC-20)

  The device tests pass only because they work on the semantics tree.
- **Expected outcome:**
  - The notice is drawn above the detail page, with the same position and behaviour as on the list.
  - A device test fails if the snackbar is covered by the page. One way is to check pixels or layering: the snackbar region rendered via `captureToImage`, or the notice hosted in a layer after the overlay. A semantics-only presence check is not enough.

### FX-2 (from PRAC-2, TEST-1) Uncommitted title and subtask renames must reach their own task when the page is left
- **Where:**
  - `today/TaskDetail.kt:236-266` (`TitleField`)
  - `today/SubtasksCard.kt:276-298` (`RenameField`)
  - `today/DetailModel.kt:173-209` (`back`, `follow`, `clear`, `rename`)
- **Problem:** the title commits only on Done or in `onFocusChanged`. `DetailModel.rename(title)` renames whatever task is on top of the stack when it is called. Picture someone who types a fix and leaves with Back, the app-bar Back, a link or a subtask, without pressing Done. Their edit is either lost or applied to a different task. `renameSubtask` loses it the same way.
- **Expected outcome:**
  - Rename intents carry their task id.
  - An uncommitted title or subtask rename is committed for its own task when the page is left (back, follow, clear), the way typed notes are flushed now. A blank title still reverts and sends nothing.
  - A device test types a title, leaves with Back without pressing Done, and asserts the stored title.

### FX-3 (from PRAC-1) No closed-state gap when following a link or going Back
- **Where:** `today/DetailModel.kt:98-127` (`views` and `detail`), and `TaskDetail.kt:354-368`.
- **Problem:** when the stack changes, `detail` becomes `null` until the new task's WatchTask view arrives, which takes about 20–45 ms. As a result:
  - The page goes page → null → page, so AnimatedContent plays a pop then a push. Following a link slides T out to the right; Back brings T in from the right.
  - With "Remove animations" on, the list flashes in between.
  - The BackHandler is switched off during the gap.
- **Expected outcome:**
  - While the stack is not empty, the last shown detail stays on screen until the new top's view arrives. Holding the last value or caching the stacked views are both fine.
  - Follow animates as a push and Back as a pop.
  - Back stays handled whenever the stack is not empty.
  - AC-13, AC-24 and AC-25 stay green.

### FX-4 (from ARCH-1) Collect the detail only while it is visible
- **Where:** `today/DetailModel.kt:127` (`SharingStarted.Eagerly`).
- **Problem:** this goes against `conventions.md:47`. With a detail left open in the background, the WatchTask stream and the core's day watcher keep running for the life of the process.
- **Expected outcome:**
  - Use `WhileSubscribed(5_000)` or an equivalent.
  - When the app returns, a task deleted in the meantime still pops the page and shows "This task was deleted"; the stream's first message is the in-band `deleted`.
  - AC-20 and AC-22 stay green.

### FX-5 (from SPEC-2) Log the outcome of the permission prompt
- **Where:** `shell/MainActivity.kt:342` (the `RequestPermission` callback).
- **Problem:** the spec's Observability line "The permission prompt's outcome … logs once at info level (granted or denied)" has no log call behind it.
- **Expected outcome:** one `Log.i` that says granted or denied, with no task data in it.

### FX-6 (from SEC-1) Open notes links through the design's explicit browsable intent
- **Where:** `today/Notes.kt`, the `is Link ->` branch.
- **Problem:** a tap goes through Compose's default `UriHandler`, which sends a plain `ACTION_VIEW` with no `CATEGORY_BROWSABLE`. That contradicts the design's Security section. It may also crash on a mailto link when no app can handle it, because Compose rethrows `ActivityNotFoundException`.
- **Expected outcome:**
  - A link-interaction listener or a custom `UriHandler` re-checks `allowedLink`.
  - It starts `ACTION_VIEW` with `CATEGORY_BROWSABLE` and `FLAG_ACTIVITY_NEW_TASK`, and catches `ActivityNotFoundException`.
  - A device test checks the intent's action and category (espresso-intents).

### FX-7 (checks gate) Confirm the device failures happen on the base branch too
- **Where:** `review/round-2/checks.md`.
- **Problem:** `make android-test-device` exited 2. `CalendarViewsTest.ac9` is fixed in #84. The `ReminderSyncTest` (×3) and `CalendarA11yTest.ac22` failures are said to be unrelated, but nobody has shown them failing on `origin/mobile`.
- **Expected outcome:** run the failing classes on `origin/mobile` (or at c163f38) and record the result.
  - If they fail there too, they stay out of scope and go to a separate PR that fixes the root cause (the user's rule).
  - If they fail only on this branch, treat them as a regression and fix them.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-3 | minor | The pure bridge functions `toggleTaskLine` and `reminderPresets` are called on the main thread | They are small pure calls; take this up if the 100k toggle shows jank |
| PRAC-4 | minor | The link picker shows the previous search's candidates until the new answer | The core still refuses invalid links; it is a one-line fix whenever someone touches the picker |
| UX-ish (combined) | minor | The disabled reminder Set gives no TalkBack reason; a completed subtask has no grace period; two notices when a parent is deleted under its subtask's detail | Polish |
| CONS-1 | minor | `timestampOf` duplicated in `remind/` | The package rule forbids importing it; extract to `core/` if it shows up a third time |
| API-1 | minor | Ambiguous doc comment on `WatchTaskResponse.subtasks` | Wording only; fix it the next time the proto changes |
| UX-1 | minor | The link picker has no empty-results state | Polish |
| UX-2 | minor | "Saved" blinks when notes editing starts | Polish |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Learnings candidates
- **Overlays and notices:** a full-page overlay over a screen that hosts app-wide notices must host those notices itself, or be drawn beneath them. Compose semantics-based test actions ignore occlusion, so whether a notice is visible needs a layering or pixel check.
- **Committing field edits on navigation:** an edit that commits "on focus loss" in Compose must not depend on `onFocusChanged` when its page is removed. Intents carry their target id, and the model flushes uncommitted field edits when the page is left.
- **Stack-keyed UI state:** a model whose UI state is keyed by a stack of ids must not map "stack changed, view not yet arrived" to the closed state. Hold the last value instead.
- **Security bullets:** when a design's Security section names concrete intent flags or categories, build and review trace them to code, the same way Observability lines are traced (from SEC-1).
