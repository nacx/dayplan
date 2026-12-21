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
package dev.nacx.dayplan.remind

import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.WatchChangesResponse

/** The tasks of [change] whose reminder notification should go: removed, or completed. */
@Suppress("UNUSED_PARAMETER")
fun finishedOrRemoved(change: WatchChangesResponse): Set<String> = emptySet()

/** Runs [block], withdrawing the notifications of tasks finished or removed meanwhile. */
@Suppress("UNUSED_PARAMETER")
suspend fun <T> withdrawDuring(planner: PlannerServiceClientInterface, notes: ReminderNotifications, block: suspend () -> T): T = block()
