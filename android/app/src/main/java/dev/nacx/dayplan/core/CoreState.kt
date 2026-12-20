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

import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.SyncControlServiceClientInterface

/** Where the process's one core is in its life (docs/adr/0028-android-shell.md: one core per process). */
sealed interface CoreState {
    /** Opening, off the main thread. */
    data object Starting : CoreState

    /** Open: the generated clients over the bridge, and the core's handle. */
    data class Ready(
        val planner: PlannerServiceClientInterface,
        val sync: SyncControlServiceClientInterface,
        val handle: CoreHandle,
    ) : CoreState

    /** The core couldn't open; [reason] is the error's message. */
    data class Failed(val reason: String) : CoreState
}
