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
package dev.nacx.dayplan.core

/**
 * What runs around the background sync job's pass. The job (sync/) calls it without knowing who
 * listens; the app composes the reminders' hook, which withdraws finished tasks' notifications
 * during the pass and re-arms the reminder alarm after it (docs/adr/0042-android-reminder-delivery.md).
 */
interface BackgroundHooks {
    /** Runs [pass] on the open core [ready], with whatever must happen around it. */
    suspend fun aroundSync(ready: CoreState.Ready, pass: suspend () -> Unit)
}

/** No hooks: just the pass. */
object NoHooks : BackgroundHooks {
    override suspend fun aroundSync(ready: CoreState.Ready, pass: suspend () -> Unit) = pass()
}
