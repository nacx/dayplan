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

# Dock badge: acceptance criteria

Every acceptance criterion of the dock-badge feature and where it is tested. AC-1..AC-4 are
API-level tests in this folder (package `dockbadge_test`, one test per AC, each marked with a
`// AC-n: ...` comment). AC-5 has no API path (no command can snooze a task yet), so it is a
core unit test. AC-6..AC-9 are app-shell behaviour (Dock badge, window lifetime) that can't run
under `go test`: they are checked manually on the installed app, with the badge wiring of AC-6
also unit-tested.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Count of pending tasks | Given tasks planned for today and earlier days, some top-level and some subtasks, in phases Todo, Doing and Done, and a task planned for tomorrow, When a consumer reads the pending count through the API, Then it equals the number of top-level, not-Done tasks planned for today or earlier. | `test/acceptance/dock-badge/pending_test.go` (`TestAC1_CountOfPendingTasks`); subtasks (not creatable through the API yet) in `internal/domain/task_test.go` (`Task.Pending` table test) |
| AC-2 | Count with nothing pending | Given no tasks, or only Done tasks, subtasks and future tasks, When a consumer reads the pending count, Then it is 0. | `test/acceptance/dock-badge/pending_test.go` (`TestAC2_CountWithNothingPending`) |
| AC-3 | Notified on every change | Given a consumer watching the pending count, When a task is added, completed, uncompleted or deleted, and when such a change is undone and redone, Then the consumer receives the new count after each change, equal to a fresh read. | `test/acceptance/dock-badge/pending_test.go` (`TestAC3_NotifiedOnEveryChange`) |
| AC-4 | Notified at midnight | Given a consumer watching the pending count and a task planned for tomorrow, When the local day rolls over to tomorrow with no command, Then the consumer receives the new count, which now includes that task. | `test/acceptance/dock-badge/pending_test.go` (`TestAC4_NotifiedAtMidnight`) |
| AC-5 | Snoozed tasks are not counted | Given an unfinished top-level task for today whose `snoozed_until` is a later day, When the pending count is computed, Then it is not counted; and it is counted again once today reaches its `snoozed_until` day. | core unit: `internal/core/pending_test.go` (`PendingCount` over a `memStore` with a snoozed task) and `internal/domain/task_test.go` |
| AC-6 | Dock badge shows the count | Given the app is running, When the pending count is N > 0, the Dock icon shows the badge "N" (exact number); when it is 0, no badge; And the badge follows every change, including at midnight. | unit: `internal/adapter/dockbadge/dockbadge_test.go` (`Label`, `Run`); manual, installed app (checklist below) |
| AC-7 | Close hides the window and keeps the app running | Given the window is visible, When the user clicks the close button or presses Cmd+W, Then the window hides, the app keeps running, and the Dock badge keeps updating. | manual, installed app (checklist below) |
| AC-8 | Dock click reopens the window as it was | Given the window was hidden by closing it, When the user clicks the Dock icon, Then the window shows and becomes active, on the same day, with the same selection, show-completed setting and undo history. | manual, installed app (checklist below) |
| AC-9 | Only Cmd+Q quits | Given the app is running with the window visible or hidden, When the user presses Cmd+Q or chooses Quit in the app menu, Then the app exits completely (no process, no Dock icon), and the next launch starts normally with the correct badge. | manual, installed app (checklist below) |

## Manual checklist (installed app)

Run `make install`, launch the installed app, and check:

- [ ] AC-6: the badge shows the exact pending count (no badge at 0), and updates on add,
      complete, delete, undo and redo.
- [ ] AC-6/AC-7: with the window hidden, a change made by another API consumer, or the day
      rolling over, updates the badge.
- [ ] AC-7: the red close button and Cmd+W hide the window; the app stays in the Dock and in
      the Cmd+Tab switcher.
- [ ] AC-7: closing the window within the first moments after launch keeps it hidden (the
      startup show fallback doesn't reopen it).
- [ ] AC-8: a Dock click shows and activates the window on the same day, with the same
      selection, show-completed setting and undo history; on today's list, a midnight passed
      while hidden moves it to the new today.
- [ ] AC-9: Cmd+Q and app menu → Quit, with the window shown and hidden, leave no process and
      no Dock icon; the next launch shows the right badge.
