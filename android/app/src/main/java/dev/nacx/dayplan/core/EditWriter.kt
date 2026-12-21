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

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.launch

/**
 * Sends edits to the core one at a time, in submit order, off the main thread (ADR 0041). It is
 * owned by [CoreHolder] and runs in its process-lifetime scope, so edits already submitted are
 * still sent when the screen that made them goes away; a late [submit] callback then only touches
 * that screen's discarded state.
 */
class EditWriter(
    private val scope: CoroutineScope,
    private val dispatcher: CoroutineDispatcher = Dispatchers.Default,
) {
    private class Job(val send: suspend () -> Long, val onDone: (Result<Long>) -> Unit)

    private val queue = Channel<Job>(Channel.UNLIMITED)
    private var started = false

    /**
     * Queues [send] behind every edit submitted before it. [send] calls the core and returns the
     * answer's revision; [onDone] gets that revision, or the failure [send] threw.
     */
    fun submit(send: suspend () -> Long, onDone: (Result<Long>) -> Unit) {
        synchronized(this) {
            if (!started) {
                started = true
                scope.launch(dispatcher) { drain() }
            }
            queue.trySend(Job(send, onDone))
        }
    }

    private suspend fun drain() {
        for (job in queue) {
            val result = try {
                Result.success(job.send())
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Result.failure(e)
            }
            job.onDone(result)
        }
    }
}
