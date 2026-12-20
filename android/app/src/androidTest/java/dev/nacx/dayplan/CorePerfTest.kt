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

import android.util.Log
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.connectrpc.ProtocolClientConfig
import com.connectrpc.extensions.GoogleJavaLiteProtobufStrategy
import com.connectrpc.getOrThrow
import com.connectrpc.impl.ProtocolClient
import com.connectrpc.protocols.NetworkProtocol
import dev.nacx.dayplan.bridge.Bridge
import dev.nacx.dayplan.bridge.Core
import dev.nacx.dayplan.core.BridgeHttpClient
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.core.GoTransport
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.GetSnapshotRequest
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClient
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.BeforeClass
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File
import java.time.ZoneId

/**
 * AC-21's budgets on the `dayplan-spike` AVD (`make android-perf`; never in CI): a replica of
 * 10,000 tasks opens and loads in ≤ 100 ms, and its first 500-task GetSnapshot page through
 * connect-kotlin takes ≤ 50 ms, medians of 5.
 */
@Perf
@RunWith(AndroidJUnit4::class)
class CorePerfTest {
    companion object {
        private const val TASKS = 10_000
        private const val RUNS = 5
        private const val PAGE = 500
        private val dir = File(context.cacheDir, "perf")
        private val path = File(dir, CoreHolder.DB_NAME).path

        /** Seeds a fresh replica with [TASKS] tasks for today through the bridge, as the app writes. */
        @JvmStatic
        @BeforeClass
        fun seed() {
            dir.deleteRecursively()
            assertTrue(dir.mkdirs())
            val core = Bridge.open(path, "perf", ZoneId.systemDefault().id, null, null)
            try {
                val headers = "Content-Type: application/proto\nConnect-Protocol-Version: 1\n"
                for (i in 1..TASKS) {
                    val body = AddTaskRequest.newBuilder().setClientId(ME).setTitle("Task $i").setDay(day()).build().toByteArray()
                    val res = core.call("POST", "/dayplan.v1.PlannerService/AddTask", headers, body)
                    assertEquals("AddTask $i: ${res.body.decodeToString()}", 200L, res.status)
                }
            } finally {
                core.close()
            }
        }

        private fun median(xs: List<Double>): Double = xs.sorted()[xs.size / 2]

        private fun ms(since: Long): Double = (System.nanoTime() - since) / 1e6
    }

    /**
     * Opens the seeded replica [RUNS] times and returns each run's time: [measure]'s on the open
     * core, or the open's own (wall time, including loading) when [measure] is null.
     */
    private fun timed(measure: ((Core) -> Double)?): List<Double> = (1..RUNS).map {
        val start = System.nanoTime()
        val core = Bridge.open(path, "perf", ZoneId.systemDefault().id, null, null)
        val openMs = ms(start)
        try {
            Log.i("dayplan", "perf: open ${"%.1f".format(openMs)} ms (OpenMillis ${core.openMillis})")
            measure?.invoke(core) ?: openMs
        } finally {
            core.close()
        }
    }

    // AC-21: with 10,000 tasks the core opens and loads in ≤ 100 ms (median of 5).
    @Test
    fun ac21_openAndLoadWithin100ms() {
        val runs = timed(null)
        Log.i("dayplan", "perf: open and load, runs $runs ms, median ${median(runs)} ms")
        assertTrue("open and load median ${median(runs)} ms (runs $runs), want ≤ 100 ms", median(runs) <= 100.0)
    }

    // AC-21: the first 500-task GetSnapshot page through connect-kotlin takes ≤ 50 ms (median of 5).
    @Test
    fun ac21_firstSnapshotPageWithin50ms() {
        val runs = timed { core ->
            val client = PlannerServiceClient(
                ProtocolClient(
                    BridgeHttpClient(GoTransport(core)),
                    ProtocolClientConfig(
                        host = "http://dayplan.local",
                        serializationStrategy = GoogleJavaLiteProtobufStrategy(),
                        networkProtocol = NetworkProtocol.CONNECT,
                    ),
                ),
            )
            val req = GetSnapshotRequest.newBuilder().setFrom(day()).setTo(day()).setPageSize(PAGE).build()
            val start = System.nanoTime()
            val page = runBlocking { client.getSnapshot(req).getOrThrow() }
            ms(start).also { assertEquals("the first page's size", PAGE, page.tasksCount) }
        }
        Log.i("dayplan", "perf: first $PAGE-task page, runs $runs ms, median ${median(runs)} ms")
        assertTrue("first page median ${median(runs)} ms (runs $runs), want ≤ 50 ms", median(runs) <= 50.0)
    }
}
