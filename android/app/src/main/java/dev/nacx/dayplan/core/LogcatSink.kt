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

import dev.nacx.dayplan.bridge.LogSink

/** The core's log lines, to logcat under [TAG] at the slog level's priority. */
class LogcatSink : LogSink {
    override fun log(level: Long, message: String): Unit = TODO()

    companion object {
        /** The logcat tag of every dayplan line, Go's and Kotlin's. */
        const val TAG = "dayplan"
    }
}
