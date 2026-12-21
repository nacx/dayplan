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
import android.os.Build
import androidx.test.platform.app.InstrumentationRegistry
import java.net.HttpURLConnection
import java.net.URL
import java.net.URLEncoder

/**
 * The host test peer (test/androidpeer, `make android-peer`), reached from the emulator at
 * 10.0.2.2: a worker with a second replica paired to it, and its control API. Tests that need it
 * fail fast with a hint when it isn't running.
 */
object Peer {
    private const val CONTROL = "http://10.0.2.2:7544"

    /** Grants the app local network access (Android 17+), which the peer's address needs. */
    fun grantLocalNetwork() {
        if (Build.VERSION.SDK_INT < 37) return
        val pkg = InstrumentationRegistry.getInstrumentation().targetContext.packageName
        InstrumentationRegistry.getInstrumentation().uiAutomation
            .grantRuntimePermission(pkg, Manifest.permission.ACCESS_LOCAL_NETWORK)
    }

    /** A fresh pairing link naming the peer's worker. */
    fun link(): String = request("GET", "/link")

    /** The peer replica's tasks for today. */
    fun tasks(): List<String> = request("GET", "/tasks").lines().filter { it.isNotBlank() }

    /** The titles of the peer replica's collapsed tasks for today. */
    fun collapsed(): List<String> = request("GET", "/collapsed").lines().filter { it.isNotBlank() }

    /** The peer replica's tasks for today: title to (phase, priority), as the proto enum names. */
    fun states(): Map<String, Pair<String, String>> =
        request("GET", "/states").lines().filter { it.isNotBlank() }.associate { line ->
            val (title, phase, priority) = line.split('\t')
            title to (phase to priority)
        }

    /** Adds a task titled [title] for today on the peer; it reaches the worker by the peer's sync. */
    fun add(title: String): String = request("POST", "/add?title=" + URLEncoder.encode(title, "UTF-8"))

    /** Deletes every task of the peer's today (the deletions sync to paired phones). */
    fun clear() = request("POST", "/clear")

    /** Revokes every device but the peer. */
    fun revoke() = request("POST", "/revoke")

    /** New connections to the worker are accepted and never answered (until [resume]). */
    fun hang() = request("POST", "/hang")

    fun resume() = request("POST", "/resume")

    /** Sets the reminder of the peer's today task [title] to [at] (it reaches the phone by sync). */
    fun remind(title: String, at: java.time.Instant) = request("POST", "/remind?title=" + enc(title) + "&at=" + at.toEpochMilli())

    /** Clears the reminder of the peer's today task [title]. */
    fun clearReminder(title: String) = request("POST", "/clear-reminder?title=" + enc(title))

    /** Completes the peer's today task [title]. */
    fun complete(title: String) = request("POST", "/complete?title=" + enc(title))

    /** The peer's pending reminder of its today task [title], or null (consumed, cleared, never set). */
    fun reminder(title: String): java.time.Instant? =
        request("GET", "/reminder?title=" + enc(title)).trim().let { if (it == "none") null else java.time.Instant.ofEpochMilli(it.toLong()) }

    private fun enc(s: String) = URLEncoder.encode(s, "UTF-8")

    private fun request(method: String, path: String): String {
        val c = URL(CONTROL + path).openConnection() as HttpURLConnection
        try {
            c.requestMethod = method
            c.connectTimeout = 3_000
            c.readTimeout = 10_000
            val code = try {
                c.responseCode
            } catch (e: java.io.IOException) {
                throw AssertionError("the host test peer isn't reachable at $CONTROL: run `make android-peer` on the host", e)
            }
            val body = (if (code in 200..299) c.inputStream else c.errorStream)?.bufferedReader()?.readText().orEmpty()
            if (code !in 200..299) throw AssertionError("peer $method $path: $code $body")
            return body.trim()
        } finally {
            c.disconnect()
        }
    }
}
