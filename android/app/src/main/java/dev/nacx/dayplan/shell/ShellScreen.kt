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

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import dev.nacx.dayplan.R
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

/** Test tags of the shell's texts. */
object ShellTags {
    const val DATE = "date"
    const val COUNT = "count"
    const val FAILURE = "failure"
    const val REASON = "failure-reason"
    const val RETRY = "failure-retry"
}

/** The shell's one screen: today's date and pending count, or why the core couldn't open. */
@Composable
fun ShellScreen(state: ShellUiState) {
    Surface(modifier = Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) {
        Column(
            modifier = Modifier.windowInsetsPadding(WindowInsets.safeDrawing).padding(24.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            // Core failed: only why, nothing else (the date would suggest a usable day).
            if (state.failure == null) {
                Text(
                    text = state.date.format(DateTimeFormatter.ofLocalizedDate(FormatStyle.FULL)),
                    style = MaterialTheme.typography.headlineSmall,
                    color = MaterialTheme.colorScheme.onBackground,
                    modifier = Modifier.testTag(ShellTags.DATE),
                )
            }
            when {
                state.failure != null -> {
                    Text(
                        text = stringResource(R.string.core_failed),
                        style = MaterialTheme.typography.bodyLarge,
                        color = MaterialTheme.colorScheme.error,
                        modifier = Modifier.testTag(ShellTags.FAILURE),
                    )
                    Text(
                        text = state.failure,
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.testTag(ShellTags.REASON),
                    )
                    // The only retry (settled): a new activity reopens the core.
                    Text(
                        text = stringResource(R.string.core_failed_retry),
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.testTag(ShellTags.RETRY),
                    )
                }
                // Starting: the date alone, no spinner (tenet: never wait).
                state.count == null -> Unit
                else -> Text(
                    text = if (state.count == 0) {
                        stringResource(R.string.no_tasks_today)
                    } else {
                        pluralStringResource(R.plurals.tasks_today, state.count, state.count)
                    },
                    style = MaterialTheme.typography.bodyLarge,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.testTag(ShellTags.COUNT),
                )
            }
        }
    }
}
