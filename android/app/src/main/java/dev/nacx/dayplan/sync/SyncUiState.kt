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

import dev.nacx.dayplan.core.LinkInfo

/** What the sync screen shows. */
sealed interface SyncUiState {
    /** The core or the first status hasn't arrived yet. */
    data object Starting : SyncUiState

    /** Not paired: the pairing choices, the viewfinder or the paste field. */
    data class Unpaired(val pairing: Pairing) : SyncUiState

    /** Paired: status, Sync now, Unpair. */
    data class Paired(
        val status: StatusLine,
        val syncing: Boolean,
        val confirmUnpair: Boolean,
        val lanDenied: Boolean,
        val alreadyPairedNotice: Boolean,
    ) : SyncUiState

    /** The worker no longer knows this device (revoked): Pair again. */
    data class Removed(val status: StatusLine) : SyncUiState
}

/** The pairing flow's state while unpaired. */
data class Pairing(
    val mode: Mode = Mode.CHOICES,
    val text: String = "",
    val link: LinkInfo? = null,
    val fromLink: Boolean = false,
    val error: String? = null,
    val errorOffersAllow: Boolean = false,
    val joining: Boolean = false,
    val cameraDenied: CameraDenied? = null,
    val scanNotice: Boolean = false,
) {
    enum class Mode { CHOICES, SCAN, PASTE }
}

/** Why the camera can't be used: denied once (ask again) or permanently (open settings). */
enum class CameraDenied { DENIED, PERMANENTLY }
