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

import com.connectrpc.StreamResult
import com.connectrpc.http.Cancelable
import com.connectrpc.http.HTTPClientInterface
import com.connectrpc.http.HTTPRequest
import com.connectrpc.http.HTTPResponse
import com.connectrpc.http.Stream
import com.connectrpc.http.UnaryHTTPRequest
import okio.Buffer
import java.util.concurrent.ExecutorService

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
    override fun unary(request: UnaryHTTPRequest, onResult: (HTTPResponse) -> Unit): Cancelable = TODO()

    override fun stream(
        request: HTTPRequest,
        duplex: Boolean,
        onResult: suspend (StreamResult<Buffer>) -> Unit,
    ): Stream = TODO()

    companion object {
        /** The executor the core's calls run on: daemon threads named "dayplan-core". */
        fun coreExecutor(): ExecutorService = TODO()
    }
}
