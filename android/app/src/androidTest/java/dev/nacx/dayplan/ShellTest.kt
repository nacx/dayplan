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

import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.prefs.SharedLocalPrefs
import dev.nacx.dayplan.today.TodayScreen
import dev.nacx.dayplan.today.TodayViewModel
import dev.nacx.dayplan.ui.theme.DayplanTheme
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File
import java.util.UUID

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
                val model = remember { TodayViewModel(holder, SharedLocalPrefs(context)) }
                val state by model.state.collectAsState()
                TodayScreen(state, {}, {})
            }
        }
        compose.waitUntil(SOON_MS) { compose.screenText().contains("dayplan couldn't open its data") }
        val text = compose.screenText()
        assertTrue("the screen doesn't give the reason \"${failed.reason}\": \"$text\"", text.contains(failed.reason.replace(Regex("\\s+"), " ")))
        assertTrue("the screen shows a count: \"$text\"", compose.countLine() == null)
        assertFalse("the screen shows the date: \"$text\"", showsDate(text))
    }
}
