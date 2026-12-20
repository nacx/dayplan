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

import android.content.Intent
import android.net.Uri
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.ComposeTestRule
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTextInput
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.proto.dayplan.v1.GetSyncStatusRequest
import dev.nacx.dayplan.proto.dayplan.v1.ResetSyncRequest
import dev.nacx.dayplan.proto.dayplan.v1.SyncState
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.today.waitFor
import dev.nacx.dayplan.today.freshStart
import dev.nacx.dayplan.today.waitForRow
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.util.UUID

/** Pairing against the host test peer (make android-peer): paste, an opened link, while paired. */
@RunWith(AndroidJUnit4::class)
class PairingTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    @Before
    fun unpaired() = runBlocking<Unit> {
        Peer.grantLocalNetwork()
        Peer.clear() // a short day: new rows land on screen, not below the list's fold
        awaitReady().planner.freshStart()
        awaitReady().sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow()
    }

    @After
    fun unpair() = runBlocking<Unit> { awaitReady().sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow() }

    private fun state(): SyncState = runBlocking { awaitReady().sync.getSyncStatus(GetSyncStatusRequest.getDefaultInstance()).getOrThrow().status.state }

    private fun ComposeTestRule.count(tag: String) = onAllNodes(hasTestTag(tag), useUnmergedTree = true).fetchSemanticsNodes().size

    private fun ComposeTestRule.entry(): String =
        onNodeWithTag(SyncTags.ENTRY, useUnmergedTree = true).fetchSemanticsNode().config
            .getOrNull(SemanticsProperties.ContentDescription).orEmpty().joinToString()

    // AC-2: a pasted pairing link (with surrounding whitespace) pairs the phone, and within 10 s
    // Today lists the worker's task for today and the header reads "Synced …".
    @Test
    fun ac2_pairByPastingALink() {
        val title = "From the Mac " + UUID.randomUUID().toString().take(8)
        Peer.add(title)
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitFor("the sync entry") { compose.count(SyncTags.ENTRY) == 1 }
            compose.onNodeWithTag(SyncTags.ENTRY).performClick()
            compose.onNodeWithTag(SyncTags.PASTE).performClick()
            compose.onNodeWithTag(PasteTags.FIELD).performTextInput("  " + Peer.link() + "\n ")
            compose.onNodeWithTag(PasteTags.PAIR).performClick()
            compose.waitFor("the paired page", 10_000) { compose.count(SyncTags.NOW) == 1 }
            it.onActivity { a -> a.onBackPressedDispatcher.onBackPressed() }
            compose.waitForRow(title, timeoutMs = 10_000)
            compose.waitFor("the header synced", 10_000) { compose.entry().startsWith("Sync: Synced") }
        }
    }

    // AC-8: a dayplan:// link opened from another app fills the field and shows the hub; nothing
    // pairs until Pair is pressed.
    @Test
    fun ac8_anOpenedLinkWaitsForPair() {
        val link = Peer.link()
        val intent = Intent(Intent.ACTION_VIEW, Uri.parse(link)).setClassName("dev.nacx.dayplan.debug", MainActivity::class.java.name)
        ActivityScenario.launch<MainActivity>(intent).use {
            compose.waitFor("the filled field") { compose.count(PasteTags.ADDRESSES) == 1 }
            compose.onNodeWithText("Hub: 10.0.2.2:7543", substring = true).assertExists()
            Thread.sleep(1_000)
            assertEquals("a link never pairs by itself", SyncState.SYNC_STATE_UNPAIRED, state())
            compose.onNodeWithTag(PasteTags.PAIR).performClick()
            compose.waitFor("the paired page", 10_000) { compose.count(SyncTags.NOW) == 1 }
        }
    }

    // AC-9: a link opened while paired changes nothing and says to unpair first.
    @Test
    fun ac9_aLinkWhilePaired() {
        runBlocking {
            awaitReady().sync.joinWorker(dev.nacx.dayplan.proto.dayplan.v1.JoinWorkerRequest.newBuilder().setLink(Peer.link()).build()).getOrThrow()
        }
        val intent = Intent(Intent.ACTION_VIEW, Uri.parse(Peer.link())).setClassName("dev.nacx.dayplan.debug", MainActivity::class.java.name)
        ActivityScenario.launch<MainActivity>(intent).use {
            compose.waitFor("the notice") { compose.onAllNodes(androidx.compose.ui.test.hasText(ALREADY_PAIRED), true).fetchSemanticsNodes().isNotEmpty() }
            assertTrue(state() != SyncState.SYNC_STATE_UNPAIRED)
        }
    }
}
