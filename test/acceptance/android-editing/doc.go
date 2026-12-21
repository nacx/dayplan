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

// Package androidediting holds the API-level acceptance tests of Android editing (see README.md):
// the core's guarded undo (UndoRequest.step_revision, Planner.UndoAt) that lets the phone's delete
// snackbar undo exactly that delete and nothing else (AC-12, AC-13), driven through the generated
// client on the real stack (harness.Replica). The screen's behaviour is tested in JVM tests
// (android/app/src/test/.../today/EditingAcceptanceTest.kt) and on the device
// (android/app/src/androidTest/.../today/Editing*.kt, .../sync/EditSyncTest.kt).
package androidediting
