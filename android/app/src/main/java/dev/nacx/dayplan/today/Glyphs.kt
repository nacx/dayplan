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

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.addPathNodes
import androidx.compose.ui.unit.dp

// The desktop's row glyphs (ui/src/lib/components/TaskRow.svelte, StatusGlyph.svelte): 14×14
// strokes in the current color, drawn as vectors so the two apps read alike.

/** A circle as SVG path data (Compose vectors have no circle element). */
private fun circle(cx: Float, cy: Float, r: Float) = "M${cx - r},${cy}a$r,$r 0 1,0 ${2 * r},0a$r,$r 0 1,0 ${-2 * r},0"

private fun glyph(name: String, vararg paths: String, stroke: Float = 1.5f, viewport: Float = 14f): ImageVector =
    ImageVector.Builder(name = name, defaultWidth = 14.dp, defaultHeight = 14.dp, viewportWidth = viewport, viewportHeight = viewport)
        .apply {
            for (d in paths) {
                addPath(
                    pathData = addPathNodes(d),
                    stroke = SolidColor(Color.Black),
                    strokeLineWidth = stroke,
                    strokeLineCap = StrokeCap.Round,
                    strokeLineJoin = StrokeJoin.Round,
                )
            }
        }
        .build()

/** The row glyphs. */
object Glyphs {
    val Tick = glyph("tick", "M3.5 7.2 6 9.5l4.5-5", stroke = 2f)
    val Feedback = glyph("feedback", "M2.5 3.5h9v6h-5l-2.5 2v-2h-1.5z", stroke = 1.6f)
    val Review = glyph(
        "review",
        "M1.5 7s2-3.5 5.5-3.5S12.5 7 12.5 7 10.5 10.5 7 10.5 1.5 7 1.5 7z",
        circle(7f, 7f, 1.4f),
        stroke = 1.6f,
    )
    val FollowUp = glyph("followup", "M5 3.5 2.5 6 5 8.5", "M2.5 6H9a2.5 2.5 0 0 1 0 5H7", stroke = 1.6f)
    val Blocked = glyph("blocked", circle(7f, 7f, 4.75f), "M3.65 10.35l6.7-6.7")
    val Linked = glyph("linked", circle(3f, 10.5f, 1.5f), circle(11f, 10.5f, 1.5f), "M3 9a4 4 0 0 1 8 0")
    val Notes = glyph("notes", "M3 4.5h8M3 7h8M3 9.5h5")
    val Carried = glyph("carried", "M3 3.5v3.5h7.5M8 4.5 10.5 7 8 9.5")
    val Chevron = glyph("chevron", "M5 3.5 8.5 7 5 10.5")

    /** The filter button's funnel (unified-filters). */
    val Filter = glyph("filter", "M2.3 3h9.4L8.2 7.1v3.4L5.8 11.8V7.1z")

    /** The ▾ after the header's date: it unfolds the month grid (android-calendar). */
    val Caret = glyph("caret", "M4 5.5 7 8.5l3-3")

    // android-polish (design-chosen.html): Today, a calendar with a dot.
    private const val PAGE = "M3 3.2h8a1 1 0 0 1 1 1v7a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1v-7a1 1 0 0 1 1-1zM2 6h10M5 1.8v2.4M9 1.8v2.4"
    val Today = glyph("today", PAGE, circle(7f, 9.2f, 0.7f), stroke = 1.5f)
    val BellOff = glyph("bell-off", "M3.6 9.6V6.6a3.4 3.4 0 0 1 5.6-2.6M10.4 6.6v3l1 1.1H4.6", "M5.9 12a1.2 1.2 0 0 0 2.2 0", "M2 2l10 10")
    val Clock = glyph("clock", circle(7f, 7f, 5f), "M7 4.5V7l1.8 1.3")
    val Bell = glyph("bell", "M3.6 9.6V6.6a3.4 3.4 0 0 1 6.8 0v3l1 1.1H2.6z", "M5.9 12a1.2 1.2 0 0 0 2.2 0")

