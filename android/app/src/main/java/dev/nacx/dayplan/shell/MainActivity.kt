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

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import dev.nacx.dayplan.DayplanApp
import dev.nacx.dayplan.today.TodayScreen
import dev.nacx.dayplan.today.TodayViewModel
import dev.nacx.dayplan.ui.theme.DayplanTheme

/** The launcher activity: the Today screen, edge to edge, in the dayplan theme. */
class MainActivity : ComponentActivity() {
    private val today: TodayViewModel by viewModels {
        viewModelFactory {
            initializer { (application as DayplanApp).let { TodayViewModel(it.core, it.prefs) } }
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        // Retries a failed open: a cached process doesn't run Application.onCreate again.
        (application as DayplanApp).core.ensureOpen()
        setContent {
            DayplanTheme {
                val state by today.state.collectAsStateWithLifecycle()
                TodayScreen(state, today::toggleCollapsed, today::toggleShowCompleted)
            }
        }
    }
}
