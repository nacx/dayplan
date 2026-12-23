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
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * The pure parts of android-ui-tweaks (README: test/acceptance/android-ui-tweaks), against the
 * contracts of design.md "Interfaces & contracts": the priority labels' fit (`labelsFit`,
 * `priorityShort`), which rows slide down while the landing gap is open (`gapShift`) and the gap's
 * slide (`GapSlide`). On the JVM, animators report themselves off (android.jar's default values),
 * so `GapSlide.run()` snaps to the end of the slide, as it does with animations off on a device.
 */
class UiTweaksAcceptanceTest {
    // ---- Priority labels ----

    // AC-1: when every full label fits its cell's content width (an equal width included), the
    // scale shows the full words.
    @Test
    fun ac1_fullWordsWhenEveryLabelFits() {
        assertTrue("labels narrower than the cell", labelsFit(listOf(40f, 30f, 90f, 45f), 100f))
        assertTrue("the widest label exactly as wide as the cell", labelsFit(listOf(40f, 30f, 100f, 45f), 100f))
    }

    // AC-2: when one full label is wider than the cell (by any amount), the full words don't fit,
    // so the scale switches to the short forms instead of wrapping or cutting a label.
    @Test
    fun ac2_shortFormsWhenOneLabelDoesntFit() {
        assertFalse("Medium 0.5 px wider than the cell", labelsFit(listOf(40f, 30f, 100.5f, 45f), 100f))
        assertFalse("every label wider than the cell", labelsFit(listOf(120f, 110f, 180f, 130f), 100f))
        assertFalse("only the last label too wide", labelsFit(listOf(40f, 30f, 90f, 101f), 100f))
    }

    // AC-2: the short forms: only Medium has one ("Med", its own string); None, Low and High keep
    // their full name, so the spoken name and the full label stay priorityName(p).
    @Test
    fun ac2_onlyMediumHasAShortForm() {
        assertEquals("Medium's short form", R.string.sheet_priority_medium_short, priorityShort(Priority.MEDIUM))
        assertNotEquals("Medium's short form is its full name", priorityName(Priority.MEDIUM), priorityShort(Priority.MEDIUM))
        for (p in listOf(Priority.NONE, Priority.LOW, Priority.HIGH)) {
            assertEquals("$p's short form", priorityName(p), priorityShort(p))
        }
    }

    // ---- The landing gap: which rows slide ----

    // AC-8: with the gap after B in A, B, C, D, E (E lifted), every shown item after B slides down
    // and A, B stay; the gap after the last item moves nothing.
    @Test
    fun ac8_theRowsAfterTheGapSlide() {
        val order = listOf<Any>("A", "B", "C", "D", "E")
        assertEquals(setOf<Any>("C", "D", "E"), gapShift(order, "B", setOf("E")))
        assertEquals("a gap after the last item", emptySet<Any>(), gapShift(order, "E", emptySet()))
        assertEquals("a gap after the first item", setOf<Any>("B", "C", "D", "E"), gapShift(order, "A", emptySet()))
    }

    // AC-8: the lifted block's dimmed rows keep their layout space, so when they sit after the gap
    // they slide with the rest (D and its subtask E lifted, the gap after A).
    @Test
    fun ac8_theLiftedBlockAfterTheGapSlidesToo() {
        val order = listOf<Any>("A", "B", "C", "D", "E")
        assertEquals(setOf<Any>("B", "C", "D", "E"), gapShift(order, "A", setOf("D", "E")))
    }

    // AC-8: a lifted block before the gap stays where it is (A lifted, the gap after C).
    @Test
    fun ac8_theLiftedBlockBeforeTheGapStays() {
        val order = listOf<Any>("A", "B", "C", "D")
        assertEquals(setOf<Any>("D"), gapShift(order, "C", setOf("A")))
    }

    // AC-8: with after = null the gap opens before the first item that isn't lifted: that item and
    // every one after it slide; a lifted first item (above the gap) stays.
    @Test
    fun ac8_theFirstGap() {
        val order = listOf<Any>("A", "B", "C")
        assertEquals("nothing lifted in the list", setOf<Any>("A", "B", "C"), gapShift(order, null, emptySet()))
        assertEquals("A lifted: the gap opens before B", setOf<Any>("B", "C"), gapShift(order, null, setOf("A")))
    }

    // AC-8: keys of any type (Day's ids, Week's "h:"/"r:" keys) are compared by equality.
    @Test
    fun ac8_weekKeysWork() {
        val order = listOf<Any>("h:2026-12-21", "r:2026-12-21/m", "h:2026-12-22", "r:2026-12-22/p", "r:2026-12-22/q")
        assertEquals(setOf<Any>("r:2026-12-22/q"), gapShift(order, "r:2026-12-22/p", setOf("r:2026-12-21/m")))
    }

    // ---- The landing gap: the slide ----

    private fun slide(): GapSlide = GapSlide().also { it.gapPx = 36f }

    /** Runs the slide to its end (animators are off on the JVM: it snaps). */
    private fun GapSlide.finish() = runBlocking { withTimeout(2_000) { run() } }

    // AC-8: a retarget bumps the generation (the lists' LaunchedEffect key); once run, the shifted
    // rows are one gap down and every other key (unknown ones included) is at 0.
    @Test
    fun ac8_theGapOpens() {
        val s = slide()
        assertEquals("a key before any retarget", 0f, s.shiftOf("A"), 0f)
        val g0 = s.generation
        s.retarget(setOf("C", "D"))
        assertTrue("the generation didn't change on a retarget", s.generation != g0)
        s.finish()
        assertEquals(36f, s.shiftOf("C"), 0.01f)
        assertEquals(36f, s.shiftOf("D"), 0.01f)
        assertEquals(0f, s.shiftOf("B"), 0.01f)
        assertEquals("an unknown key", 0f, s.shiftOf("Z"), 0.01f)
    }

    // AC-8: a retarget starts from where the rows are: right after it (progress 0) nothing jumps;
    // run, the rows of the new gap are down and the old ones back; clearing (no target) brings every
    // row back to 0.
    @Test
    fun ac8_aRetargetStartsWhereTheRowsAre() {
        val s = slide()
        s.retarget(setOf("C", "D"))
        s.finish()
        val g1 = s.generation
        s.retarget(setOf("D"))
        assertTrue("the generation didn't change on the second retarget", s.generation != g1)
        assertEquals("C jumped on the retarget", 36f, s.shiftOf("C"), 0.01f)
        assertEquals("D jumped on the retarget", 36f, s.shiftOf("D"), 0.01f)
        s.finish()
        assertEquals("C after the gap moved above it", 0f, s.shiftOf("C"), 0.01f)
        assertEquals("D still after the gap", 36f, s.shiftOf("D"), 0.01f)
        s.retarget(emptySet())
        assertEquals("D jumped when the gap closed", 36f, s.shiftOf("D"), 0.01f)
        s.finish()
        assertEquals("D after the gap closed", 0f, s.shiftOf("D"), 0.01f)
    }

    // AC-8: retargets with no run in between keep starting from the rows' current place (here 0):
    // only the last target counts once run.
    @Test
    fun ac8_retargetsBeforeAnyRun() {
        val s = slide()
        s.retarget(setOf("A", "B"))
        s.retarget(setOf("B"))
        assertEquals(0f, s.shiftOf("A"), 0.01f)
        assertEquals(0f, s.shiftOf("B"), 0.01f)
        s.finish()
        assertEquals(0f, s.shiftOf("A"), 0.01f)
        assertEquals(36f, s.shiftOf("B"), 0.01f)
    }
}
