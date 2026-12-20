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

import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.ui.graphics.Color

// dayplan's colors, mapped by hand from the desktop's tokens (ui/src/styles/tokens.css: `:root` for
// light, `[data-theme="dark"]` for dark). Keep them in step when the tokens change.
//
//   --accent → primary · --bg → background · --surface → surface · --text → onBackground/onSurface
//   --text-muted → onSurfaceVariant · --text-faint → outline · --separator → outlineVariant
//   --error → error

/** The light scheme (tokens.css `:root`). */
val LightColors = lightColorScheme(
    primary = Color(0xFFF2541B),
    onPrimary = Color(0xFFFFFFFF),
    background = Color(0xFFF4F4F5),
    onBackground = Color(0xFF18181B),
    surface = Color(0xFFFFFFFF),
    onSurface = Color(0xFF18181B),
    surfaceVariant = Color(0xFFFAFAFA),
    onSurfaceVariant = Color(0xFF71717A),
    outline = Color(0xFFA1A1AA),
    outlineVariant = Color(0xFFEBEBEB),
    error = Color(0xFFC4322B),
    onError = Color(0xFFFFFFFF),
)

/** The dark scheme (tokens.css `[data-theme="dark"]`). */
val DarkColors = darkColorScheme(
    primary = Color(0xFFFF7A45),
    onPrimary = Color(0xFF141416),
    background = Color(0xFF141416),
    onBackground = Color(0xFFF4F4F5),
    surface = Color(0xFF202024),
    onSurface = Color(0xFFF4F4F5),
    surfaceVariant = Color(0xFF1B1B1E),
    onSurfaceVariant = Color(0xFF8B8B94),
    outline = Color(0xFF55555C),
    outlineVariant = Color(0xFF323235),
    error = Color(0xFFFF6B61),
    onError = Color(0xFF141416),
)
