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
package dev.nacx.dayplan.shell

import android.content.Intent
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.BackHandler
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import dev.nacx.dayplan.DayplanApp
import dev.nacx.dayplan.sync.Pairing
import dev.nacx.dayplan.sync.PasteLink
import dev.nacx.dayplan.sync.SyncActions
import dev.nacx.dayplan.sync.SyncEntry
import dev.nacx.dayplan.sync.SyncScreen
import dev.nacx.dayplan.sync.SyncViewModel
import dev.nacx.dayplan.today.TodayScreen
import dev.nacx.dayplan.today.TodayViewModel
import dev.nacx.dayplan.ui.theme.DayplanTheme
import kotlinx.coroutines.flow.MutableStateFlow

/** The app's two screens; the shell switches between them (no navigation library). */
enum class Screen { TODAY, SYNC }

/** The launcher activity: Today, and the sync page behind its header entry, edge to edge. */
class MainActivity : ComponentActivity() {
    private val today: TodayViewModel by viewModels {
        viewModelFactory {
            initializer { (application as DayplanApp).let { TodayViewModel(it.core, it.prefs) } }
        }
    }

    private val sync: SyncViewModel by viewModels {
        viewModelFactory {
            initializer { SyncViewModel((application as DayplanApp).core) }
        }
    }

    /** A pairing link opened from another app, waiting for the sync page to take it. */
    private val openedLink = MutableStateFlow<String?>(null)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (savedInstanceState == null) take(intent)
        enableEdgeToEdge()
        // Retries a failed open: a cached process doesn't run Application.onCreate again.
        (application as DayplanApp).core.ensureOpen()
        setContent {
            DayplanTheme {
                var screen by rememberSaveable { mutableStateOf(Screen.TODAY) }
                val link by openedLink.collectAsStateWithLifecycle()
                LaunchedEffect(link) {
                    link?.let {
                        openedLink.value = null
                        sync.fillFromLink(it)
                        screen = Screen.SYNC
                    }
                }
                val leave = {
                    sync.left()
                    screen = Screen.TODAY
                }
                when (screen) {
                    Screen.TODAY -> {
                        val state by today.state.collectAsStateWithLifecycle()
                        val entry by sync.entry.collectAsStateWithLifecycle()
                        TodayScreen(
                            state,
                            today::toggleCollapsed,
                            today::toggleShowCompleted,
                            syncEntry = entry?.let { e -> { SyncEntry(e, onClick = { screen = Screen.SYNC }) } },
                        )
                    }
                    Screen.SYNC -> {
                        val state by sync.state.collectAsStateWithLifecycle()
                        BackHandler { if (!sync.back()) leave() }
                        SyncScreen(
                            state,
                            SyncActions(
                                back = { if (!sync.back()) leave() },
                                choose = sync::choose,
                                syncNow = sync::syncNow,
                                askUnpair = sync::askUnpair,
                                cancelUnpair = sync::cancelUnpair,
                                confirmUnpair = sync::confirmUnpair,
                                pairAgain = sync::pairAgain,
                                pairingContent = { p ->
                                    if (p.mode == Pairing.Mode.PASTE) {
                                        PasteLink(p, sync::setText, { sync.pair() }, { sync.choose(Pairing.Mode.CHOICES) }, {})
                                    }
                                },
                            ),
                        )
                    }
                }
            }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        take(intent)
    }

    /** Takes a dayplan://pair or dayplan://setup link from a VIEW intent. */
    private fun take(intent: Intent?) {
        if (intent?.action != Intent.ACTION_VIEW) return
        val link = intent.dataString ?: return
        if (link.startsWith("dayplan://")) openedLink.value = link
    }
}
