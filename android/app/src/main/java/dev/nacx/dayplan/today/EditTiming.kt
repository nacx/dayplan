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
package dev.nacx.dayplan.today

import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.atomic.AtomicInteger

/**
 * In-app timing of a drop or a committed swipe, from the finger's release to the first composition
 * of the list that shows its result (AC-30's next-frame budget, read by GesturesPerfTest). Off
 * unless a test turns it on: it costs a volatile read per release and per list composition.
 */
object EditTiming {
    @Volatile var enabled = false

    @Volatile private var started = 0L

    /** Release-to-composed durations, in ms, oldest first. */
    val samples = CopyOnWriteArrayList<Double>()

    /**
     * Drops and committed swipes sent while [enabled]: a test asserts "nothing was sent" after the
     * gesture settles instead of sleeping (android-polish, after #82's no-sleeps rule).
     */
    val releases = AtomicInteger()

    /** A drop or a committed swipe was released. */
    fun released() {
        if (!enabled) return
        started = System.nanoTime()
        releases.incrementAndGet()
    }

    /** The list composed new rows: ends the timing started by the last release, if any. */
    fun composed() {
        if (!enabled) return
        val s = started
        if (s == 0L) return
        started = 0L
        samples += (System.nanoTime() - s) / 1e6
    }
}
