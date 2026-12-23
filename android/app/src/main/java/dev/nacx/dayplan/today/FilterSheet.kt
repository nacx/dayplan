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
package dev.nacx.dayplan.today

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.minimumInteractiveComponentSize
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.PlatformTextStyle
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.LineHeightStyle
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R

// The Android filters (unified-filters, design option A-A): a filter button at the end of the
// count line, summary chips under it while a filter is on, and a sheet with Show completed, the
// priorities and the statuses, each with its count. Choices apply at once; no Apply step.

/**
 * The count line's filter button: the funnel, and while a filter is on the accent and the number of
 * chosen values in a small filled circle beside it (never over the funnel).
 */
@Composable
internal fun FilterButton(filters: TaskFilters, onClick: () -> Unit) {
    val colors = MaterialTheme.colorScheme
    val on = filters.active
    val name = if (on) stringResource(R.string.filters_chosen, filters.count) else stringResource(R.string.filters)
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(5.dp, Alignment.CenterHorizontally),
        modifier = Modifier
            .defaultMinSize(minWidth = 48.dp, minHeight = 48.dp)
            .clip(RoundedCornerShape(12.dp))
            .background(if (on) colors.primary.copy(alpha = 0.10f) else colors.background)
            .clickable(onClickLabel = stringResource(R.string.filters_open), role = Role.Button, onClick = onClick)
            .semantics(mergeDescendants = true) { contentDescription = name }
            .padding(horizontal = 12.dp)
            .testTag(TodayTags.FILTER_BUTTON),
    ) {
        Icon(Glyphs.Filter, null, tint = if (on) colors.primary else colors.onSurfaceVariant, modifier = Modifier.size(20.dp))
        if (on) {
            Box(
                modifier = Modifier.size(18.dp).clip(CircleShape).background(colors.primary),
                contentAlignment = Alignment.Center,
            ) {
                // Centred in the circle: no font padding, the line box trimmed to the glyphs.
                Text(
                    text = filters.count.toString(),
                    color = colors.onPrimary,
                    style = TextStyle(
                        fontSize = 11.sp,
                        lineHeight = 11.sp,
                        fontWeight = FontWeight.Bold,
                        textAlign = TextAlign.Center,
                        platformStyle = PlatformTextStyle(includeFontPadding = false),
                        lineHeightStyle = LineHeightStyle(LineHeightStyle.Alignment.Center, LineHeightStyle.Trim.Both),
                    ),
                )
            }
        }
    }
}

/** The chosen values under the count line: a tap on one drops it. */
@Composable
internal fun FilterSummary(filters: TaskFilters, onPriority: (Priority) -> Unit, onStatus: (Status) -> Unit) {
    FlowRow(
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp),
        modifier = Modifier.padding(bottom = 8.dp),
    ) {
        for (p in PRIORITY_ORDER.filter { it in filters.priorities }) {
            SummaryChip(stringResource(priorityName(p)), TodayTags.summaryPriority(p), { onPriority(p) }) { PriorityDot(p, 9.dp) }
        }
        for (s in Status.entries.filter { it in filters.statuses }) {
            SummaryChip(stringResource(sheetName(s)), TodayTags.summaryStatus(s), { onStatus(s) }) { SmallCheck(s) }
        }
    }
}

@Composable
private fun SummaryChip(label: String, tag: String, onDrop: () -> Unit, lead: @Composable () -> Unit) {
    val colors = MaterialTheme.colorScheme
    val remove = stringResource(R.string.filters_remove, label)
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        modifier = Modifier
            // A 32 dp chip inside a 48 dp touch target.
            .minimumInteractiveComponentSize()
            .defaultMinSize(minHeight = 32.dp)
            .clip(RoundedCornerShape(10.dp))
            .background(colors.primary.copy(alpha = 0.10f))
            .clickable(onClickLabel = remove, role = Role.Button, onClick = onDrop)
            .semantics { contentDescription = remove }
            .padding(start = 10.dp, end = 8.dp)
            .testTag(tag),
    ) {
        lead()
        Text(label, fontSize = 13.sp, fontWeight = FontWeight.SemiBold, color = colors.onSurface)
        Text("✕", fontSize = 12.sp, color = colors.onSurfaceVariant)
    }
}

