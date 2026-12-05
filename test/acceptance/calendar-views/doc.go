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

// Package calendarviews holds the API-level acceptance tests of the calendar-views feature (the
// API side of AC-17 and AC-18, see README.md): moves to another day, onto an empty day and after a
// day's last task, driven through the generated client only on the real stack wired by the shared
// harness in test/acceptance/harness. AC-24 is a core unit test, since the API can't create
// subtasks yet; every other AC drives the real UI in test/e2e/calendar-*.spec.ts.
package calendarviews
