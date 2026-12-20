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

import android.os.StrictMode
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.shell.ShellScreen
import dev.nacx.dayplan.shell.ShellViewModel
import dev.nacx.dayplan.ui.theme.DayplanTheme
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File
import java.util.UUID

@RunWith(AndroidJUnit4::class)
class ShellTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    // AC-15: with no tasks the app shows today's date and "No tasks today"; three tasks added for
    // today through the client show "3 tasks today" within 1 s with no user action, completing one
    // shows "2 tasks today", a task for tomorrow doesn't count, and a single task shows
    // "1 task today".
    @Test
    fun ac15_theShellShowsTheLivePendingCount() {
        val planner = runBlocking { awaitReady().planner.also { it.deleteEverything() } }
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitForCount("No tasks today")
            assertTrue("the screen doesn't show today's date: \"${compose.screenText()}\"", showsDate(compose.screenText()))

            val tasks = runBlocking { (1..3).map { planner.add("Today $it") } }
            compose.waitForCount("3 tasks today", timeoutMs = 1_000)

            runBlocking { planner.complete(tasks[0].id) }
            compose.waitForCount("2 tasks today")

            runBlocking {
                planner.add("Tomorrow", day(1))
                planner.complete(tasks[1].id)
            }
            // Had tomorrow's task counted, this would read 2.
            compose.waitForCount("1 task today")
        }
    }

    // AC-17: under the debug build's StrictMode thread policy (disk and network, penalty death)
    // on the main thread, launching, showing the count and updating it after an added task raise
    // no violation: the process would die and the test with it.
    @Test
    fun ac17_neverBlocksTheMainThread() {
        var policy = ""
        InstrumentationRegistry.getInstrumentation().runOnMainSync { policy = StrictMode.getThreadPolicy().toString() }
        assertNotEquals("no StrictMode thread policy on the main thread", StrictMode.ThreadPolicy.LAX.toString(), policy)

        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitUntil(SOON_MS) { compose.countLine() != null }
            val before = runBlocking { awaitReady().planner.pendingCount() }
            runBlocking { awaitReady().planner.add("Under StrictMode ${UUID.randomUUID()}") }
            compose.waitForCount(if (before + 1 == 1) "1 task today" else "${before + 1} tasks today")
        }
    }
}

@RunWith(AndroidJUnit4::class)
class CoreFailedTest {
    @get:Rule
    val compose = createComposeRule()

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val dir = File(context.cacheDir, "core-failed-${UUID.randomUUID()}")

    @After
    fun tearDown() {
        scope.cancel()
        dir.deleteRecursively()
    }

    // AC-16: a database path holding a file that isn't a SQLite database makes the core fail to
    // open; the screen says "dayplan couldn't open its data" with a non-empty reason and nothing
    // else, and the process doesn't crash.
    @Test
    fun ac16_aCorruptDatabaseShowsTheCoreFailedState() {
        assertTrue(dir.mkdirs())
        File(dir, CoreHolder.DB_NAME).writeText("This is not a SQLite database. ".repeat(200))
        val holder = CoreHolder({ dir }, "corrupt", scope)
        holder.ensureOpen()
        val failed = runBlocking { awaitFailed(holder) }
        assertTrue("the failure has no reason", failed.reason.isNotBlank())

        compose.setContent {
            DayplanTheme {
                val model = remember { ShellViewModel(holder) }
                val state by model.state.collectAsState()
                ShellScreen(state)
            }
        }
        compose.waitUntil(SOON_MS) { compose.screenText().contains("dayplan couldn't open its data") }
        val text = compose.screenText()
        assertTrue("the screen doesn't give the reason \"${failed.reason}\": \"$text\"", text.contains(failed.reason.replace(Regex("\\s+"), " ")))
        assertTrue("the screen shows a count: \"$text\"", compose.countLine() == null)
        assertFalse("the screen shows the date: \"$text\"", showsDate(text))
    }
}
