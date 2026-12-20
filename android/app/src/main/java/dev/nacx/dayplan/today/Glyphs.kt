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

private fun glyph(name: String, vararg paths: String, stroke: Float = 1.5f): ImageVector =
    ImageVector.Builder(name = name, defaultWidth = 14.dp, defaultHeight = 14.dp, viewportWidth = 14f, viewportHeight = 14f)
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
    val Bell = glyph("bell", "M3.6 9.6V6.6a3.4 3.4 0 0 1 6.8 0v3l1 1.1H2.6z", "M5.9 12a1.2 1.2 0 0 0 2.2 0")
}
