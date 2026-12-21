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

import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.proto.dayplan.v1.JoinWorkerRequest
import dev.nacx.dayplan.proto.dayplan.v1.ResetSyncRequest
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.today.Priority
import dev.nacx.dayplan.today.TodayTags
import dev.nacx.dayplan.today.addFromEntry
import dev.nacx.dayplan.today.facts
import dev.nacx.dayplan.today.freshStart
import dev.nacx.dayplan.today.idOf
import dev.nacx.dayplan.today.mentions
import dev.nacx.dayplan.today.openSheet
import dev.nacx.dayplan.today.pickDelete
import dev.nacx.dayplan.today.pickPriority
import dev.nacx.dayplan.today.tapCheck
import dev.nacx.dayplan.today.waitFor
import dev.nacx.dayplan.today.waitForRow
import dev.nacx.dayplan.today.waitForSheetClosed
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.util.UUID

/** Editing on a phone paired with the host test peer (make android-peer): AC-20 of android-editing. */
@RunWith(AndroidJUnit4::class)
class EditSyncTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    @Before
    fun paired() = runBlocking<Unit> {
        Peer.grantLocalNetwork()
        Peer.clear() // a short day: new rows land on screen, not below the list's fold
        awaitReady().planner.freshStart()
        val sync = awaitReady().sync
        sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow()
        sync.joinWorker(JoinWorkerRequest.newBuilder().setLink(Peer.link()).build()).getOrThrow()
    }

    @After
    fun unpair() = runBlocking<Unit> { awaitReady().sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow() }

    private fun unique(prefix: String) = prefix + " " + UUID.randomUUID().toString().take(8)

    /** Waits up to [ms] for the hub (the peer replica) to satisfy [ok], with no user action. */
    private fun hubHas(what: String, ms: Long = 5_000, ok: (Map<String, Pair<String, String>>) -> Boolean) {
        val deadline = System.currentTimeMillis() + ms
        while (!ok(Peer.states())) {
            if (System.currentTimeMillis() > deadline) fail("$what didn't reach the Mac within $ms ms; it has ${Peer.states()}")
            Thread.sleep(100)
        }
    }

    // AC-20: with the phone paired and in the foreground, tasks added from the entry bar, a priority
    // set in the sheet, a task completed by two check taps and a delete from the sheet each reach the
    // hub within 5 s, with no user action (no sync tap).
    @Test
    fun ac20_editsSyncToTheMac() {
        val first = unique("Edited")
        val second = unique("Completed")
        val known = listOf(first, second)
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitFor("the entry bar") { compose.onAllNodes(hasTestTag(TodayTags.ENTRY), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty() }
            compose.addFromEntry(first)
            compose.addFromEntry(second)
            compose.waitForRow(second)
            hubHas("the added tasks") { it.containsKey(first) && it.containsKey(second) }

            compose.openSheet(first, known)
            compose.pickPriority(Priority.HIGH)
            compose.waitForSheetClosed()
            hubHas("the priority") { it[first]?.second == "PRIORITY_HIGH" }

            val id = runBlocking { awaitReady().planner.idOf(second) }
            compose.tapCheck(id)
            compose.waitFor("$second in progress") { mentions(compose.facts(second, known), "in progress") }
            compose.tapCheck(id)
            hubHas("the completion") { it[second]?.first == "PHASE_DONE" }

            compose.openSheet(first, known)
            compose.pickDelete()
            compose.waitForRow(first, shown = false)
            hubHas("the delete") { !it.containsKey(first) }
        }
    }
}
