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

/**
 * The in-process HTTP transport to the Go core (docs/adr/0028-android-shell.md). [GoTransport]
 * adapts the gomobile `Core`; tests use a fake, because gomobile classes load the native library
 * when first touched and the JVM can't.
 */
interface Transport {
    /** Serves one unary request. Headers are "Name: value" lines. Throws when the core refuses it. */
    fun call(method: String, path: String, headers: String, body: ByteArray): TransportResponse

    /** Starts a server stream; [listener] gets onHeaders once, onData per chunk, onEnd exactly once. */
    fun startStream(method: String, path: String, headers: String, body: ByteArray, listener: TransportListener): StreamHandle
}

/** A complete unary response. */
class TransportResponse(val status: Int, val headers: String, val body: ByteArray)

/** Receives a streaming response, from a core thread. */
interface TransportListener {
    fun onHeaders(status: Int, headers: String)
    fun onData(chunk: ByteArray)
    fun onEnd(trailers: String, error: String)
}

/** Cancels a stream. Idempotent and non-blocking; onEnd still follows. */
fun interface StreamHandle {
    fun cancel()
}
