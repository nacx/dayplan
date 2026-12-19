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

// Package devicereminders holds the acceptance tests of reminders across devices (see
// README.md): consumption as a synced write that suppresses delivery on other replicas, remote
// snooze, clear and set, the late-reminder hold on paired devices (with harness.FakeSyncer, and
// with real Desktops on a SyncStack), and the WatchNextReminder latest-value stream, driven
// through the generated client on the real stack wired by the shared harness in
// test/acceptance/harness. Remote changes enter through the core's ApplyRemote
// (harness.Exchange) or a real sync pass.
package devicereminders
