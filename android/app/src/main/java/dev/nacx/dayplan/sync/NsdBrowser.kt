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
import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import android.os.Build
import android.util.Log
import dev.nacx.dayplan.core.Discovery
import dev.nacx.dayplan.core.LogcatSink
import java.net.Inet4Address
import java.net.Inet6Address
import java.net.InetAddress
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicReference

/** A resolved service: its TXT fingerprint (null when absent), addresses and port. */
data class FoundService(val fingerprint: String?, val addresses: List<InetAddress>, val port: Int)

/** Whether [found] is the paired hub: its TXT fingerprint equals [fingerprint], ignoring case. */
fun matches(found: FoundService, fingerprint: String): Boolean =
    found.fingerprint != null && found.fingerprint.equals(fingerprint, ignoreCase = true) && found.port in 1..65535

/** "host:port" lines for [found]'s addresses, IPv4 first; link-local IPv6 (zoned) is left out. */
fun hostPorts(found: FoundService): String = found.addresses
    .filter { it is Inet4Address || (it is Inet6Address && !it.isLinkLocalAddress) }
    .sortedBy { if (it is Inet4Address) 0 else 1 }
    .joinToString("\n") { a ->
        val host = a.hostAddress ?: return@joinToString ""
        if (a is Inet6Address) "[$host]:${found.port}" else "$host:${found.port}"
    }

/** Browses one service type until [accept] takes a resolved service or the time is up. */
fun interface ServiceBrowser {
    fun find(type: String, timeoutMs: Long, accept: (FoundService) -> Boolean): FoundService?
}

/**
 * The hub finder the core calls when the addresses it knows fail (docs/adr/0040): it browses the
 * hub's service type with NsdManager for at most the time the core gives, resolves what it finds,
 * and answers the first service whose TXT fingerprint is the paired hub's. Nothing browses
 * outside a call. Without local network access (Android 17+) it answers nothing at once.
 */
class NsdBrowser(
    private val type: () -> String,
    private val hasAccess: () -> Boolean,
    private val browser: ServiceBrowser,
) : Discovery {
    override fun discover(fingerprint: String, timeoutMs: Long): String {
        if (!hasAccess()) {
            Log.i(LogcatSink.TAG, "nsd: no local network access")
            return ""
        }
        Log.i(LogcatSink.TAG, "nsd browse started")
        val found = browser.find(type(), timeoutMs) { matches(it, fingerprint) }
        val lines = found?.let(::hostPorts).orEmpty()
        Log.i(LogcatSink.TAG, if (lines.isEmpty()) "nsd browse: no match" else "nsd browse matched ${lines.lines().first()}")
        return lines
    }

    companion object {
        /**
         * The app's browser over NsdManager: the hub's [type] and fingerprint TXT key [txtKey],
         * read at the first discovery (they come from the Go core, loaded by then).
         */
        fun create(context: Context, type: () -> String, txtKey: () -> String): NsdBrowser =
            NsdBrowser(type, { hasLanAccess(context) }, PlatformBrowser(context, txtKey))
    }
}

/** NsdManager: discover, resolve each service (one at a time below Android 14), stop when done. */
private class PlatformBrowser(context: Context, private val txtKey: () -> String) : ServiceBrowser {
    private val nsd = context.getSystemService(NsdManager::class.java)
    private val executor = Executors.newSingleThreadExecutor()

    override fun find(type: String, timeoutMs: Long, accept: (FoundService) -> Boolean): FoundService? {
        val search = Search(accept)
        nsd.discoverServices(type, NsdManager.PROTOCOL_DNS_SD, search)
        try {
            search.done.await(timeoutMs, TimeUnit.MILLISECONDS)
        } finally {
            runCatching { nsd.stopServiceDiscovery(search) }
            search.stop()
            Log.i(LogcatSink.TAG, "nsd browse stopped")
        }
        return search.result.get()
    }

    /**
     * One find: NsdManager's callbacks arrive on its own thread, possibly after [stop] (stopping
     * discovery is asynchronous), so everything they start checks [stopped] under [lock]. Below
     * Android 14 the platform resolves one service per client at a time (a concurrent resolve
     * fails with FAILURE_ALREADY_ACTIVE), so found services queue and resolve in turn.
     */
    private inner class Search(private val accept: (FoundService) -> Boolean) : NsdManager.DiscoveryListener {
        val result = AtomicReference<FoundService?>()
        val done = CountDownLatch(1)
        private val lock = Any()
        private var stopped = false
        private val callbacks = mutableListOf<NsdManager.ServiceInfoCallback>()
        private val queue = ArrayDeque<NsdServiceInfo>()
        private var resolving = false

        fun stop() = synchronized(lock) {
            stopped = true
            queue.clear()
            if (Build.VERSION.SDK_INT >= 34) callbacks.forEach { runCatching { nsd.unregisterServiceInfoCallback(it) } }
            callbacks.clear()
        }

        private fun offer(found: FoundService) {
            if (accept(found) && result.compareAndSet(null, found)) done.countDown()
        }

        override fun onServiceFound(info: NsdServiceInfo) {
            synchronized(lock) {
                if (stopped) return
                if (Build.VERSION.SDK_INT >= 34) {
                    val cb = object : NsdManager.ServiceInfoCallback {
                        override fun onServiceUpdated(i: NsdServiceInfo) = offer(found(i, i.hostAddresses))
                        override fun onServiceLost() = Unit
                        override fun onServiceInfoCallbackRegistrationFailed(code: Int) = Unit
                        override fun onServiceInfoCallbackUnregistered() = Unit
                    }
                    callbacks += cb
                    nsd.registerServiceInfoCallback(info, executor, cb)
                } else {
                    queue.addLast(info)
                    if (!resolving) resolveNext()
                }
            }
        }

        /** Starts the next queued resolve (below Android 14); call holding [lock]. */
        private fun resolveNext() {
            val next = queue.removeFirstOrNull()
            resolving = next != null && !stopped
            if (!resolving) return
            @Suppress("DEPRECATION")
            nsd.resolveService(next, object : NsdManager.ResolveListener {
                override fun onServiceResolved(i: NsdServiceInfo) {
                    offer(found(i, listOfNotNull(@Suppress("DEPRECATION") i.host)))
                    synchronized(lock) { resolveNext() }
                }

                override fun onResolveFailed(i: NsdServiceInfo, code: Int) = synchronized(lock) { resolveNext() }
            })
        }

        override fun onServiceLost(info: NsdServiceInfo) = Unit
        override fun onDiscoveryStarted(type: String) = Unit
        override fun onDiscoveryStopped(type: String) = Unit
        override fun onStartDiscoveryFailed(type: String, code: Int) {
            Log.w(LogcatSink.TAG, "nsd browse failed: $code")
            done.countDown()
        }

        override fun onStopDiscoveryFailed(type: String, code: Int) = Unit
    }

    private fun found(i: NsdServiceInfo, addresses: List<InetAddress>) =
        FoundService(i.attributes[txtKey()]?.toString(Charsets.UTF_8), addresses, i.port)
}
