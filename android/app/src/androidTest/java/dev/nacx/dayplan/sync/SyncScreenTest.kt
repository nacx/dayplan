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
import androidx.compose.runtime.getValue
import androidx.compose.runtime.setValue
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.test.ext.junit.runners.AndroidJUnit4
import dev.nacx.dayplan.ui.theme.DayplanTheme
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith

/** The sync entry and page in states the core can't cheaply stage on a device (AC-23..AC-27). */
@RunWith(AndroidJUnit4::class)
class SyncScreenTest {
    @get:Rule
    val compose = createComposeRule()

    private val synced = StatusLine("Synced 5 min ago", "3 changes waiting", SyncTone.OK, false)
    private val offline = StatusLine("Offline · last synced 2 h ago", "Changes are kept and sync when the hub is back.", SyncTone.WARN, false)
    private val failing = StatusLine("Not synced since Dec 18", "Couldn't reach the hub.", SyncTone.ERROR, true)
    private val removed = StatusLine("This device was removed from sync", "Pair again with a new code from your Mac.", SyncTone.ERROR, true)

    private fun paired(s: StatusLine, syncing: Boolean = false, confirm: Boolean = false, lan: Boolean = false) =
        SyncUiState.Paired(s, syncing, confirm, lan, false)

    private fun description(tag: String): String =
        compose.onNodeWithTag(tag, useUnmergedTree = true).fetchSemanticsNode().config
            .getOrNull(SemanticsProperties.ContentDescription).orEmpty().joinToString()

    // AC-23: the page shows the status line and its secondary line; the entry reads the status.
    @Test
    fun ac23_statusOnThePageAndTheEntry() {
        compose.setContent {
            DayplanTheme {
                androidx.compose.foundation.layout.Column {
                    SyncEntry(synced, onClick = {})
                    SyncScreen(paired(synced), SyncActions())
                }
            }
        }
        compose.onNodeWithTag(SyncTags.STATUS, useUnmergedTree = true).assertExists()
        compose.onNodeWithText("Synced 5 min ago").assertExists()
        compose.onNodeWithText("3 changes waiting").assertExists()
        assertEquals("Sync: Synced 5 min ago", description(SyncTags.ENTRY))
        compose.onNodeWithTag(SyncTags.MARK, useUnmergedTree = true).assertDoesNotExist()
    }

    // AC-23: offline wording, no attention mark.
    @Test
    fun ac23_offline() {
        compose.setContent { DayplanTheme { androidx.compose.foundation.layout.Column { SyncEntry(offline, {}); SyncScreen(paired(offline), SyncActions()) } } }
        compose.onNodeWithText("Offline · last synced 2 h ago").assertExists()
        compose.onNodeWithText("Changes are kept and sync when the hub is back.").assertExists()
        compose.onNodeWithTag(SyncTags.MARK, useUnmergedTree = true).assertDoesNotExist()
    }

    // AC-24: failing more than a day marks the entry, and TalkBack says it needs attention.
    @Test
    fun ac24_attentionMark() {
        compose.setContent { DayplanTheme { androidx.compose.foundation.layout.Column { SyncEntry(failing, {}); SyncScreen(paired(failing), SyncActions()) } } }
        compose.onNodeWithTag(SyncTags.MARK, useUnmergedTree = true).assertExists()
        assertEquals("Sync: Not synced since Dec 18, needs attention", description(SyncTags.ENTRY))
        compose.onNodeWithText("Not synced since Dec 18").assertExists()
        compose.onNodeWithText("Couldn't reach the hub.").assertExists()
    }

    // AC-25: removed from sync shows the reason and Pair again.
    @Test
    fun ac25_removed() {
        var again = 0
        compose.setContent {
            DayplanTheme { SyncScreen(SyncUiState.Removed(removed), SyncActions(pairAgain = { again++ })) }
        }
        compose.onNodeWithText("This device was removed from sync").assertExists()
        compose.onNodeWithTag(SyncTags.PAIR_AGAIN).performClick()
        compose.runOnIdle { assertEquals(1, again) }
        compose.onNodeWithTag(SyncTags.NOW).assertDoesNotExist()
    }

    // AC-26: Sync now reads "Syncing…" in place while its pass runs.
    @Test
    fun ac26_syncNowInPlace() {
        var presses = 0
        var state: SyncUiState by androidx.compose.runtime.mutableStateOf(paired(synced))
        compose.setContent { DayplanTheme { SyncScreen(state, SyncActions(syncNow = { presses++ })) } }
        compose.onNodeWithText("Sync now").performClick()
        compose.runOnIdle {
            assertEquals(1, presses)
            state = paired(synced, syncing = true)
        }
        compose.onNodeWithText("Syncing…").assertExists()
    }

    // AC-27: Unpair asks in place (no dialog); Cancel and Unpair are the confirmation's buttons.
    @Test
    fun ac27_unpairConfirmsInPlace() {
        var asked = 0
        var confirmed = 0
        var state: SyncUiState by androidx.compose.runtime.mutableStateOf(paired(synced))
        compose.setContent {
            DayplanTheme { SyncScreen(state, SyncActions(askUnpair = { asked++ }, confirmUnpair = { confirmed++ })) }
        }
        compose.onNodeWithTag(SyncTags.UNPAIR).performClick()
        compose.runOnIdle {
            assertEquals(1, asked)
            state = paired(synced, confirm = true)
        }
        compose.onNodeWithText("Unpair this phone?").assertExists()
        compose.onNodeWithTag(SyncTags.UNPAIR).assertDoesNotExist()
        compose.onNodeWithTag(SyncTags.CONFIRM).performClick()
        compose.runOnIdle { assertEquals(1, confirmed) }
    }

    // AC-1: the unpaired page offers Scan QR code and Paste link.
    @Test
    fun ac1_unpairedChoices() {
        val chosen = mutableListOf<Pairing.Mode>()
        compose.setContent { DayplanTheme { SyncScreen(SyncUiState.Unpaired(Pairing()), SyncActions(choose = { chosen += it })) } }
        compose.onNodeWithTag(SyncTags.SCAN).performClick()
        compose.onNodeWithTag(SyncTags.PASTE).performClick()
        compose.runOnIdle { assertTrue(chosen == listOf(Pairing.Mode.SCAN, Pairing.Mode.PASTE)) }
    }

    // AC-28 (review r1 FX-4): a failed scan comes back to the choices with "local network access is
    // off", and Allow is there too.
    @Test
    fun ac28_allowAfterAFailedScan() {
        var allowed = 0
        val error = joinError(com.connectrpc.Code.UNAVAILABLE, true)
        compose.setContent {
            DayplanTheme {
                SyncScreen(SyncUiState.Unpaired(Pairing(error = error, errorOffersAllow = true)), SyncActions(allowLan = { allowed++ }))
            }
        }
        compose.onNodeWithText(error).assertExists()
        compose.onNodeWithTag(SyncTags.ALLOW).performClick()
        compose.runOnIdle { assertEquals(1, allowed) }
    }
}
