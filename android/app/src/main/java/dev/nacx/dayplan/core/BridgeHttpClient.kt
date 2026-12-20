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
import com.connectrpc.ConnectException
import com.connectrpc.Headers
import com.connectrpc.StreamResult
import com.connectrpc.http.Cancelable
import com.connectrpc.http.HTTPClientInterface
import com.connectrpc.http.HTTPRequest
import com.connectrpc.http.HTTPResponse
import com.connectrpc.http.Stream
import com.connectrpc.http.UnaryHTTPRequest
import dev.nacx.dayplan.bridge.Bridge
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.runBlocking
import okio.Buffer
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors

/**
 * A connect-kotlin HTTP client that hands every request to the Go core in this process instead of
 * the network (docs/adr/0028-android-shell.md). The generated clients work unchanged on top of it.
 * The core never runs on the caller's thread, and stream chunks are re-framed into one message per
 * Connect envelope.
 */
class BridgeHttpClient(
    private val transport: Transport,
    private val executor: ExecutorService = coreExecutor(),
) : HTTPClientInterface {
    override fun unary(request: UnaryHTTPRequest, onResult: (HTTPResponse) -> Unit): Cancelable {
        val body = request.message.copy().readByteArray()
        val future = executor.submit {
            val result = try {
                val resp = transport.call(request.httpMethod.string, request.url.encodedPath, encodeHeaders(request), body)
                HTTPResponse(resp.status, decodeHeaders(resp.headers), Buffer().write(resp.body), emptyMap())
            } catch (e: Exception) {
                HTTPResponse(null, emptyMap(), Buffer(), emptyMap(), refused(e))
            }
            onResult(result)
        }
        return { future.cancel(true) }
    }

    override fun stream(
        request: HTTPRequest,
        duplex: Boolean,
        onResult: suspend (StreamResult<Buffer>) -> Unit,
    ): Stream {
        // dayplan has no client or bidi streams: the request is one message, sent before the
        // response starts, so buffer it and start the call when the send side closes.
        val pending = Buffer()
        // Cancelled when the consumer closes, so a delivery suspended on a full channel returns
        // and the core's stream can end (connect-kotlin's close doesn't abort a pending send).
        val job = Job()
        var handle: StreamHandle? = null
        var cancelled = false
        val lock = Any()
        return Stream(
            onSend = { buf ->
                synchronized(lock) { pending.writeAll(buf) }
                Result.success(Unit)
            },
            onSendClose = {
                val body = synchronized(lock) { pending.readByteArray() }
                executor.execute {
                    try {
                        val h = transport.startStream(
                            "POST", request.url.encodedPath, encodeHeaders(request), body, Framer(job, onResult),
                        )
                        val cancelNow = synchronized(lock) {
                            handle = h
                            cancelled
                        }
                        if (cancelNow) h.cancel()
                    } catch (e: Exception) {
                        deliver(job) { onResult(StreamResult.Complete(refused(e))) }
                    }
                }
            },
            onReceiveClose = {
                val h = synchronized(lock) {
                    cancelled = true
                    job.cancel()
                    handle
                }
                h?.cancel()
            },
        )
    }

    /**
     * Turns the core's flushed chunks into one [StreamResult.Message] per Connect envelope. Each
     * delivery blocks the core's stream until the consumer takes it, unless [job] is cancelled.
     */
    internal class Framer(
        private val job: Job = Job(),
        private val onResult: suspend (StreamResult<Buffer>) -> Unit,
    ) : TransportListener {
        private val buf = Buffer()
        private var status = 0

        override fun onHeaders(status: Int, headers: String) {
            this.status = status
            deliver(job) { onResult(StreamResult.Headers(decodeHeaders(headers))) }
        }

        override fun onData(chunk: ByteArray) {
            buf.write(chunk)
            while (buf.size >= ENVELOPE_PREFIX) {
                val len = buf.peek().apply { readByte() }.readInt().toLong() and 0xffffffffL
                if (buf.size < ENVELOPE_PREFIX + len) break
                val envelope = Buffer().apply { write(buf, ENVELOPE_PREFIX + len) }
                deliver(job) { onResult(StreamResult.Message(envelope)) }
            }
        }

        override fun onEnd(trailers: String, error: String) {
            val cause = when {
                error.isNotEmpty() -> ConnectException(Code.INTERNAL_ERROR, error)
                status != 0 && status != 200 -> ConnectException(Code.fromHTTPStatus(status), "HTTP status $status")
                else -> null
            }
            deliver(job) { onResult(StreamResult.Complete(cause, decodeHeaders(trailers))) }
        }
    }

    companion object {
        /**
         * Runs [block] on the core's thread until it completes or [job] is cancelled; a cancelled
         * delivery is dropped, never thrown back into the gomobile callback.
         */
        internal fun deliver(job: Job, block: suspend () -> Unit) {
            if (!job.isActive) return
            try {
                runBlocking(job) { block() }
            } catch (_: CancellationException) {
                // The consumer closed the stream: nothing left to deliver to.
            }
        }

        /** A Connect envelope's prefix: one flags byte and a 4-byte big-endian length. */
        private const val ENVELOPE_PREFIX = 5L

        /** The executor the core's calls run on: daemon threads named "dayplan-core". */
        fun coreExecutor(): ExecutorService = Executors.newCachedThreadPool { r ->
            Thread(r, "dayplan-core").apply { isDaemon = true }
        }

        /** The error for a request the core refused: UNAVAILABLE once it is closed. */
        internal fun refused(e: Exception): ConnectException =
            if (e.message == Bridge.ErrClosedMessage) {
                ConnectException(Code.UNAVAILABLE, e.message, e)
            } else {
                ConnectException(Code.UNKNOWN, e.message, e)
            }

        /** The request's headers as "Name: value" lines, Content-Type first. */
        internal fun encodeHeaders(request: HTTPRequest): String = buildString {
            append("Content-Type: ").append(request.contentType).append('\n')
            for ((k, vs) in request.headers) for (v in vs) append(k).append(": ").append(v).append('\n')
        }

        /** "Name: value" lines as connect-kotlin headers (lower-case names); a value may contain ": ". */
        internal fun decodeHeaders(lines: String): Headers = lines.lineSequence()
            .mapNotNull { line ->
                val i = line.indexOf(':')
                if (i <= 0) null else line.substring(0, i).trim().lowercase() to line.substring(i + 1).trim()
            }
            .groupBy({ it.first }, { it.second })
    }
}
