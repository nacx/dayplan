# Round 1 verdict: FIX
Every spec behavior traces through the code, and none of the specialists' findings are blocking or major. Two items stay open: the boot/update re-arm has no log line of its own, so AC-16 is only partly met; and the feature's own `ReminderSyncTest` failed in the full device run, so the checks are not green. Both are small, local fixes. Everything else is minor and deferred.

## Fix brief
### FX-1 (from SPEC-1) Log the re-arm on boot and app update
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/remind/RearmReceiver.kt:26`, and the AC-16 log test in `android/app/src/test/java/dev/nacx/dayplan/remind/AlarmsAcceptanceTest.kt` (`ac16_logsWithoutTitles`).
- **Problem:** the spec's Observability section lists "re-arm on boot/update", and AC-16 needs a debug line for each listed event. Today a successful boot or update re-arm only writes `Rearm`'s generic "reminder wake-up armed at …" or "cancelled" line. The follower, the sync hook, a wake-up and resume all write the same text, so logcat can't tell a boot re-arm apart. The receiver's label is used only in the "core not ready" warning (`Receivers.kt:41`).
- **Expected outcome:** each `RearmReceiver` run writes a debug line naming its trigger (boot, package replaced, exact-alarm access changed), with no task titles. The AC-16 test exercises this path and checks that the line is written and contains no title.

### FX-2 (from TEST-1, checks gate) Get `ReminderSyncTest` green within a full device run
- **Where:** `android/app/src/androidTest/java/dev/nacx/dayplan/sync/ReminderSyncTest.kt:111`, the fixture `pull()`, which makes one `syncNow(15_000)` call.
- **Problem:** in the full `make android-test-device` run (exit 2), `ac7c_aHangingHubStillShowsTheLateReminderWithinTenSeconds` and `ac1_ac7_lateRemindersWaitForOneSyncOnAPairedPhone` failed with "sync pass timed out" in that fixture pull. Run alone, the class passes 6/6. These are this feature's own tests, so the suite is not green.
- **Expected outcome:**
  - The fixture sync tolerates one slow pass, for example by retrying once or by waiting on the peer's observed state.
  - No product assertion is loosened: the ≤ 10/11 s bounds stay as they are.
  - `checks.md` records a full `make android-test-device` run in which `ReminderSyncTest` passes. The only failure left in that run may be the pre-existing `TodayA11yTest.ac20` (see Deferred).

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| checks: `TodayA11yTest.ac20` | – | Pre-existing time bomb from android-today (fails after 14:30 local) | Not in this feature's files and already tracked in #75. Fixing it here would be scope creep. |
| SEC-1 (+ combined in-passing note) | minor | The exported `RearmReceiver` accepts no-action explicit broadcasts from any app | Impact is limited to waking the process and re-arming from the core: no consumption, posting or snooze is possible. Cheap to fold into FX-1, since it's the same file. |
| CONS-1 | minor | Re-arm/log and syncNow/error try-catch blocks copied across files | Small blocks; consolidating them is polish. |
| CONS-2, UX-3 | minor | Orphaned KDoc for `take()` in `MainActivity` | Cosmetic. |
| PRAC-1 | minor | `ReminderNoteCard` destructures a `List<Any>` and casts the values back | Correct as written; a type-safety refactor. |
| PRAC-2 | minor | PendingIntent request codes come from `String.hashCode()` | A collision is about 2^-32 per pair. Putting the task ID in the intent's data would remove it entirely. |
| PRAC-3 | minor | "withdrawn" is logged for every completed or deleted task, notification or not | Debug-log noise only. |
| PRAC-4 | minor | `setNoteDismissed` read-modify-write isn't serialized | Needs a rare concurrent dismiss and clear; the effect is cosmetic (a note reappears or stays hidden). |
| UX-1 | minor | "Was due" text is hardcoded in Kotlin | The app is English-only today; move it to resources when localization comes. |
| UX-2 | minor | The reveal gives TalkBack users no cue | The spec doesn't ask for an announcement; worth an accessibility pass later. |

## Rejected
| ID | Reason |
|---|---|
| – | None. Every specialist finding held up against the code; all of them are minor. |

## Learnings candidates
- **Observability tracing:** each event a spec lists needs a log line whose text names that event. A shared downstream line (here `Rearm`'s "armed") doesn't count for an event whose distinguishing context lives in the caller. This extends "Observability lines are traced like ACs".
- **Android PendingIntents:** when an intent carries an entity ID, put the ID in the intent's data so `Intent.filterEquals` separates them. Don't rely on `String.hashCode()` request codes plus extras.
- **Android exported receivers:** a receiver exported only for protected system broadcasts should reject any other action, null included. Tests should send a listed action or call the logic directly rather than open a null-action path.
- **Device-test fixtures:** a fixture that syncs against the peer should tolerate one slow pass. Long full-suite runs time out single 15 s passes that pass alone.
