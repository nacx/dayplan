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


package dev.nacx.dayplan.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.staticCompositionLocalOf

/** dayplan's colors outside Material's scheme; see [DayplanColors]. */
val LocalDayplanColors = staticCompositionLocalOf { LightExtras }

/**
 * Material 3 with dayplan's colors (ui/src/styles/tokens.css), following the system's dark setting.
 * No dynamic color: the app looks like dayplan on the Mac, not like the wallpaper.
 */
@Composable
fun DayplanTheme(dark: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit) {
    CompositionLocalProvider(LocalDayplanColors provides if (dark) DarkExtras else LightExtras) {
        MaterialTheme(colorScheme = if (dark) DarkColors else LightColors, content = content)
    }
}

/** The current theme's extra colors. */
val MaterialTheme.extras: DayplanColors
    @Composable @ReadOnlyComposable
    get() = LocalDayplanColors.current
