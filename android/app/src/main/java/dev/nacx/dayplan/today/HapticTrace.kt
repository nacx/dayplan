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

import androidx.compose.ui.hapticfeedback.HapticFeedback
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import java.util.Collections

/**
 * The list's vibrations, through one call so a test can see them (android-polish AC-12, like
 * EditTiming): records each [HapticFeedbackType] when [enabled]; off otherwise, at the cost of a
 * volatile read per vibration.
 */
object HapticTrace {
    @Volatile var enabled = false

    /** The vibrations performed while enabled, oldest first. */
    val events: MutableList<HapticFeedbackType> = Collections.synchronizedList(mutableListOf())

    fun perform(haptic: HapticFeedback, type: HapticFeedbackType) {
        if (enabled) events += type
        haptic.performHapticFeedback(type)
    }
}
