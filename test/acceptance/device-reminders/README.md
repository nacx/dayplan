<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# Reminders across devices: acceptance criteria

Every acceptance criterion of the device-reminders feature and where it is tested. The tests are
in this folder (package `devicereminders_test`, each test marked with a `// AC-n: ...` comment),
driven through the generated client on the real stack. Devices are `harness.Replica`s on settable
clocks with `core.WithReminderCheck(time.Millisecond)`; remote changes enter through
`harness.Exchange` (the core's `ApplyRemote`). The late-reminder hold runs on a replica whose core
is bound to a `harness.FakeSyncer` (`Planner().UseSyncer`): "a sync attempt finishes" is
`Finish()`, with an `Exchange` first when the pass brings news, and the hold has started once
`WaitAttempt` sees its attempt. AC-7, AC-8 and AC-9 also run on real `harness.Desktop`s paired to a
`harness.SyncStack` (the sync client bound as main binds it). "Not delivered" is checked by a
fresh marker reminder being the next delivery, never by a timeout. The sync client's pass
numbering, the core's no-spin wait and the hold's log lines are unit tests
(`internal/adapter/syncclient/attempt_test.go`, `internal/core/reminders_test.go`).

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Consumption syncs and suppresses delivery elsewhere | Given two replicas A and B that both know a task with a reminder at T, When A, watched, consumes it at T and A's changes reach B before B's watcher reaches T, Then B never delivers it, even after its clock passes T, and B lists the task with no reminder. | acceptance: `crossdevice_test.go` (`TestAC1_ConsumptionSyncsAndSuppressesDeliveryElsewhere`) |
| AC-2 | A remote snooze moves the delivery | Given A and B both know a reminder at T, When A sets it to T+10m and the change reaches B before T, Then B delivers nothing at T and delivers it once at T+10m. | acceptance: `crossdevice_test.go` (`TestAC2_RemoteSnoozeMovesTheDelivery`) |
| AC-3 | A remote clear cancels delivery | Given A and B both know a reminder at T, When A clears it and the change reaches B before T, Then B never delivers it. | acceptance: `crossdevice_test.go` (`TestAC3_RemoteClearCancelsDelivery`) |
| AC-4 | A reminder set on another device is delivered locally | Given B is watching reminders, When A sets a reminder at T and the change reaches B before T, Then B delivers it once at T, not late. | acceptance: `crossdevice_test.go` (`TestAC4_ReminderSetElsewhereIsDeliveredLocally`) |
| AC-5 | Both devices deliver at the same moment | Given A and B both know a reminder at T and both watch, with no sync between them, When both clocks reach T, Then each delivers it once. | acceptance: `crossdevice_test.go` (`TestAC5_BothDevicesDeliverAtTheSameMoment`) |
| AC-6 | A fresh reminder on a paired device is delivered at once | Given a paired device watching reminders, with no sync attempt finishing, When a reminder comes due less than 1 minute overdue, Then it is delivered immediately. | acceptance: `hold_test.go` (`TestAC6_FreshReminderOnAPairedDeviceIsDeliveredAtOnce`: at its time and 59 s overdue) |
| AC-7 | A late reminder waits for a sync attempt | Given a paired device with a stored reminder at T and its clock at T+5m when a watcher starts, When no attempt has finished, Then it is not delivered, still stored, and an attempt has started; When an attempt that started after that finishes without news, Then it is delivered once, marked late, and consumed. | acceptance: `hold_test.go` (`TestAC7_LateReminderWaitsForASyncAttempt`, fake), `desktop_test.go` (`TestAC7_LateReminderWaitsForASyncAttemptOnTheDesktop`: a pass after the hold on a client not started yet; a running client starts the pass itself) |
| AC-8 | A late reminder consumed elsewhere is dropped | Given a paired device B holding a late reminder that A already consumed, When B's sync attempt finishes and brings A's consumption, Then B never delivers it. | acceptance: `hold_test.go` (`TestAC8_LateReminderConsumedElsewhereIsDropped`, fake: consumed, cleared, task completed, task deleted on A), `desktop_test.go` (`TestAC8_LateReminderConsumedElsewhereIsDroppedOnTheDesktop`: two desktops on a worker) |
| AC-9 | A failed sync attempt releases the hold | Given a paired device holding a late reminder, When an attempt finishes with an error (offline, worker error or unauthorized), Then it is delivered at once, marked late. | acceptance: `hold_test.go` (`TestAC9_FailedSyncAttemptReleasesTheHold`, fake), `desktop_test.go` (`TestAC9_FailedAttemptOnTheDesktop`: offline `SyncOnce`, a running client in a one-hour backoff, a revoked device); unit: `internal/adapter/syncclient/attempt_test.go` |
| AC-10 | The hold lasts at most 10 seconds | Given a paired device holding a late reminder and no attempt finishing, When its clock advances 10 s past the moment it was held, Then it is delivered, marked late, and not before. | acceptance: `hold_test.go` (`TestAC10_HoldLastsAtMostTenSeconds`: a fresh marker 9 s in comes first, the late one at 10 s) |
| AC-11 | An attempt that started before the hold doesn't release it | Given a paired device with an attempt in progress, When a late reminder is held and that earlier attempt finishes, Then it stays held until a later attempt finishes or 10 s pass. | acceptance: `hold_test.go` (`TestAC11_EarlierAttemptDoesNotReleaseTheHold`: the earlier pass's unrelated pull applied, still held, released by the hold's own attempt); unit: `internal/adapter/syncclient/attempt_test.go` (a pass in flight at `Attempt` doesn't release) |
| AC-12 | A reminder late after sleep or wake is held too | Given a paired device that already completed attempts since launch, When its clock jumps so a stored reminder is ≥ 1 minute overdue, Then it is held as in AC-7. | acceptance: `hold_test.go` (`TestAC12_LateAfterSleepIsHeldToo`) |
| AC-13 | A fresh reminder isn't blocked by a hold | Given a paired device holding a late reminder, When another reminder comes due fresh, Then it is delivered at once and the late one stays held. | acceptance: `hold_test.go` (`TestAC13_FreshReminderIsNotBlockedByAHold`) |
| AC-14 | A reminder moved later during a hold waits for its new time | Given a paired device holding a late reminder, When the attempt brings a change moving it to a future instant, Then nothing is delivered now, and it is delivered once at the new instant. | acceptance: `hold_test.go` (`TestAC14_ReminderMovedLaterDuringAHoldWaitsForItsNewTime`) |
| AC-15 | Unpaired devices don't hold | Given an unpaired device with a reminder 5 minutes overdue, When a watcher starts, Then it is delivered at once, marked late. | acceptance: `hold_test.go` (`TestAC15_UnpairedDevicesDoNotHold`: a sync client reporting unpaired, and none bound) |
| AC-16 | A held reminder survives the watcher leaving | Given a paired device holding a late reminder, When every watcher disconnects and a new one connects later, Then the reminder is still stored and goes through the hold again before it is delivered. | acceptance: `hold_test.go` (`TestAC16_HeldReminderSurvivesTheWatcherLeaving`; the leaving watcher is on the core port, so the test knows when the core dropped it) |
| AC-17 | `WatchNextReminder` reports the earliest active reminder first | Given reminders at T1 < T2 on live, open tasks and one at T0 < T1 on a done task, When a client calls `WatchNextReminder`, Then the first message carries T1. | acceptance: `next_test.go` (`TestAC17_NextReminderReportsTheEarliestActiveReminder`, also an earlier one on a deleted task) |
| AC-18 | `WatchNextReminder` reports none | Given no active reminder, When a client calls `WatchNextReminder`, Then the first message carries no instant. | acceptance: `next_test.go` (`TestAC18_NextReminderReportsNone`: none at all, only a done task's) |
| AC-19 | `WatchNextReminder` follows local changes | Given a watcher, When a reminder is set earlier, the earliest is cleared, its task completed, the completion undone, or the earliest consumed, Then a message with the new value follows each change. | acceptance: `next_test.go` (`TestAC19_NextReminderFollowsLocalChanges`) |
| AC-20 | `WatchNextReminder` follows remote changes | Given a watcher on B, When a change from A sets, moves, clears or consumes the earliest reminder and is applied on B, Then B's stream sends the new value. | acceptance: `next_test.go` (`TestAC20_NextReminderFollowsRemoteChanges`) |
| AC-21 | `WatchNextReminder` is a latest-value stream | Given a watcher that doesn't read while the value changes several times, When it reads again, Then it gets the latest value and the stream is not aborted; When a change leaves the value the same, Then no message is sent. | acceptance: `next_test.go` (`TestAC21_NextReminderIsALatestValueStream`: 200 changes unread; over the API the values read are distinct, in order, ending at the latest; on the core port exactly the latest); unit: `internal/core/next_test.go` |
| AC-22 | `WatchNextReminder` works without a reminder watcher | Given nobody watches `WatchReminders` and an active reminder at T is overdue, When a client calls `WatchNextReminder`, Then it carries T, in the past. | acceptance: `next_test.go` (`TestAC22_NextReminderWorksWithoutAReminderWatcher`) |
