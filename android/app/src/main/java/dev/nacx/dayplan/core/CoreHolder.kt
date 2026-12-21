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

import android.util.Log
import com.connectrpc.ProtocolClientConfig
import com.connectrpc.StreamType
import com.connectrpc.extensions.GoogleJavaLiteProtobufStrategy
import com.connectrpc.impl.ProtocolClient
import com.connectrpc.protocols.NetworkProtocol
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClient
import dev.nacx.dayplan.proto.dayplan.v1.SyncControlServiceClient
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch
import java.io.File
import java.time.ZoneId
import kotlin.time.Duration.Companion.seconds

/**
 * Holds the process's one core. [ensureOpen] is idempotent: it opens the core on [io] the first
 * time, and again only after a failure (a cached process doesn't re-run Application.onCreate, so
 * the activity calls it too). [open] is the only place that touches the gomobile AAR.
 */
class CoreHolder(
    private val dbDir: () -> File,
    private val deviceName: String,
    private val scope: CoroutineScope,
    private val io: CoroutineDispatcher = Dispatchers.IO,
    private val open: (dbPath: String, deviceName: String, zone: String) -> Opened = ::openGo,
) {
    private val mutableState = MutableStateFlow<CoreState>(CoreState.Starting)
    private var opening = false
    private var started = false
    private var openCount = 0

    /** The process's edit writer: every screen's edits go through it, in order (ADR 0041). */
    val writer: EditWriter = EditWriter(scope)

    /** The core's state; starts as [CoreState.Starting]. */
    val state: StateFlow<CoreState> get() = mutableState

    /** How many times the core was really opened in this process. */
    val opens: Int get() = synchronized(this) { openCount }

    /** Opens the core unless it is open or opening. */
    fun ensureOpen() {
        synchronized(this) {
            if (opening || (started && mutableState.value !is CoreState.Failed)) return
            opening = true
            started = true
            openCount++
            mutableState.value = CoreState.Starting
        }
        scope.launch(io) {
            val next = try {
                val path = File(dbDir(), DB_NAME).path
                // Go's local zone is UTC on Android: the core takes the device's (ADR 0039).
                val opened = open(path, deviceName, ZoneId.systemDefault().id)
                Log.i(LogcatSink.TAG, "core ready")
                ready(opened)
            } catch (e: Exception) {
                val reason = e.message ?: e.javaClass.simpleName
                Log.e(LogcatSink.TAG, "core failed: $reason")
                CoreState.Failed(reason)
            }
            synchronized(this@CoreHolder) {
                opening = false
                mutableState.value = next
            }
        }
    }

    private fun ready(opened: Opened): CoreState.Ready {
        val client = ProtocolClient(BridgeHttpClient(opened.transport), clientConfig())
        return CoreState.Ready(PlannerServiceClient(client), SyncControlServiceClient(client), opened.handle)
    }

    companion object {
        /** A unary call to the in-process core that takes this long has failed. */
        val UNARY_TIMEOUT = 10.seconds

        /**
         * The generated clients' config. connect-kotlin times out every call after 10 s by default,
         * streams included: a watch stream (WatchDay) would be cut and reopened every 10 s. Streams
         * get no timeout; they end when their collector stops.
         */
        fun clientConfig() = ProtocolClientConfig(
            host = HOST,
            serializationStrategy = GoogleJavaLiteProtobufStrategy(),
            networkProtocol = NetworkProtocol.CONNECT,
            timeoutOracle = { spec -> if (spec.streamType == StreamType.UNARY) UNARY_TIMEOUT else null },
        )

        /** The database's file name inside the holder's directory. */
        const val DB_NAME = "dayplan.db"

        /** The host every request names; nothing is dialled (the bridge is in process). */
        private const val HOST = "http://dayplan.local"
    }
}
