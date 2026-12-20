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

import com.google.zxing.BarcodeFormat
import com.google.zxing.EncodeHintType
import com.google.zxing.qrcode.QRCodeWriter
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** ZXing reads a pairing link's QR code from a grayscale frame (AC-4, AC-5 decode). */
class QrDecodeTest {
    private fun frame(text: String, size: Int = 400): ByteArray {
        val m = QRCodeWriter().encode(text, BarcodeFormat.QR_CODE, size, size, mapOf(EncodeHintType.MARGIN to 4))
        return ByteArray(size * size) { i -> if (m.get(i % size, i / size)) 0 else 255.toByte() }
    }

    @Test
    fun readsTheLink() {
        val link = "dayplan://pair?v=1&f=q3V8xPZ0mJ0p4tN2s9fE1wQ7kYbX6cRaLhUoDgTiWn8&c=K7QF2M7XRTA4VB3HJ6PCWN5DZA&a=192.168.1.20&a=nacx-mac.local"
        assertEquals(link, decodeQr(frame(link), 400, 400))
    }

    @Test
    fun readsAnyQr() = assertEquals("https://example.com", decodeQr(frame("https://example.com"), 400, 400))

    @Test
    fun nothingInABlankFrame() = assertNull(decodeQr(ByteArray(400 * 400) { 255.toByte() }, 400, 400))

    @Test
    fun honoursTheRowStride() {
        val text = "dayplan://setup?v=1"
        val narrow = frame(text, 300)
        val padded = ByteArray(320 * 300) { 255.toByte() }
        for (y in 0 until 300) System.arraycopy(narrow, y * 300, padded, y * 320, 300)
        assertEquals(text, decodeQr(padded, 300, 300, rowStride = 320))
    }
}
