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
import androidx.compose.ui.Modifier

/** Most characters a title takes (the core's limit). */
const val MAX_TITLE = 1000

/**
 * The "New task" bar docked at the bottom of Today (design option A): a faint plus, the field
 * ([value], capped at [MAX_TITLE]) and a send arrow while it has text. The keyboard's Done, or the
 * arrow, calls [onSubmit]; the field keeps the focus.
 */
@Composable
fun EntryBar(value: String, onValueChange: (String) -> Unit, onSubmit: () -> Unit, modifier: Modifier = Modifier) {
}
