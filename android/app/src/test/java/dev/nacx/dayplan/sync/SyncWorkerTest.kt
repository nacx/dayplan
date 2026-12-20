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
package dev.nacx.dayplan.sync

import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.FakeHandle
import dev.nacx.dayplan.proto.dayplan.v1.PlannerServiceClientInterface
import dev.nacx.dayplan.proto.dayplan.v1.SyncControlServiceClientInterface
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.lang.reflect.Proxy

/** The background run's decisions (AC-19, AC-20, AC-21). */
class SyncWorkerTest {
    private inline fun <reified T> unused(): T =
        Proxy.newProxyInstance(T::class.java.classLoader, arrayOf(T::class.java)) { _, _, _ -> error("unused") } as T

    private val ready = CoreState.Ready(unused<PlannerServiceClientInterface>(), unused<SyncControlServiceClientInterface>(), FakeHandle())

    @Test
    fun runsOnlyWithAReadyCoreInTheBackground() {
        assertEquals(BackgroundRun.NOT_READY, backgroundRun(null, false))
        assertEquals(BackgroundRun.NOT_READY, backgroundRun(CoreState.Starting, false))
        assertEquals(BackgroundRun.NOT_READY, backgroundRun(CoreState.Failed("x"), false))
        assertEquals(BackgroundRun.IN_FOREGROUND, backgroundRun(ready, true))
        assertEquals(BackgroundRun.SYNC, backgroundRun(ready, false))
    }

    @Test
    fun onlyARemovedDeviceCancelsTheJob() {
        val unauthorized = "sync device not authorized"
        assertTrue(cancelsTheJob(unauthorized, unauthorized))
        assertFalse(cancelsTheJob(null, unauthorized))
        assertFalse(cancelsTheJob("sync pass timed out", unauthorized))
        assertFalse(cancelsTheJob("worker unreachable: x", unauthorized))
    }
}