/** The filter sheet: Show completed, the priorities and the statuses, each option with its count. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun FilterSheet(
    filters: TaskFilters,
    counts: FilterCounts,
    showCompleted: Boolean,
    done: Int,
    actions: EditActions,
    onToggleShowCompleted: () -> Unit,
    onDismiss: () -> Unit,
) {
    val colors = MaterialTheme.colorScheme
    ModalBottomSheet(
        onDismissRequest = onDismiss,
        sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true),
        containerColor = colors.surface,
        modifier = Modifier.testTag(TodayTags.FILTER_SHEET),
    ) {
        Column(Modifier.padding(start = 20.dp, end = 20.dp, bottom = 24.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.fillMaxWidth()) {
                Text(stringResource(R.string.filters), fontSize = 18.sp, fontWeight = FontWeight.SemiBold, modifier = Modifier.weight(1f))
                TextButton(onClick = actions.clearFilters, enabled = filters.active, modifier = Modifier.testTag(TodayTags.FILTER_CLEAR)) {
                    Text(stringResource(R.string.filters_clear))
                }
            }
            Row(
                verticalAlignment = Alignment.CenterVertically,
                modifier = Modifier
                    .fillMaxWidth()
                    .defaultMinSize(minHeight = 52.dp)
                    .toggleable(value = showCompleted, role = Role.Switch, onValueChange = { onToggleShowCompleted() })
                    .testTag(TodayTags.FILTER_SHOW_COMPLETED),
            ) {
                Text(stringResource(R.string.filters_show_completed), fontSize = 16.sp, modifier = Modifier.weight(1f))
                Text(done.toString(), fontSize = 14.sp, color = colors.onSurfaceVariant)
                Spacer(Modifier.width(12.dp))
                Switch(checked = showCompleted, onCheckedChange = null)
            }
            Section(stringResource(R.string.filters_priority))
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                for (p in PRIORITY_ORDER) {
                    FilterChipItem(stringResource(priorityName(p)), counts.priority[p] ?: 0, p in filters.priorities, TodayTags.filterPriority(p), { actions.toggleFilterPriority(p) }) {
                        PriorityDot(p, 9.dp)
                    }
                }
            }
            Section(stringResource(R.string.filters_status))
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                for (s in Status.entries) {
                    FilterChipItem(stringResource(sheetName(s)), counts.status[s] ?: 0, s in filters.statuses, TodayTags.filterStatus(s), { actions.toggleFilterStatus(s) }) {
                        SmallCheck(s)
                    }
                }
            }
        }
    }
}

@Composable
private fun Section(title: String) {
    Text(
        text = title.uppercase(),
        fontSize = 12.sp,
        letterSpacing = 0.5.sp,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        // A heading, so TalkBack can move between the sheet's groups.
        modifier = Modifier.padding(top = 16.dp, bottom = 8.dp).semantics { heading() },
    )
}

/** One option: its glyph, name and count; chosen, the action sheet's PriorityChoice look. */
@Composable
private fun FilterChipItem(label: String, count: Int, chosen: Boolean, tag: String, onToggle: () -> Unit, lead: @Composable () -> Unit) {
    val colors = MaterialTheme.colorScheme
    val shape = RoundedCornerShape(10.dp)
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        modifier = Modifier
            .defaultMinSize(minHeight = 40.dp)
            .clip(shape)
            .background(if (chosen) colors.primary.copy(alpha = 0.10f) else colors.surface)
            .border(if (chosen) 1.5.dp else 1.dp, if (chosen) colors.primary else colors.outlineVariant, shape)
            .toggleable(value = chosen, role = Role.Checkbox, onValueChange = { onToggle() })
            .padding(horizontal = 12.dp)
            .testTag(tag),
    ) {
        lead()
        Text(label, fontSize = 14.sp, fontWeight = if (chosen) FontWeight.SemiBold else FontWeight.Normal, color = colors.onSurface)
        Text(count.toString(), fontSize = 13.sp, color = colors.onSurfaceVariant)
    }
}

/** A status's check at chip size (the row's StatusCheck, scaled). */
@Composable
private fun SmallCheck(s: Status) {
    Box(Modifier.size(16.dp), contentAlignment = Alignment.Center) { StatusCheck(s) }
}

/** The priorities in the filter's order: high first, none last (as on the desktop). */
private val PRIORITY_ORDER = listOf(Priority.HIGH, Priority.MEDIUM, Priority.LOW, Priority.NONE)
