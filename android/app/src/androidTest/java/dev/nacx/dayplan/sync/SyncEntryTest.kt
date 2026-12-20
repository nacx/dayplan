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

package dev.nacx.dayplan.sync

import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performClick
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.proto.dayplan.v1.ResetSyncRequest
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.today.TodayTags
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith

/** The header's sync entry on the real app core (AC-1). */
@RunWith(AndroidJUnit4::class)
class SyncEntryTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    @Before
    fun unpaired() = runBlocking<Unit> { awaitReady().sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow() }

    // AC-1: a fresh install shows the entry inviting to set up sync, with no mark; it opens the
    // unpaired page with Scan QR code and Paste link; Back returns to Today.
    @Test
    fun ac1_theEntryOpensTheUnpairedPage() {
        ActivityScenario.launch(MainActivity::class.java).use { scenario ->
            compose.waitUntil(10_000) { compose.onAllNodesWithTagCount(SyncTags.ENTRY) == 1 }
            val description = compose.onNodeWithTag(SyncTags.ENTRY, useUnmergedTree = true).fetchSemanticsNode().config
                .getOrNull(SemanticsProperties.ContentDescription).orEmpty().joinToString()
            assertEquals("Sync: Set up sync", description)
            compose.onNodeWithTag(SyncTags.MARK, useUnmergedTree = true).assertDoesNotExist()
            compose.onNodeWithTag(SyncTags.ENTRY).performClick()
            compose.onNodeWithTag(SyncTags.SCAN).assertExists()
            compose.onNodeWithTag(SyncTags.PASTE).assertExists()
            scenario.onActivity { it.onBackPressedDispatcher.onBackPressed() }
            compose.waitUntil(5_000) { compose.onAllNodesWithTagCount(TodayTags.DATE) == 1 }
        }
    }

    private fun androidx.compose.ui.test.junit4.ComposeTestRule.onAllNodesWithTagCount(tag: String) =
        onAllNodes(androidx.compose.ui.test.hasTestTag(tag), useUnmergedTree = true).fetchSemanticsNodes().size
}
