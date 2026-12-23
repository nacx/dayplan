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

// Package androiddetails holds the API-level acceptance tests of the Android task detail (see
// README.md): the task view (WatchTask) a detail page reads, and the writes the page makes through
// the planner API (UpdateTask, AddTask with a parent, DropTask inside the parent, LinkTasks,
// UnlinkTasks, SearchLinkCandidates, SetRecurrence, StopRecurrence, SetReminder, ClearReminder),
// driven through the generated client on the real stack wired by the shared harness in
// test/acceptance/harness; plus the bridge's reminder presets and checklist toggle, the phone's
// copies of Go's rules. The page is tested on the device
// (android/app/src/androidTest/.../today/Details*Test.kt) and at the model on the JVM
// (android/app/src/test/.../today/DetailsAcceptanceTest.kt).
package androiddetails
