/*
 * Copyright 2026 Ignasi Barrera
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package dev.nacx.dayplan

import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.core.CoreHolder
import dev.nacx.dayplan.proto.dayplan.v1.GetSnapshotRequest
import dev.nacx.dayplan.shell.MainActivity
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File
import java.util.UUID

@RunWith(AndroidJUnit4::class)
class OneCoreTest {
    // AC-13: recreating the activity (a configuration change) doesn't open the core again: one
    // open per process.
    @Test
    fun ac13_recreatingTheActivityDoesNotReopenTheCore() {
        val holder = app().core
        runBlocking { awaitReady(holder) }
        assertEquals("opens before the activity", 1, holder.opens)

        ActivityScenario.launch(MainActivity::class.java).use { scenario ->
            scenario.recreate()
            scenario.recreate()
        }
        ActivityScenario.launch(MainActivity::class.java).use { it.recreate() }

        assertEquals("opens after recreating and relaunching the activity", 1, holder.opens)
        runBlocking { awaitReady(holder) }
    }

    // AC-13: the database is at a fixed path in app-private storage that is kept out of backups
    // (noBackupFilesDir), and what the app adds is there for the next launch: a core opened on
    // that path, as the next launch's is, reads it.
    @Test
    fun ac13_theDatabaseIsAtAFixedAppPrivatePathAndPersists() {
        val ready = runBlocking { awaitReady() }
        val db = File(context.noBackupFilesDir, CoreHolder.DB_NAME)
        assertTrue("no database at ${db.path}", db.isFile)
        assertTrue("${db.path} is not in app-private storage", db.canonicalPath.startsWith(context.dataDir.canonicalPath))

        val title = "Persisted ${UUID.randomUUID()}"
        val task = runBlocking { ready.planner.add(title) }

        val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
        val nextLaunch = CoreHolder({ context.noBackupFilesDir }, "next launch", scope)
        try {
            nextLaunch.ensureOpen()
            val reopened = runBlocking { awaitReady(nextLaunch) }
            val tasks = runBlocking {
                reopened.planner.getSnapshot(GetSnapshotRequest.newBuilder().setFrom(day()).setTo(day()).build()).getOrThrow().tasksList
            }
            val found = tasks.find { it.id == task.id }
            assertNotNull("a core opened on ${db.path} lacks the task the app added", found)
            assertEquals(title, found!!.title)
            reopened.handle.close()
        } finally {
            scope.cancel()
        }
    }
}
