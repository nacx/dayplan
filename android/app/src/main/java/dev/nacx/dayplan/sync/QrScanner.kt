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

import androidx.camera.view.PreviewView
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.lifecycle.compose.LocalLifecycleOwner
import dev.nacx.dayplan.R

/** The viewfinder's test tags. */
object ScanTags {
    const val VIEWFINDER = "sync-viewfinder"
    const val NOTICE = "sync-scan-notice"
    const val DENIED = "sync-camera-denied"
    const val SETTINGS = "sync-camera-settings"
}

/**
 * The viewfinder, in place on the sync page: the camera's preview with a frame, the "not a dayplan
 * code" notice, and Cancel. The camera runs only while this is shown (the source's collection
 * ends when it leaves). Without the camera it says so and offers Paste link (and the app's
 * settings when the system no longer asks).
 */
@Composable
fun QrScanner(
    pairing: Pairing,
    source: QrSource,
    onCode: (String) -> Unit,
    onCancel: () -> Unit,
    onPaste: () -> Unit,
    onSettings: () -> Unit,
) {
    val denied = pairing.cameraDenied
    if (denied != null) {
        Column(verticalArrangement = Arrangement.spacedBy(12.dp), modifier = Modifier.testTag(ScanTags.DENIED)) {
            Text(stringResource(R.string.sync_camera_denied), fontSize = 15.sp, lineHeight = 22.sp, color = MaterialTheme.colorScheme.onBackground)
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                PrimaryButton(stringResource(R.string.sync_paste), onPaste)
                if (denied == CameraDenied.PERMANENTLY) {
                    TonalButton(stringResource(R.string.sync_camera_settings), onSettings, Modifier.testTag(ScanTags.SETTINGS))
                }
            }
        }
        return
    }
    val context = LocalContext.current
    val owner = LocalLifecycleOwner.current
    val view = remember { PreviewView(context).apply { scaleType = PreviewView.ScaleType.FILL_CENTER } }
    LaunchedEffect(source) { source.codes(owner, view.surfaceProvider).collect(onCode) }
    Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Box(
            modifier = Modifier.fillMaxWidth().aspectRatio(1f).clip(RoundedCornerShape(16.dp)).background(Color(0xFF0B0B0C))
                .testTag(ScanTags.VIEWFINDER),
            contentAlignment = Alignment.Center,
        ) {
            AndroidView(factory = { view }, modifier = Modifier.fillMaxSize())
            Box(Modifier.fillMaxSize(0.64f).border(3.dp, Color.White, RoundedCornerShape(14.dp)))
            if (pairing.scanNotice) {
                Text(
                    QR_NOT_DAYPLAN,
                    color = Color.White,
                    fontSize = 12.5.sp,
                    modifier = Modifier.align(Alignment.TopCenter).padding(10.dp).fillMaxWidth()
                        .background(Color(0xE0141416), RoundedCornerShape(8.dp)).padding(horizontal = 10.dp, vertical = 8.dp)
                        .semantics { liveRegion = LiveRegionMode.Polite }.testTag(ScanTags.NOTICE),
                )
            }
            Text(
                stringResource(R.string.sync_scan_point),
                color = Color.White.copy(alpha = 0.85f),
                fontSize = 12.5.sp,
                textAlign = TextAlign.Center,
                modifier = Modifier.align(Alignment.BottomCenter).padding(10.dp),
            )
        }
        TonalButton(stringResource(R.string.sync_cancel), onCancel)
    }
}
