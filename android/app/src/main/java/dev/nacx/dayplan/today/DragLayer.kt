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

import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier

/** A drag in progress: the lifted block's rows, the finger, and the drop point it reads to. */
data class DragUi(
    val taskId: String,
    val block: Set<String>,
    val x: Float,
    val y: Float,
    val drop: Drop?,
    val line: DropLine?,
)

/**
 * The drag overlay over the still list (design option B): the floating copy of the lifted block,
 * the accent insertion line with a dot (indented for a subtask), and the "Subtask of …" chip; it
 * also scrolls the list when the finger nears its top or bottom edge.
 */
@Composable
fun DragLayer(drag: DragUi?, rows: List<RowUi>, listState: LazyListState, modifier: Modifier = Modifier) {
}
