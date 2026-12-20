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

import androidx.lifecycle.Lifecycle
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.add
import dev.nacx.dayplan.addSub
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.proto.dayplan.v1.JoinWorkerRequest
import dev.nacx.dayplan.proto.dayplan.v1.ResetSyncRequest
import dev.nacx.dayplan.setCollapsed
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.today.freshStart
import dev.nacx.dayplan.today.waitForRow
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.util.UUID

/** Foreground sync against the host test peer (make android-peer): AC-16, AC-17. */
@RunWith(AndroidJUnit4::class)
class TriggersTest {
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

    // AC-16: a task the Mac added while the app was in the background shows within 5 s of coming
    // to the foreground; another one added while it stays there shows within 5 s too.
    @Test
    fun ac16_foregroundSync() {
        ActivityScenario.launch(MainActivity::class.java).use { scenario ->
            scenario.moveToState(Lifecycle.State.CREATED) // stopped: the app is in the background
            Thread.sleep(2_000) // ProcessLifecycleOwner reports the background ~700 ms after
            val first = unique("While away")
            Peer.add(first)
            scenario.moveToState(Lifecycle.State.RESUMED)
            compose.waitForRow(first, timeoutMs = 5_000)
            val second = unique("While open")
            Peer.add(second)
            compose.waitForRow(second, timeoutMs = 5_000)
        }
    }

    // AC-17: a collapse on the phone (its one write) reaches the Mac within 5 s.
    @Test
    fun ac17_localWritesSync() {
        val parent = unique("Parent")
        ActivityScenario.launch(MainActivity::class.java).use {
            val id = runBlocking {
                val planner = awaitReady().planner
                planner.add(parent).id.also { planner.addSub(it, "Child") }
            }
            val deadline = System.currentTimeMillis() + 10_000
            while (parent !in Peer.tasks()) {
                if (System.currentTimeMillis() > deadline) fail("the new task never reached the Mac")
                Thread.sleep(100)
            }
            runBlocking { awaitReady().planner.setCollapsed(id, true) }
            val start = System.currentTimeMillis()
            while (parent !in Peer.collapsed()) {
                if (System.currentTimeMillis() - start > 5_000) fail("the collapse didn't reach the Mac within 5 s")
                Thread.sleep(100)
            }
        }
    }
}
