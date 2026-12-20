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


package dev.nacx.dayplan.core

import com.connectrpc.Code
import com.connectrpc.ProtocolClientConfig
import com.connectrpc.extensions.GoogleJavaLiteProtobufStrategy
import com.connectrpc.impl.ProtocolClient
import com.connectrpc.protocols.NetworkProtocol
import dev.nacx.dayplan.bridge.Bridge
import dev.nacx.dayplan.proto.dayplan.v1.GetPendingCountRequest
import dev.nacx.dayplan.proto.dayplan.v1.GetPendingCountResponse
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClient
import dev.nacx.dayplan.proto.dayplan.v1.WatchPendingCountRequest
import dev.nacx.dayplan.proto.dayplan.v1.WatchPendingCountResponse
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

class BridgeHttpClientTest {
    private fun planner(t: Transport) = PlannerServiceClient(
        ProtocolClient(
            BridgeHttpClient(t),
            ProtocolClientConfig(
                host = "http://dayplan.local",
                serializationStrategy = GoogleJavaLiteProtobufStrategy(),
                networkProtocol = NetworkProtocol.CONNECT,
            ),
        ),
    )

    @Test
    fun unaryRunsOffTheCallersThread() = runBlocking {
        var seenHeaders = ""
        val t = FakeTransport(unary = { _, headers, _ ->
            seenHeaders = headers
            TransportResponse(200, "Content-Type: application/proto\n", GetPendingCountResponse.newBuilder().setCount(3).build().toByteArray())
        })
        val resp = planner(t).getPendingCount(GetPendingCountRequest.getDefaultInstance())
        assertEquals(3, resp.success { it.message.count })
        assertEquals(listOf("/dayplan.v1.PlannerService/GetPendingCount"), t.paths)
        assertEquals(listOf("dayplan-core"), t.threads)
        assertTrue(seenHeaders, seenHeaders.startsWith("Content-Type: application/proto\n"))
    }

    @Test
    fun aClosedCoreIsUnavailable() = runBlocking {
        val t = FakeTransport(unary = { _, _, _ -> throw Exception(Bridge.ErrClosedMessage) })
        val resp = planner(t).getPendingCount(GetPendingCountRequest.getDefaultInstance())
        assertEquals(Code.UNAVAILABLE, resp.failure { it.cause.code })
    }

    @Test
    fun aConnectErrorResponseIsAConnectError() = runBlocking {
        val t = FakeTransport(unary = { _, _, _ ->
            TransportResponse(400, "Content-Type: application/json\n", """{"code":"invalid_argument","message":"title: empty"}""".toByteArray())
        })
        val resp = planner(t).getPendingCount(GetPendingCountRequest.getDefaultInstance())
        assertEquals(Code.INVALID_ARGUMENT, resp.failure { it.cause.code })
    }

    @Test
    fun streamChunksAreReframedPerEnvelope() = runBlocking {
        val m1 = envelope(WatchPendingCountResponse.newBuilder().setCount(1).build())
        val m2 = envelope(WatchPendingCountResponse.newBuilder().setCount(2).build())
        val all = m1 + m2 + endOfStream()
        val t = FakeTransport(stream = { _, l ->
            Thread {
                l.onHeaders(200, "Content-Type: application/connect+proto\n")
                // Split mid-prefix, mid-payload, and merge the rest.
                l.onData(all.copyOfRange(0, 3))
                l.onData(all.copyOfRange(3, m1.size + 2))
                l.onData(all.copyOfRange(m1.size + 2, all.size))
                l.onEnd("", "")
            }.start()
            StreamHandle {}
        })
        val stream = planner(t).watchPendingCount()
        stream.sendAndClose(WatchPendingCountRequest.getDefaultInstance())
        val counts = mutableListOf<Int>()
        withTimeout(5_000) {
            for (m in stream.responseChannel()) counts += m.count
        }
        assertEquals(listOf(1, 2), counts)
    }

    @Test
    fun headerLines() {
        val h = BridgeHttpClient.decodeHeaders("Content-Type: a\nX-Note: a: b\nx-note: c\nno colon\n")
        assertEquals(listOf("a"), h["content-type"])
        assertEquals(listOf("a: b", "c"), h["x-note"])
        assertEquals(2, h.size)
    }

    @Test
    fun framerEndErrors() = runBlocking {
        val results = mutableListOf<com.connectrpc.StreamResult<okio.Buffer>>()
        val f = BridgeHttpClient.Framer { results += it }
        f.onHeaders(404, "")
        f.onEnd("", "")
        val c = results.last() as com.connectrpc.StreamResult.Complete
        assertEquals(Code.UNIMPLEMENTED, c.cause?.let { (it as com.connectrpc.ConnectException).code })
        val g = BridgeHttpClient.Framer { results += it }
        g.onEnd("", "internal error")
        assertEquals(Code.INTERNAL_ERROR, ((results.last() as com.connectrpc.StreamResult.Complete).cause as com.connectrpc.ConnectException).code)
    }

    @Test
    fun cancellingWithMessagesPendingReleasesTheProducer() = runBlocking {
        // More messages than connect-kotlin's channel holds, none read: the producer's sends suspend.
        val producerDone = CountDownLatch(1)
        val t = FakeTransport(stream = { _, l ->
            Thread {
                l.onHeaders(200, "Content-Type: application/connect+proto\n")
                for (c in 1..5) l.onData(envelope(WatchPendingCountResponse.newBuilder().setCount(c).build()))
                l.onData(endOfStream())
                l.onEnd("", "")
                producerDone.countDown()
            }.start()
            StreamHandle {}
        })
        val stream = planner(t).watchPendingCount()
        stream.sendAndClose(WatchPendingCountRequest.getDefaultInstance())
        Thread.sleep(200)
        stream.receiveClose()
        assertTrue("the producer is still blocked after receiveClose", producerDone.await(5, TimeUnit.SECONDS))
    }
}
