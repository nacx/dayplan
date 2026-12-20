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

package dev.nacx.dayplan.sync

import android.Manifest
import androidx.camera.core.Preview
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.junit4.ComposeTestRule
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.lifecycle.LifecycleOwner
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import com.connectrpc.getOrThrow
import dev.nacx.dayplan.app
import dev.nacx.dayplan.awaitReady
import dev.nacx.dayplan.proto.dayplan.v1.GetSyncStatusRequest
import dev.nacx.dayplan.proto.dayplan.v1.ResetSyncRequest
import dev.nacx.dayplan.proto.dayplan.v1.SyncState
import dev.nacx.dayplan.shell.MainActivity
import dev.nacx.dayplan.today.waitFor
import dev.nacx.dayplan.ui.theme.DayplanTheme
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith

/** Scanning with a fake camera (codes the test sends), against the host test peer: AC-4, AC-5, AC-7. */
@RunWith(AndroidJUnit4::class)
class ScanTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    /** A camera the test drives: what it "reads", and whether anything collects it. */
    private class FakeCamera : QrSource {
        val codes = MutableSharedFlow<String>(extraBufferCapacity = 4)
        override fun codes(owner: LifecycleOwner, preview: Preview.SurfaceProvider?): Flow<String> = codes
        val active: Int get() = codes.subscriptionCount.value
    }

    private val camera = FakeCamera()
    private lateinit var real: QrSource

    @Before
    fun setUp() = runBlocking<Unit> {
        Peer.grantLocalNetwork()
        InstrumentationRegistry.getInstrumentation().uiAutomation.grantRuntimePermission(app().packageName, Manifest.permission.CAMERA)
        real = app().qrSource
        app().qrSource = camera
        awaitReady().sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow()
    }

    @After
    fun tearDown() = runBlocking<Unit> {
        app().qrSource = real
        awaitReady().sync.resetSync(ResetSyncRequest.getDefaultInstance()).getOrThrow()
    }

    private fun state(): SyncState = runBlocking { awaitReady().sync.getSyncStatus(GetSyncStatusRequest.getDefaultInstance()).getOrThrow().status.state }

    private fun ComposeTestRule.count(tag: String) = onAllNodes(hasTestTag(tag), useUnmergedTree = true).fetchSemanticsNodes().size

    private fun openScan() {
        compose.waitFor("the sync entry") { compose.count(SyncTags.ENTRY) == 1 }
        compose.onNodeWithTag(SyncTags.ENTRY).performClick()
        assertEquals("no camera before Scan", 0, camera.active)
        compose.onNodeWithTag(SyncTags.SCAN).performClick()
        compose.waitFor("the viewfinder") { compose.count(ScanTags.VIEWFINDER) == 1 && camera.active == 1 }
    }

    // AC-4: a QR holding a pairing link pairs the phone without further input, and the camera is
    // released once it is read.
    @Test
    fun ac4_scanningPairs() {
        ActivityScenario.launch(MainActivity::class.java).use {
            openScan()
            camera.codes.tryEmit(Peer.link())
            compose.waitFor("the paired page", 10_000) { compose.count(SyncTags.NOW) == 1 }
            assertEquals("the camera is released", 0, camera.active)
        }
    }

    // AC-5: another QR says it isn't a dayplan code, keeps scanning, and makes no join call.
    @Test
    fun ac5_anotherQrKeepsScanning() {
        ActivityScenario.launch(MainActivity::class.java).use {
            openScan()
            camera.codes.tryEmit("https://example.com")
            compose.waitFor("the notice") { compose.count(ScanTags.NOTICE) == 1 }
            compose.onNodeWithText(QR_NOT_DAYPLAN).assertExists()
            assertEquals("still scanning", 1, camera.active)
            assertEquals(SyncState.SYNC_STATE_UNPAIRED, state())
        }
    }

    // AC-7: the camera runs only while the viewfinder shows: not on the page, not after Cancel.
    @Test
    fun ac7_cameraOnlyWhileScanning() {
        ActivityScenario.launch(MainActivity::class.java).use {
            openScan()
            compose.onNodeWithText("Cancel").performClick()
            compose.waitFor("the camera released after Cancel") { camera.active == 0 && compose.count(SyncTags.SCAN) == 1 }
        }
    }
}

/** The camera-denied state of the viewfinder (AC-6; the real denial is a manual check). */
@RunWith(AndroidJUnit4::class)
class CameraDeniedTest {
    @get:Rule
    val compose = createComposeRule()

    @Test
    fun ac6_deniedOffersPasteAndSettings() {
        var pasted = 0
        var settings = 0
        val none = QrSource { _, _ -> MutableSharedFlow() }
        compose.setContent {
            DayplanTheme {
                QrScanner(Pairing(mode = Pairing.Mode.SCAN, cameraDenied = CameraDenied.PERMANENTLY), none, {}, {}, { pasted++ }, { settings++ })
            }
        }
        compose.onNodeWithTag(ScanTags.DENIED).assertExists()
        compose.onNodeWithTag(ScanTags.VIEWFINDER).assertDoesNotExist()
        compose.onNodeWithText("Paste link").performClick()
        compose.onNodeWithTag(ScanTags.SETTINGS).performClick()
        compose.runOnIdle { assertEquals(1 to 1, pasted to settings) }
    }

    @Test
    fun ac6_deniedOnceOffersPasteOnly() {
        compose.setContent {
            DayplanTheme { QrScanner(Pairing(mode = Pairing.Mode.SCAN, cameraDenied = CameraDenied.DENIED), { _, _ -> MutableSharedFlow() }, {}, {}, {}, {}) }
        }
        compose.onNodeWithText("Paste link").assertExists()
        compose.onNodeWithTag(ScanTags.SETTINGS).assertDoesNotExist()
    }
}
