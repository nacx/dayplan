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
package dev.nacx.dayplan.today

import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse
import java.time.Instant
import java.time.ZoneId

/**
 * The rows of [view]: top-level tasks in the core's order, each followed by its subtasks unless
 * it is collapsed ([overrides] wins over the stored collapse), completed ones only when
 * [showCompleted]. Presentation only: every rule comes from the view (ADR 0028).
 */
@Suppress("UNUSED_PARAMETER") // contract stub
fun rows(
    view: WatchDayResponse,
    showCompleted: Boolean,
    overrides: Map<String, Boolean>,
    now: Instant,
    zone: ZoneId,
): List<RowUi> = throw NotImplementedError("rows")
