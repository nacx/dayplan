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
import androidx.work.ListenableWorker
import androidx.work.NetworkType
import androidx.work.WorkInfo
import androidx.work.WorkManager
import androidx.work.testing.TestListenableWorkerBuilder
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.context
import dev.nacx.dayplan.day
import dev.nacx.dayplan.proto.dayplan.v1.GetSnapshotRequest
import dev.nacx.dayplan.proto.dayplan.v1.GetSyncStatusRequest
import dev.nacx.dayplan.proto.dayplan.v1.JoinWorkerRequest
import dev.nacx.dayplan.proto.dayplan.v1.ResetSyncRequest
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.today.waitFor
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.util.UUID
import java.util.concurrent.TimeUnit

/** The background job against the host test peer (make android-peer): AC-19, AC-20, AC-21. */
@RunWith(AndroidJUnit4::class)
class BackgroundTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    @Before
    fun unpaired() = runBlocking<Unit> {
        Peer.grantLocalNetwork()
        awaitReady().sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow()
    }

    @After
    fun unpair() = runBlocking<Unit> {
        Peer.resume()
        awaitReady().sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow()
    }

    private fun pair() = runBlocking<Unit> {
        awaitReady().sync.joinWorker(JoinWorkerRequest.newBuilder().setLink(Peer.link()).build()).getOrThrow()
    }

    private fun run(): ListenableWorker.Result = runBlocking { TestListenableWorkerBuilder<SyncWorker>(context).build().doWork() }

    private fun job(): WorkInfo? =
        WorkManager.getInstance(context).getWorkInfosForUniqueWork(WorkManagerJobs.NAME).get(5, TimeUnit.SECONDS).lastOrNull()

    private fun titles(): List<String> = runBlocking {
        awaitReady().planner.getSnapshot(GetSnapshotRequest.newBuilder().setFrom(day()).setTo(day()).build()).getOrThrow().tasksList.map { it.title }
    }

    /** Opens the app until the sync driver has reacted (the job follows the paired status). */
    private fun foregroundUntil(what: String, ok: () -> Boolean) {
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitFor("the app") { compose.onAllNodes(hasTestTag(SyncTags.ENTRY), true).fetchSemanticsNodes().isNotEmpty() }
            compose.waitFor(what, 10_000, ok)
        }
    }

    // AC-19: in the background, a run pulls the Mac's new task into the phone and completes; the
    // job is periodic (15 min) on a connected network.
    @Test
    fun ac19_aBackgroundRunSyncs() {
        pair()
        foregroundUntil("the job scheduled") { job()?.state == WorkInfo.State.ENQUEUED || job()?.state == WorkInfo.State.RUNNING }
        val info = job()!!
        assertEquals(TimeUnit.MINUTES.toMillis(15), info.periodicityInfo?.repeatIntervalMillis)
        assertEquals(NetworkType.CONNECTED, info.constraints.requiredNetworkType)
        Thread.sleep(2_000) // the app is in the background again
        val title = "In the background " + UUID.randomUUID().toString().take(8)
        Peer.add(title)
        assertEquals(ListenableWorker.Result.success(), run())
        assertTrue("the Mac's task reached the phone: ${titles()}", title in titles())
    }

    // AC-20: unpairing cancels the job, pairing again schedules it, and a removed device's run
    // cancels it.
    @Test
    fun ac20_theJobFollowsThePairing() {
        pair()
        foregroundUntil("scheduled") { job()?.state == WorkInfo.State.ENQUEUED || job()?.state == WorkInfo.State.RUNNING }
        runBlocking { awaitReady().sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow() }
        foregroundUntil("cancelled on unpair") { job()?.state == WorkInfo.State.CANCELLED }
        pair()
        foregroundUntil("scheduled again") { job()?.state == WorkInfo.State.ENQUEUED || job()?.state == WorkInfo.State.RUNNING }
        Thread.sleep(2_000)
        Peer.revoke()
        assertEquals(ListenableWorker.Result.success(), run())
        val deadline = System.currentTimeMillis() + 10_000
        while (job()?.state != WorkInfo.State.CANCELLED) {
            if (System.currentTimeMillis() > deadline) throw AssertionError("a removed device's run left the job ${job()?.state}")
            Thread.sleep(100)
        }
    }

    // AC-21: with the hub hanging, a run ends within 60 s, reports success, and records the failure.
    @Test
    fun ac21_aRunIsBoundedWhenTheHubHangs() {
        pair()
        Peer.hang()
        val start = System.currentTimeMillis()
        assertEquals(ListenableWorker.Result.success(), run())
        val took = System.currentTimeMillis() - start
        assertTrue("the run took $took ms", took <= 65_000)
        val status = runBlocking { awaitReady().sync.getSyncStatus(GetSyncStatusRequest.getDefaultInstance()).getOrThrow().status }
        assertTrue("the failure is recorded: $status", status.lastError.isNotEmpty())
    }
}
