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

import dev.nacx.dayplan.proto.dayplan.v1.DayTask
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import java.time.LocalDate

/**
 * Where the detail sends its edits (ADR 0045): Today's one send path, so the list and the detail
 * share one [Pending], one writer, one delete Undo offer and one notice.
 */
interface EditSink {
    /**
     * Makes edit [e]: shown at once, sent in order ([send] returns the answer's revision), dropped
     * with a "Couldn't save" notice when it fails; any edit ends a delete's Undo offer (ADR 0041).
     * Returns its token, or null when the core isn't open.
     */
    fun edit(e: Edit, send: suspend (PlannerServiceClientInterface) -> Long): Long?

    /** Deletes [snapshot] (at [index] among its siblings in the view of [day]) with the Undo offer. */
    fun delete(snapshot: DayTask, index: Int, day: LocalDate)

    /** Shows [notice] in the snackbar. */
    fun notify(notice: Notice)
}
