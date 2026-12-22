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

// Package androidcalendar holds the API-level acceptance tests of the Android calendar (see
// README.md): the period views of the week agenda and the month grid (WatchDays, WatchDayCounts)
// and the drops into another day (DropTask with a day other than the task's, or with no row and
// no parent: the end of a day), driven through the generated client on the real stack wired by
// the shared harness in test/acceptance/harness. The screen is tested on the device
// (android/app/src/androidTest/.../today/Calendar*Test.kt) and at the view model on the JVM
// (android/app/src/test/.../today/CalendarAcceptanceTest.kt).
package androidcalendar
