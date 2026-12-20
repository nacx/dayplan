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

import android.content.Context
import android.util.Log
import androidx.camera.core.CameraSelector
import androidx.camera.core.ImageAnalysis
import androidx.camera.core.Preview
import androidx.camera.lifecycle.ProcessCameraProvider
import androidx.core.content.ContextCompat
import androidx.lifecycle.LifecycleOwner
import com.google.zxing.BarcodeFormat
import com.google.zxing.BinaryBitmap
import com.google.zxing.DecodeHintType
import com.google.zxing.NotFoundException
import com.google.zxing.PlanarYUVLuminanceSource
import com.google.zxing.ReaderException
import com.google.zxing.common.HybridBinarizer
import com.google.zxing.qrcode.QRCodeReader
import dev.nacx.dayplan.core.LogcatSink
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow
import java.util.concurrent.Executors

private val HINTS = mapOf(
    DecodeHintType.POSSIBLE_FORMATS to listOf(BarcodeFormat.QR_CODE),
    DecodeHintType.TRY_HARDER to true,
)

/**
 * The text of the QR code in a grayscale frame ([luma]: [width] × [height] bytes, rows [rowStride]
 * apart), or null when none is readable. On device, in memory only (ZXing, no Google services).
 */
fun decodeQr(luma: ByteArray, width: Int, height: Int, rowStride: Int = width): String? {
    val source = PlanarYUVLuminanceSource(luma, rowStride, height, 0, 0, width, height, false)
    return try {
        QRCodeReader().decode(BinaryBitmap(HybridBinarizer(source)), HINTS).text
    } catch (e: NotFoundException) {
        null
    } catch (e: ReaderException) {
        null
    }
}

/** The back camera through CameraX: a preview and an analyzer decoding each latest frame. */
class CameraQrSource(private val context: Context) : QrSource {
    override fun codes(owner: LifecycleOwner, preview: Preview.SurfaceProvider?): Flow<String> = callbackFlow {
        val executor = Executors.newSingleThreadExecutor()
        val future = ProcessCameraProvider.getInstance(context)
        var provider: ProcessCameraProvider? = null
        val analysis = ImageAnalysis.Builder().setBackpressureStrategy(ImageAnalysis.STRATEGY_KEEP_ONLY_LATEST).build()
        analysis.setAnalyzer(executor) { image ->
            image.use {
                val plane = it.planes[0]
                val bytes = ByteArray(plane.buffer.remaining()).also { b -> plane.buffer.get(b) }
                decodeQr(bytes, it.width, it.height, plane.rowStride)?.let { text -> trySend(text) }
            }
        }
        val shown = Preview.Builder().build().also { p -> preview?.let(p::setSurfaceProvider) }
        // Set on the main thread when the collection ends; the provider may arrive after that
        // (the first Scan in a process), and must not bind a camera nobody looks at.
        var closed = false
        future.addListener({
            if (closed) return@addListener
            try {
                provider = future.get().also { p ->
                    p.bindToLifecycle(owner, CameraSelector.DEFAULT_BACK_CAMERA, shown, analysis)
                }
            } catch (e: Exception) {
                Log.w(LogcatSink.TAG, "camera unavailable: ${e.javaClass.simpleName}")
                close(e)
            }
        }, ContextCompat.getMainExecutor(context))
        awaitClose {
            ContextCompat.getMainExecutor(context).execute {
                closed = true
                provider?.unbind(shown, analysis)
            }
            executor.shutdown()
        }
    }
}
