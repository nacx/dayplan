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

/**
 * Colors outside Material's scheme, from tokens.css: the done check (--done-check), the priority
 * dots (--priority-low/med/high), the link glyphs (--link-blocked/--link-linked), the reminder and
 * tag chips (--chip), faint glyphs (--text-faint), and the sync tones (--sync-ok, --error-bg).
 */
data class DayplanColors(
    val doneCheck: Color,
    val priorityLow: Color,
    val priorityMedium: Color,
    val priorityHigh: Color,
    val linkBlocked: Color,
    val linkLinked: Color,
    val chip: Color,
    val faint: Color,
    /** The synced tone (--sync-ok). */
    val syncOk: Color,
    /** The in-place confirm's background (--error-bg). */
    val errorBg: Color,
    /** A row swiped right for Done: its layer, and the icon and label on it (phone only; ≥ 4.5:1 in both themes). */
    val swipeDone: Color = syncOk,
    val onSwipeDone: Color = Color.White,
    /** The Week heading's "Today" pill behind onPrimary text (≥ 4.5:1 in both themes). */
    val pillFill: Color = doneCheck,
)

/** The light extra colors (tokens.css `:root`). */
val LightExtras = DayplanColors(
    doneCheck = Color(0xFFC55E3C),
    priorityLow = Color(0xFFA1A1AA),
    priorityMedium = Color(0xFFD99A0B),
    priorityHigh = Color(0xFFD33A2C),
    linkBlocked = Color(0xFFE11D48),
    linkLinked = Color(0xFFD9480F),
    chip = Color(0x0D000000),
    faint = Color(0xFFA1A1AA),
    syncOk = Color(0xFF3F8F5A),
    errorBg = Color(0x14C4322B),
    // --sync-ok darkened so white text reads at 5.05:1 (white on --sync-ok is 3.97:1).
    swipeDone = Color(0xFF2E7D4F),
    onSwipeDone = Color(0xFFFFFFFF),
    // A deeper accent so white text reads at 5.2:1 (white on primary is 3.47:1).
    pillFill = Color(0xFFC2410C),
)

/** The dark extra colors (tokens.css `[data-theme="dark"]`). */
val DarkExtras = DayplanColors(
    doneCheck = Color(0xFFD68061),
    priorityLow = Color(0xFF6B6B73),
    priorityMedium = Color(0xFFF2B33D),
    priorityHigh = Color(0xFFFF6B5E),
    linkBlocked = Color(0xFFFB7185),
    linkLinked = Color(0xFFFD8C4E),
    chip = Color(0x12FFFFFF),
    faint = Color(0xFF55555C),
    syncOk = Color(0xFF6CC08B),
    errorBg = Color(0x1FFF6B61),
    // Dark text on --sync-ok: 8.37:1.
    swipeDone = Color(0xFF6CC08B),
    onSwipeDone = Color(0xFF141416),
    // The dark primary (dark onPrimary on it: 7.1:1).
    pillFill = Color(0xFFFF7A45),
)
