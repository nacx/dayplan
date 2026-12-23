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

import dev.nacx.dayplan.R

/**
 * Whether every full priority label fits its cell (android-ui-tweaks P-C): [widths] are the four
 * full labels' measured widths and [cellPx] a cell's content width, both in px. When one doesn't fit,
 * the scale shows the short forms ([priorityShort]), so a label never wraps or gets cut.
 */
internal fun labelsFit(widths: List<Float>, cellPx: Float): Boolean = widths.all { it <= cellPx }

/** The short label of [p]: the full name ([priorityName]) except Medium, which shortens to "Med". */
internal fun priorityShort(p: Priority): Int = if (p == Priority.MEDIUM) R.string.sheet_priority_medium_short else priorityName(p)
