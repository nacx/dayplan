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
import dev.nacx.dayplan.today.DetailTags
import dev.nacx.dayplan.today.TodayTags
import dev.nacx.dayplan.today.addFromEntry
import dev.nacx.dayplan.today.addSubtask
import dev.nacx.dayplan.today.freshStart
import dev.nacx.dayplan.today.openDetail
import dev.nacx.dayplan.today.renameTo
import dev.nacx.dayplan.today.tapTag
import dev.nacx.dayplan.today.unfold
import dev.nacx.dayplan.today.waitFor
import dev.nacx.dayplan.today.waitForRow
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.time.LocalDate
import java.time.ZoneId
import java.util.UUID

/**
 * The detail's edits on a phone paired with the host test peer (make android-peer): AC-26 of
 * android-details, for what the peer exposes (titles and reminders). Notes, links and cadences
 * reaching the Mac are checked in the Go acceptance test TestAC26_DetailEditsSyncToTheMac.
 */
@RunWith(AndroidJUnit4::class)
class DetailsSyncTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    @Before
    fun paired() = runBlocking<Unit> {
        Peer.grantLocalNetwork()
        Peer.clear()
        awaitReady().planner.freshStart()
        val sync = awaitReady().sync
        sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow()
        sync.joinWorker(JoinWorkerRequest.newBuilder().setLink(Peer.link()).build()).getOrThrow()
    }

    @After
    fun unpair() = runBlocking<Unit> { awaitReady().sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow() }

    private fun unique(prefix: String) = prefix + " " + UUID.randomUUID().toString().take(8)

    /** Waits up to [ms] for the hub to satisfy [ok], with no user action. */
    private fun hubHas(what: String, ms: Long = 5_000, ok: () -> Boolean) {
        val deadline = System.currentTimeMillis() + ms
        while (!ok()) {
            if (System.currentTimeMillis() > deadline) fail("$what didn't reach the Mac within $ms ms; it has ${Peer.states()}")
            Thread.sleep(100)
        }
    }

    // AC-26: with the phone paired, a rename, a new subtask and a reminder (Tomorrow) made in the
    // detail reach the Mac with the same values, with no user action.
    @Test
    fun ac26_detailEditsSyncToTheMac() {
        val title = unique("Buy pant")
        val renamed = title.replace("pant", "paint")
        val child = unique("Sand first")
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitFor("the entry bar") { compose.onAllNodes(hasTestTag(TodayTags.ENTRY), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty() }
            compose.addFromEntry(title)
            compose.waitForRow(title)
            compose.openDetail(title, listOf(title))

            compose.renameTo(renamed)
            hubHas("the rename") { Peer.tasks().contains(renamed) }

            compose.addSubtask(child)
            hubHas("the subtask") { Peer.tasks().contains(child) }

            compose.unfold(DetailTags.REMINDER, DetailTags.preset("TOMORROW"))
            compose.tapTag(DetailTags.preset("TOMORROW"))
            val tomorrow = LocalDate.now().plusDays(1).atTime(9, 0).atZone(ZoneId.systemDefault()).toInstant()
            hubHas("the reminder") { Peer.reminder(renamed) == tomorrow }
        }
    }
}
