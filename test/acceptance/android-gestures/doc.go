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

// Package androidgestures holds the API-level acceptance tests of Android gestures (see
// README.md): the day views of any day (WatchDay with a day) and the drop of a task in a day view
// (DropTask), driven through the generated client on the real stack wired by the shared harness in
// test/acceptance/harness. The screen's gestures are tested on the device
// (android/app/src/androidTest/.../today/Gestures*Test.kt) and at the view model on the JVM
// (android/app/src/test/.../today/GesturesAcceptanceTest.kt).
package androidgestures
