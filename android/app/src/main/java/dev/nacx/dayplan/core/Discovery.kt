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

/**
 * Finds the sync worker on the local network (the bridge's NsdDiscoverer, adapted by [openGo]), so
 * code outside core/ never sees gomobile classes. [discover] browses for at most [timeoutMs] and
 * returns "host:port" lines of services whose TXT fingerprint equals [fingerprint], or "".
 * Called from a Go thread; may block up to [timeoutMs].
 */
fun interface Discovery {
    fun discover(fingerprint: String, timeoutMs: Long): String
}