    /** The Mac's sync glyph (SyncMenu.svelte): two arcs with arrowheads, on its 16 grid. */
    val Sync = glyph(
        "sync",
        "M2.8 6.2A5.4 5.4 0 0 1 12.6 4.6",
        "M12.9 2.2v2.6h-2.6",
        "M13.2 9.8A5.4 5.4 0 0 1 3.4 11.4",
        "M3.1 13.8v-2.6h2.6",
        viewport = 16f,
    )

    /** Close and clear: a cross (14 grid, mobile-search). */
    val Close = glyph("close", "M3.5 3.5l7 7M10.5 3.5l-7 7", stroke = 1.6f)

    /** Search: a magnifier (16 grid, mobile-search). */
    val Search = glyph("search", circle(7f, 7f, 4.6f), "M10.4 10.4 13.6 13.6", stroke = 1.6f, viewport = 16f)

    /** Scan: a QR code's finder squares (16 grid). */
    val Qr = glyph(
        "qr",
        "M3.1 2.5h2.8a.6.6 0 0 1 .6.6v2.8a.6.6 0 0 1-.6.6H3.1a.6.6 0 0 1-.6-.6V3.1a.6.6 0 0 1 .6-.6z",
        "M10.1 2.5h2.8a.6.6 0 0 1 .6.6v2.8a.6.6 0 0 1-.6.6h-2.8a.6.6 0 0 1-.6-.6V3.1a.6.6 0 0 1 .6-.6z",
        "M3.1 9.5h2.8a.6.6 0 0 1 .6.6v2.8a.6.6 0 0 1-.6.6H3.1a.6.6 0 0 1-.6-.6v-2.8a.6.6 0 0 1 .6-.6z",
        "M9.5 9.5h1.5v1.5M13.5 9.5v1M9.5 13.5h4v-1.5",
        viewport = 16f,
    )

    /** Paste link: the Mac's join glyph (16 grid). */
    val Link = glyph(
        "link",
        "M6.6 9.4 9.4 6.6",
        "M7.3 4.3 8.6 3a2.6 2.6 0 0 1 3.7 3.7l-1.3 1.3",
        "M8.7 11.7 7.4 13a2.6 2.6 0 0 1-3.7-3.7L5 8",
        viewport = 16f,
    )

    /** Unpair: a broken link (16 grid). */
    val Unlink = glyph(
        "unlink",
        "M7.3 4.3 8.6 3a2.6 2.6 0 0 1 3.7 3.7l-1.3 1.3",
        "M8.7 11.7 7.4 13a2.6 2.6 0 0 1-3.7-3.7L5 8",
        "M2.5 2.5l2 2M13.5 13.5l-2-2",
        viewport = 16f,
    )

    /** Back (16 grid). */
    val Back = glyph("back", "M10 3.5 5.5 8l4.5 4.5", viewport = 16f)

    /** Delete: a bin (the prototype's, 14 grid). */
    val Trash = glyph("trash", "M2.5 4h9M5.5 4V2.8h3V4M3.8 4l.6 7.6h5.2l.6-7.6")

    /** Reopen (back to To do): a turning arrow (14 grid). */
    val Reopen = glyph("reopen", "M3 7a4 4 0 1 0 1.2-2.85", "M3.6 2.2v2.6h2.6", stroke = 1.6f)

    /** Rename (the detail's subtasks): a pencil (14 grid). */
    val Pencil = glyph("pencil", "M9.4 2.6l2 2L5 11H3V9z", "M8 4l2 2")

    /** The entry bar's plus (14 grid). */
    val Plus = glyph("plus", "M7 2.5v9M2.5 7h9")

    /** The entry bar's send arrow (14 grid). */
    val Send = glyph("send", "M7 11.5v-9M3 6.5l4-4 4 4", stroke = 1.8f)

    /** A navigation row's chevron (16 grid). */
    val Forward = glyph("forward", "M6 3.5 10.5 8 6 12.5", viewport = 16f)

    /** Local network: Wi-Fi arcs (16 grid). */
    val Wifi = glyph("wifi", "M2 6.2a8.5 8.5 0 0 1 12 0", "M4.2 8.6a5.3 5.3 0 0 1 7.6 0", "M6.5 11a2 2 0 0 1 3 0", viewport = 16f)
}
