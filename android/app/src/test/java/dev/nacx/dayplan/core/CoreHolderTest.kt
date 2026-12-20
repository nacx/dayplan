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

import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

@OptIn(ExperimentalCoroutinesApi::class)
class CoreHolderTest {
    private val dir = File("/tmp/dayplan-test")

    @Test
    fun opensOnceAndIsIdempotent() = runTest {
        val d = StandardTestDispatcher(testScheduler)
        val paths = mutableListOf<String>()
        val h = CoreHolder({ dir }, "Pixel", TestScope(d), d) { path, name, _ ->
            paths += "$path|$name"
            Opened(FakeTransport(), FakeHandle())
        }
        assertEquals(CoreState.Starting, h.state.value)
        h.ensureOpen()
        h.ensureOpen() // while opening
        advanceUntilIdle()
        h.ensureOpen() // while ready
        advanceUntilIdle()
        assertTrue(h.state.value is CoreState.Ready)
        assertEquals(1, h.opens)
        assertEquals(listOf("/tmp/dayplan-test/dayplan.db|Pixel"), paths)
    }

    @Test
    fun aFailedOpenIsReportedAndRetried() = runTest {
        val d = StandardTestDispatcher(testScheduler)
        var fail = true
        val h = CoreHolder({ dir }, "", TestScope(d), d) { _, _, _ ->
            if (fail) throw Exception("file is not a database")
            Opened(FakeTransport(), FakeHandle())
        }
        h.ensureOpen()
        advanceUntilIdle()
        assertEquals(CoreState.Failed("file is not a database"), h.state.value)
        fail = false
        h.ensureOpen()
        advanceUntilIdle()
        assertTrue(h.state.value is CoreState.Ready)
        assertEquals(2, h.opens)
    }

    @Test
    fun aFailureWithoutAMessageStillHasAReason() = runTest {
        val d = StandardTestDispatcher(testScheduler)
        val h = CoreHolder({ dir }, "", TestScope(d), d) { _, _, _ -> throw IllegalStateException() }
        h.ensureOpen()
        advanceUntilIdle()
        assertEquals(CoreState.Failed("IllegalStateException"), h.state.value)
    }

    @Test
    fun theDirectoryIsResolvedOnTheIoDispatcher() = runTest {
        val d = StandardTestDispatcher(testScheduler)
        var resolved = false
        val h = CoreHolder({ resolved = true; dir }, "", TestScope(d), d) { _, _, _ -> Opened(FakeTransport(), FakeHandle()) }
        h.ensureOpen()
        assertEquals(false, resolved) // not on the caller's thread
        advanceUntilIdle()
        assertEquals(true, resolved)
    }

    // connect-kotlin's default 10 s timeout would cut a watch stream every 10 s.
    @Test
    fun streamsHaveNoTimeoutAndUnaryCallsDo() {
        val oracle = CoreHolder.clientConfig().timeoutOracle
        fun spec(type: com.connectrpc.StreamType) =
            com.connectrpc.MethodSpec("/dayplan.v1.PlannerService/WatchDay", String::class, String::class, type)
        org.junit.Assert.assertNull(oracle(spec(com.connectrpc.StreamType.SERVER)))
        assertEquals(CoreHolder.UNARY_TIMEOUT, oracle(spec(com.connectrpc.StreamType.UNARY)))
    }
}
