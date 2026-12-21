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

import androidx.compose.runtime.Composable

/**
 * The action sheet of [row] (design option A): its title, the seven statuses (a waiting status or
 * Blocked first asks for an optional note), the priority (top-level tasks), and Delete. Choosing
 * closes it; back, a tap outside or a swipe down closes it with nothing written ([onDismiss]).
 */
@Composable
fun TaskSheet(
    row: RowUi,
    onStatus: (Status, String?) -> Unit,
    onPriority: (Priority) -> Unit,
    onDelete: () -> Unit,
    onDismiss: () -> Unit,
) {
}
