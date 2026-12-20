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

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.net.InetAddress

/** The NSD hub finder's choices (AC-12, AC-13, AC-14, AC-28 Kotlin parts). */
class NsdBrowserTest {
    private val fp = "ab".repeat(32)
    private fun ip(s: String) = InetAddress.getByName(s)

    @Test
    fun matchesTheFingerprintOnly() {
        assertTrue(matches(FoundService(fp, listOf(ip("192.168.1.20")), 7443), fp))
        assertTrue("case-insensitive", matches(FoundService(fp.uppercase(), listOf(ip("192.168.1.20")), 7443), fp))
        assertFalse("another worker", matches(FoundService("cd".repeat(32), listOf(ip("192.168.1.20")), 7443), fp))
        assertFalse("no TXT fp", matches(FoundService(null, listOf(ip("192.168.1.20")), 7443), fp))
        assertFalse("no port", matches(FoundService(fp, listOf(ip("192.168.1.20")), 0), fp))
    }

    @Test
    fun ipv4First() {
        val found = FoundService(fp, listOf(ip("fe80::1"), ip("2001:db8::5"), ip("192.168.1.20")), 7443)
        assertEquals("192.168.1.20:7443\n[2001:db8:0:0:0:0:0:5]:7443", hostPorts(found))
    }

    @Test
    fun answersTheMatchingService() {
        var asked = 0L
        val other = FoundService("cd".repeat(32), listOf(ip("192.168.1.9")), 7443)
        val hub = FoundService(fp, listOf(ip("192.168.1.31")), 7443)
        val b = NsdBrowser({ "_dayplan-sync._tcp" }, { true }) { type, timeout, accept ->
            assertEquals("_dayplan-sync._tcp", type)
            asked = timeout
            listOf(other, hub).firstOrNull(accept)
        }
        assertEquals("192.168.1.31:7443", b.discover(fp, 2_900))
        assertEquals(2_900L, asked)
        val none = NsdBrowser({ "t" }, { true }) { _, _, accept -> listOf(other).firstOrNull(accept) }
        assertEquals("", none.discover(fp, 100))
    }

    @Test
    fun withoutAccessItNeverBrowses() {
        var browsed = false
        val b = NsdBrowser({ "t" }, { false }) { _, _, _ -> browsed = true; null }
        assertEquals("", b.discover(fp, 3_000))
        assertFalse(browsed)
    }

    @Test
    fun askedOnlyOnAndroid17WithoutTheGrant() {
        assertTrue(needsLanRequest(37, false))
        assertFalse(needsLanRequest(37, true))
        assertFalse(needsLanRequest(36, false))
        assertFalse(needsLanRequest(26, false))
    }
}
