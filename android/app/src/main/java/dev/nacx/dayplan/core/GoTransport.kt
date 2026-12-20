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

import dev.nacx.dayplan.bridge.Core

/** [Transport] over the gomobile core. */
class GoTransport(private val core: Core) : Transport {
    override fun call(method: String, path: String, headers: String, body: ByteArray): TransportResponse = TODO()

    override fun startStream(
        method: String,
        path: String,
        headers: String,
        body: ByteArray,
        listener: TransportListener,
    ): StreamHandle = TODO()
}
