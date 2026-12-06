// Copyright 2026 Ignasi Barrera
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package reminders holds the API-level acceptance tests of the reminders feature (see
// README.md): setting, replacing and clearing a task's reminder, its undo and redo, how task
// commands keep, cancel and restore it, and its delivery through WatchReminders (at its time,
// missed while quit or asleep, across restarts), driven through the generated client only on the
// real stack wired by the shared harness in test/acceptance/harness. The notification itself,
// the picker, the row glyph and the click-through are unit, e2e and real-app checks.
package reminders
