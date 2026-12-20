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

import android.content.res.Configuration
import android.graphics.Bitmap
import androidx.compose.ui.graphics.asAndroidBitmap
import androidx.compose.ui.test.captureToImage
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.onRoot
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.add
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.complete
import dev.nacx.dayplan.context
import dev.nacx.dayplan.day
import dev.nacx.dayplan.link
import dev.nacx.dayplan.proto.dayplan.v1.Priority
import dev.nacx.dayplan.shell
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import kotlin.math.abs

/** The Today indicators' colors in light and dark (AC-23; the human check in the plan looks at the rest). */
@RunWith(AndroidJUnit4::class)
class TodayThemeTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    /** Indicator colors from ui/src/styles/tokens.css, light (`:root`) then dark. */
    private val indicators = mapOf(
        "--priority-high" to (0xFFD33A2C.toInt() to 0xFFFF6B5E.toInt()),
        "--priority-med" to (0xFFD99A0B.toInt() to 0xFFF2B33D.toInt()),
        "--done-check" to (0xFFC55E3C.toInt() to 0xFFD68061.toInt()),
        "--link-blocked" to (0xFFE11D48.toInt() to 0xFFFB7185.toInt()),
    )

    private var nightBefore = ""

    @Before
    fun setUp() {
        nightBefore = if (shell("cmd uimode night").contains("yes")) "yes" else "no"
        runBlocking {
            val planner = awaitReady().planner
            planner.freshStart()
            planner.add("High one", day(), Priority.PRIORITY_HIGH)
            planner.add("Medium one", day(), Priority.PRIORITY_MEDIUM)
            planner.complete(planner.add("Done one").id)
            planner.link(planner.add("Blocked one").id, planner.add("Prerequisite").id)
        }
    }

    @After
    fun tearDown() {
        shell("cmd uimode night $nightBefore")
        clearPrefs()
    }

    // AC-23: in light and then dark mode, the priority dots, the done check and the blocked glyph
    // are drawn in the colors mapped from tokens.css for that mode (no dynamic color).
    @Test
    fun ac23_indicatorsUseTheTokenColorsInLightAndDark() {
        var shownCompleted = false
        for (mode in listOf("no", "yes")) {
            shell("cmd uimode night $mode")
            ActivityScenario.launch(MainActivity::class.java).use {
                compose.waitForRow("Blocked one")
                if (!shownCompleted) {
                    compose.tapDone()
                    shownCompleted = true
                }
                compose.waitForRow("Done one")
                val night = context.resources.configuration.uiMode and Configuration.UI_MODE_NIGHT_MASK == Configuration.UI_MODE_NIGHT_YES
                val px = pixels(compose.onRoot().captureToImage().asAndroidBitmap())
                val missing = indicators.filter { (_, colors) ->
                    val want = if (mode == "yes") colors.second else colors.first
                    px.count { near(it, want) } < 4
                }.keys
                if (missing.isNotEmpty()) {
                    throw AssertionError("${if (mode == "yes") "dark" else "light"} (configuration night=$night): no pixels in the colors of $missing")
                }
            }
        }
    }

    private fun pixels(bitmap: Bitmap): IntArray =
        IntArray(bitmap.width * bitmap.height).also { bitmap.getPixels(it, 0, bitmap.width, 0, 0, bitmap.width, bitmap.height) }

    private fun near(a: Int, b: Int, tolerance: Int = 10): Boolean =
        listOf(16, 8, 0).all { shift -> abs((a shr shift and 0xFF) - (b shr shift and 0xFF)) <= tolerance }
}
