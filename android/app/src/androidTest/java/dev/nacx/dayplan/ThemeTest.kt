/*
 * Copyright 2026 Ignasi Barrera
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package dev.nacx.dayplan

import android.graphics.Bitmap
import androidx.compose.ui.graphics.asAndroidBitmap
import androidx.compose.ui.test.captureToImage
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.onRoot
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.shell.MainActivity
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import kotlin.math.abs

@RunWith(AndroidJUnit4::class)
class ThemeTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    /** One scheme's colors from ui/src/styles/tokens.css: the backgrounds a screen may use and the text. */
    private class Scheme(val name: String, val backgrounds: List<Int>, val text: Int)

    private val light = Scheme("light", listOf(0xFFF4F4F5.toInt(), 0xFFFFFFFF.toInt()), 0xFF18181B.toInt()) // --bg, --surface; --text
    private val dark = Scheme("dark", listOf(0xFF141416.toInt(), 0xFF202024.toInt()), 0xFFF4F4F5.toInt()) // dark --bg, --surface; --text

    private var nightBefore = ""

    @Before
    fun rememberNightMode() {
        nightBefore = if (shell("cmd uimode night").contains("yes")) "yes" else "no"
    }

    @After
    fun restoreNightMode() {
        shell("cmd uimode night $nightBefore")
    }

    // AC-18: in dark mode the shell's background and text use the dark scheme mapped from
    // tokens.css; in light mode the light one.
    @Test
    fun ac18_theSchemeFollowsTheSystemSetting() {
        for ((mode, scheme) in listOf("yes" to dark, "no" to light)) {
            shell("cmd uimode night $mode")
            ActivityScenario.launch(MainActivity::class.java).use {
                compose.waitUntil(SOON_MS) { compose.countLine() != null }
                wantScheme(scheme)
            }
        }
    }

    // AC-18: switching the system setting while the app is open restyles it and keeps the count.
    @Test
    fun ac18_switchingWhileOpenRestylesAndKeepsTheCount() {
        shell("cmd uimode night no")
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitUntil(SOON_MS) { compose.countLine() != null }
            wantScheme(light)
            val count = compose.countLine()

            shell("cmd uimode night yes")
            try {
                compose.waitUntil(SOON_MS) { background() in dark.backgrounds }
            } catch (e: Throwable) {
                throw AssertionError("the background is ${hex(background())} after switching to dark, want one of ${dark.backgrounds.map(::hex)}", e)
            }
            wantScheme(dark)
            assertEquals("the count after switching", count, compose.countLine())
        }
    }

    private fun capture(): Bitmap = compose.onRoot().captureToImage().asAndroidBitmap()

    private fun pixels(bitmap: Bitmap = capture()): IntArray =
        IntArray(bitmap.width * bitmap.height).also { bitmap.getPixels(it, 0, bitmap.width, 0, 0, bitmap.width, bitmap.height) }

    /** The screen's most common color. */
    private fun background(): Int = pixels().toList().groupingBy { it }.eachCount().maxBy { it.value }.key

    private fun wantScheme(scheme: Scheme) {
        val px = pixels()
        val bg = px.toList().groupingBy { it }.eachCount().maxBy { it.value }.key
        if (bg !in scheme.backgrounds) {
            throw AssertionError("${scheme.name}: the background is ${hex(bg)}, want one of ${scheme.backgrounds.map(::hex)}")
        }
        val textPixels = px.count { near(it, scheme.text) }
        if (textPixels < 5) {
            throw AssertionError("${scheme.name}: no text drawn in ${hex(scheme.text)} (found $textPixels pixels)")
        }
    }

    private fun near(a: Int, b: Int, tolerance: Int = 8): Boolean =
        listOf(16, 8, 0).all { shift -> abs((a shr shift and 0xFF) - (b shr shift and 0xFF)) <= tolerance }

    private fun hex(color: Int): String = "#%06x".format(color and 0xFFFFFF)
}
