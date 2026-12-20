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

import androidx.test.ext.junit.runners.AndroidJUnit4
import com.connectrpc.Code
import com.connectrpc.ConnectException
import com.connectrpc.ResponseMessage
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.proto.dayplan.v1.AddTaskRequest
import dev.nacx.dayplan.proto.dayplan.v1.GetSnapshotRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchChangesRequest
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class GeneratedClientTest {
    // AC-14: the generated PlannerService client over BridgeHttpClient, on the Application's
    // core: a unary AddTask then GetSnapshot succeed.
    @Test
    fun ac14_unaryCallsSucceed() = runBlocking {
        val planner = awaitReady().planner
        val task = planner.add("Unary through the bridge")
        assertTrue("AddTask returned no task ID", task.id.isNotEmpty())
        val snapshot = planner.getSnapshot(GetSnapshotRequest.newBuilder().setFrom(day()).setTo(day()).build()).getOrThrow()
        assertNotNull("GetSnapshot lacks the added task", snapshot.tasksList.find { it.id == task.id })
    }

    // AC-14: a server stream (WatchChanges) delivers the baseline, then a live change, and is
    // cancelled.
    @Test
    fun ac14_serverStreamSucceeds() = runBlocking {
        val planner = awaitReady().planner
        val stream = planner.watchChanges()
        stream.sendAndClose(WatchChangesRequest.getDefaultInstance()).getOrThrow()
        val messages = stream.responseChannel()

        val baseline = withTimeout(SOON_MS) { messages.receive() }
        assertEquals("the first message is not the baseline", "", baseline.originClientId)

        val task = planner.add("Streamed")
        withTimeout(SOON_MS) {
            while (true) {
                val ev = messages.receive()
                if (ev.upsertedList.any { it.id == task.id }) break
            }
        }

        stream.receiveClose()
        withTimeout(SOON_MS) {
            try {
                for (ignored in messages) {
                    // drains whatever the core sent before the cancel
                }
            } catch (e: ConnectException) {
                // connect-kotlin closes a cancelled stream's channel with CANCELED.
                assertEquals("the stream's end after the cancel", Code.CANCELED, e.code)
            }
        }
        assertTrue("the stream is not closed after the cancel", stream.isReceiveClosed())
    }

    // AC-14: a Connect error (an empty title) surfaces as a connect-kotlin ConnectException with
    // code INVALID_ARGUMENT.
    @Test
    fun ac14_connectErrorsSurfaceAsConnectExceptions() = runBlocking {
        val planner = awaitReady().planner
        val res = planner.addTask(AddTaskRequest.newBuilder().setClientId(ME).setTitle("").build())
        when (res) {
            is ResponseMessage.Failure -> assertEquals(Code.INVALID_ARGUMENT, res.cause.code)
            is ResponseMessage.Success -> fail("AddTask with an empty title succeeded: ${res.message}")
        }
        try {
            res.getOrThrow()
            fail("getOrThrow didn't throw")
        } catch (e: ConnectException) {
            assertEquals(Code.INVALID_ARGUMENT, e.code)
        }
    }
}
