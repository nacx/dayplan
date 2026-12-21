# Review summary: android-alarms

Mode: **lean** (combined reviewer + risk-triggered specialists), 2 rounds of at most 5.

## Round 1 (range a973567..676e808, 75 files, large) — FIX
| Reviewer | Blocking | Major | Minor |
|----------|---------:|------:|------:|
| combined | 1 (SPEC-1) | 1 (TEST-1) | 6 (CONS-1, CONS-2, PRAC-1..4) |
| security | 0 | 0 | 1 (SEC-1) |
| ux | 0 | 0 | 3 (UX-1..3) |

Fixed: SPEC-1 → FX-1 (boot/update/exact-access re-arm logs its trigger, new AC-16 test); TEST-1 → FX-2 (ReminderSyncTest setup pull retries one timed-out pass). Fix commit e483b75. Deferred: SEC-1, CONS-1, CONS-2/UX-3, PRAC-1..4, UX-1, UX-2, TodayA11yTest.ac20 (pre-existing). Rejected: none.

## Round 2 (range 676e808..6724c6d, 4 files, small) — DONE
| Reviewer | Blocking | Major | Minor |
|----------|---------:|------:|------:|
| combined | 0 | 0 | 3 (TEST-1, TEST-2, CONS-1) |
| security | 0 | 0 | 0 |

Fixed: none needed. Deferred: the 3 minors. Test-only fixture fixes during the round: 6724c6d (phoneOff settle), 565d7ff (AccessTest Back loop).

## Deferred items
| ID | Severity | Title |
|----|----------|-------|
| SEC-1 | minor | Exported RearmReceiver accepts no-action explicit broadcasts from any app (only re-arms; wakes the process) |
| CONS-1 (r1) | minor | Re-arm/log and syncNow/error try-catch blocks repeated across files |
| CONS-2 / UX-3 | minor | Orphaned KDoc for `take()` in MainActivity |
| PRAC-1 | minor | ReminderNoteCard destructures a List<Any> and casts back |
| PRAC-2 | minor | PendingIntent request codes from String.hashCode() (task ID not in intent data) |
| PRAC-3 | minor | "withdrawn" logged for every finished task, notification or not |
| PRAC-4 | minor | setNoteDismissed read-modify-write not serialized |
| UX-1 | minor | "Was due" text hardcoded in Kotlin, not a string resource |
| UX-2 | minor | Reveal gives TalkBack users no announcement |
| TEST-1 (r2) | minor | Vacuous "no title" assertion in ac16_theSystemReArmIsLogged |
| TEST-2 (r2) | minor | phoneOff fixed sleep; pull retry can push ac1_ac7 setup past its minute |
| CONS-1 (r2) | minor | Stale KDoc above phoneOff (test) |
| TodayA11yTest.ac20 | – | Pre-existing android-today time bomb (fixed 14:30 reminder) |

## Final checks (head 565d7ff)
make lint 0 · make check 0 · make test 0 · make breaking (origin/mobile) 0 · JVM unit (all) 0 · full make android-test-device at 6724c6d: 101/103 (TodayA11yTest.ac20 pre-existing; AccessTest.ac12 fixture flake fixed in 565d7ff, AccessTest 3/3 ×2).

Human checks still pending: Nord 4 (idle/locked: on time, snooze, tap), Android 12 inexact path (AC-13), a real reboot/app update (AC-5), a dead process at the alarm (AC-1).
