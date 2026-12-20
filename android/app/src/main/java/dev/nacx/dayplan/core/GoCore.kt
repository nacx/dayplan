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

import dev.nacx.dayplan.bridge.Bridge
import dev.nacx.dayplan.bridge.Core

/** [CoreHandle] over the gomobile core. */
class GoCore(private val core: Core) : CoreHandle {
    override fun startSync() = core.startSync()

    override fun stopSync() = core.stopSync()

    override fun syncOnce() = core.syncOnce()

    override fun close() = core.close()
}

/**
 * Opens the Go core at [dbPath] in the device's time [zone] (an IANA ID), logging to logcat.
 * Throws with the core's reason on failure.
 */
fun openGo(dbPath: String, deviceName: String, zone: String): Opened {
    val core = Bridge.open(dbPath, deviceName, zone, LogcatSink())
    return Opened(GoTransport(core), GoCore(core))
}
