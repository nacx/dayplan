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

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.util.Collections

class EditWriterTest {
    @Test
    fun sendsInOrderOneAtATime() = runBlocking {
        val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
        val w = EditWriter(scope)
        val sent = Collections.synchronizedList(mutableListOf<Int>())
        val release = CompletableDeferred<Unit>()
        val done = CompletableDeferred<Unit>()
        var inFlight = 0
        var overlap = false
        for (i in 1..20) {
            w.submit(
                send = {
                    if (++inFlight > 1) overlap = true
                    if (i == 1) release.await()
                    sent += i
                    inFlight--
                    i.toLong()
                },
                onDone = { if (i == 20) done.complete(Unit) },
            )
        }
        release.complete(Unit)
        withTimeout(5_000) { done.await() }
        assertEquals((1..20).toList(), sent)
        assertTrue("sends overlapped", !overlap)
        scope.cancel()
    }

    @Test
    fun aFailureReachesItsCallbackAndTheNextEditStillGoes() = runBlocking {
        val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
        val w = EditWriter(scope)
        val first = CompletableDeferred<Result<Long>>()
        val second = CompletableDeferred<Result<Long>>()
        w.submit({ throw IllegalStateException("boom") }) { first.complete(it) }
        w.submit({ 7L }) { second.complete(it) }
        withTimeout(5_000) {
            assertTrue(first.await().exceptionOrNull() is IllegalStateException)
            assertEquals(7L, second.await().getOrNull())
        }
        scope.cancel()
    }

    @Test
    fun keepsSendingAfterTheSubmitterIsGone() = runBlocking {
        // The writer's scope is the process's, not the screen's: a screen that submits and goes
        // away (its own scope cancelled) still gets its edit sent.
        val process = CoroutineScope(SupervisorJob() + Dispatchers.Default)
        val screen = CoroutineScope(SupervisorJob())
        val w = EditWriter(process)
        val sent = CompletableDeferred<Long>()
        w.submit({ 1L }) { sent.complete(it.getOrThrow()) }
        screen.cancel()
        assertEquals(1L, withTimeout(5_000) { sent.await() })
        process.cancel()
    }
}
