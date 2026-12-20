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

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R
import dev.nacx.dayplan.today.Glyphs
import dev.nacx.dayplan.ui.theme.extras

/** What the sync page can do; each callback is one tap. */
class SyncActions(
    val back: () -> Unit = {},
    val choose: (Pairing.Mode) -> Unit = {},
    val syncNow: () -> Unit = {},
    val askUnpair: () -> Unit = {},
    val cancelUnpair: () -> Unit = {},
    val confirmUnpair: () -> Unit = {},
    val pairAgain: () -> Unit = {},
    val allowLan: () -> Unit = {},
    /** The pairing modes' content (the viewfinder, the paste field), drawn by later parts. */
    val pairingContent: @Composable (Pairing) -> Unit = {},
)

/**
 * The sync page (design option A, "Corner glyph"): an app bar with Back, then the status and a
 * grouped list (Sync now, Unpair) when paired, the pairing choices when not, Pair again when this
 * device was removed. Everything happens in place: no dialogs, no spinners over the page.
 */
@Composable
fun SyncScreen(state: SyncUiState, actions: SyncActions) {
    val pairingMode = (state as? SyncUiState.Unpaired)?.pairing?.mode ?: Pairing.Mode.CHOICES
    Surface(modifier = Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) {
        Column(modifier = Modifier.windowInsetsPadding(WindowInsets.safeDrawing).testTag(SyncTags.PAGE)) {
            AppBar(
                title = when (pairingMode) {
                    Pairing.Mode.SCAN -> stringResource(R.string.sync_scan)
                    Pairing.Mode.PASTE -> stringResource(R.string.sync_paste)
                    Pairing.Mode.CHOICES -> stringResource(R.string.sync_title)
                },
                onBack = actions.back,
            )
            Column(
                modifier = Modifier.verticalScroll(rememberScrollState()).padding(start = 20.dp, end = 20.dp, top = 4.dp, bottom = 20.dp),
                verticalArrangement = Arrangement.spacedBy(16.dp),
            ) {
                when (state) {
                    SyncUiState.Starting -> Unit
                    is SyncUiState.Unpaired -> Unpaired(state.pairing, actions)
                    is SyncUiState.Paired -> Paired(state, actions)
                    is SyncUiState.Removed -> {
                        Status(state.status)
                        PrimaryButton(stringResource(R.string.sync_pair_again), actions.pairAgain, Modifier.testTag(SyncTags.PAIR_AGAIN))
                    }
                }
            }
        }
    }
}

@Composable
private fun AppBar(title: String, onBack: () -> Unit) {
    Row(modifier = Modifier.height(56.dp).padding(horizontal = 8.dp), verticalAlignment = Alignment.CenterVertically) {
        val back = stringResource(R.string.sync_back)
        Box(
            modifier = Modifier.size(48.dp).clip(CircleShape).clickable(role = Role.Button, onClickLabel = back, onClick = onBack)
                .semantics { contentDescription = back },
            contentAlignment = Alignment.Center,
        ) {
            Icon(Glyphs.Back, contentDescription = null, tint = MaterialTheme.colorScheme.onBackground, modifier = Modifier.size(20.dp))
        }
        Spacer4()
        Text(title, fontSize = 20.sp, fontWeight = FontWeight.Medium, color = MaterialTheme.colorScheme.onBackground, modifier = Modifier.semantics { heading() })
    }
}

@Composable
private fun Spacer4() = Box(Modifier.width(4.dp))

@Composable
private fun Unpaired(pairing: Pairing, actions: SyncActions) {
    if (pairing.mode != Pairing.Mode.CHOICES) {
        actions.pairingContent(pairing)
        return
    }
    pairing.error?.let { ErrorText(it) }
    // A failed scan comes back here: its "local network access is off" offers Allow too.
    if (pairing.error != null && pairing.errorOffersAllow) {
        TextButton(stringResource(R.string.sync_allow), actions.allowLan, Modifier.testTag(SyncTags.ALLOW))
    }
    if (pairing.joining) Text(stringResource(R.string.sync_pairing), fontSize = 15.sp, color = MaterialTheme.colorScheme.onSurfaceVariant)
    Text(
        stringResource(R.string.sync_intro),
        fontSize = 15.sp,
        lineHeight = 22.sp,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
    )
    Group {
        Item(Glyphs.Qr, stringResource(R.string.sync_scan), stringResource(R.string.sync_scan_hint), chevron = true, tag = SyncTags.SCAN) {
            actions.choose(Pairing.Mode.SCAN)
        }
        HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant, thickness = 1.dp)
        Item(Glyphs.Link, stringResource(R.string.sync_paste), stringResource(R.string.sync_paste_hint), chevron = true, tag = SyncTags.PASTE) {
            actions.choose(Pairing.Mode.PASTE)
        }
    }
}

@Composable
private fun Paired(state: SyncUiState.Paired, actions: SyncActions) {
    if (state.alreadyPairedNotice) ErrorText(ALREADY_PAIRED)
    Status(state.status)
    if (state.lanDenied) LanHint(actions.allowLan)
    Group {
        Item(
            Glyphs.Sync,
            stringResource(if (state.syncing) R.string.sync_now_running else R.string.sync_now),
            null,
            tag = SyncTags.NOW,
            onClick = actions.syncNow,
        )
        if (!state.confirmUnpair) {
            HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant, thickness = 1.dp)
            Item(
                Glyphs.Unlink,
                stringResource(R.string.sync_unpair),
                null,
                tint = MaterialTheme.colorScheme.error,
                tag = SyncTags.UNPAIR,
                onClick = actions.askUnpair,
            )
        }
    }
    if (state.confirmUnpair) InlineConfirm(actions)
}

/** The status: a tone dot, the line, and its secondary line; a polite live region. */
@Composable
fun Status(status: StatusLine) {
    Row(
        modifier = Modifier.semantics(mergeDescendants = true) { liveRegion = LiveRegionMode.Polite },
        horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Box(Modifier.padding(top = 8.dp).size(7.dp).background(toneColor(status.tone), CircleShape))
        Column {
            Text(
                status.line,
                fontSize = 17.sp,
                lineHeight = 23.sp,
                color = if (status.tone == SyncTone.ERROR) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onBackground,
                modifier = Modifier.testTag(SyncTags.STATUS),
            )
            status.meta?.let {
                Text(
                    it,
                    fontSize = 13.5.sp,
                    lineHeight = 19.sp,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(top = 2.dp).testTag(SyncTags.META),
                )
            }
        }
    }
}

@Composable
private fun LanHint(onAllow: () -> Unit) {
    Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.testTag(SyncTags.LAN_HINT)) {
        Icon(Glyphs.Wifi, contentDescription = null, tint = MaterialTheme.extras.priorityMedium, modifier = Modifier.padding(top = 1.dp).size(16.dp))
        Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(stringResource(R.string.sync_lan_hint), fontSize = 13.sp, lineHeight = 18.sp, color = MaterialTheme.colorScheme.onSurfaceVariant)
            TextButton(stringResource(R.string.sync_allow), onAllow)
        }
    }
}

@Composable
private fun InlineConfirm(actions: SyncActions) {
    Column(
        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(MaterialTheme.extras.errorBg).padding(12.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Text(stringResource(R.string.sync_unpair_title), fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = MaterialTheme.colorScheme.onBackground)
        Text(stringResource(R.string.sync_unpair_body), fontSize = 14.sp, lineHeight = 20.sp, color = MaterialTheme.colorScheme.onBackground)
        Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.End)) {
            TonalButton(stringResource(R.string.sync_cancel), actions.cancelUnpair, Modifier.testTag(SyncTags.CANCEL))
            FilledButton(
                stringResource(R.string.sync_unpair_confirm),
                actions.confirmUnpair,
                container = MaterialTheme.colorScheme.error,
                content = MaterialTheme.colorScheme.surface,
                modifier = Modifier.testTag(SyncTags.CONFIRM),
            )
        }
    }
}

/** A grouped list's card. */
@Composable
fun Group(content: @Composable () -> Unit) {
    Column(modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(MaterialTheme.colorScheme.surface)) { content() }
}

@Composable
private fun Item(
    icon: ImageVector,
    title: String,
    hint: String?,
    chevron: Boolean = false,
    tint: Color = MaterialTheme.colorScheme.primary,
    tag: String,
    onClick: () -> Unit,
) {
    Row(
        modifier = Modifier.fillMaxWidth().defaultMinSize(minHeight = 56.dp).clickable(role = Role.Button, onClick = onClick)
            .padding(horizontal = 16.dp).testTag(tag),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Icon(icon, contentDescription = null, tint = tint, modifier = Modifier.size(20.dp))
        Column(modifier = Modifier.weight(1f).padding(vertical = 9.dp), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(title, fontSize = 15.5.sp, color = if (tint == MaterialTheme.colorScheme.error) tint else MaterialTheme.colorScheme.onSurface)
            hint?.let { Text(it, fontSize = 13.sp, color = MaterialTheme.colorScheme.onSurfaceVariant) }
        }
        if (chevron) Icon(Glyphs.Forward, contentDescription = null, tint = MaterialTheme.extras.faint, modifier = Modifier.size(16.dp))
    }
}

/** An in-place error, announced by TalkBack. */
@Composable
fun ErrorText(text: String) {
    Text(
        text,
        fontSize = 13.sp,
        lineHeight = 18.sp,
        color = MaterialTheme.colorScheme.error,
        modifier = Modifier.semantics { liveRegion = LiveRegionMode.Assertive },
    )
}

@Composable
fun PrimaryButton(label: String, onClick: () -> Unit, modifier: Modifier = Modifier, enabled: Boolean = true) =
    FilledButton(label, onClick, MaterialTheme.colorScheme.primary, MaterialTheme.colorScheme.onPrimary, modifier, enabled)

@Composable
private fun FilledButton(label: String, onClick: () -> Unit, container: Color, content: Color, modifier: Modifier = Modifier, enabled: Boolean = true) {
    Box(
        modifier = modifier.defaultMinSize(minHeight = 48.dp).clip(RoundedCornerShape(10.dp))
            .background(if (enabled) container else container.copy(alpha = 0.5f))
            .clickable(enabled = enabled, role = Role.Button, onClick = onClick).padding(horizontal = 16.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(label, fontSize = 14.sp, fontWeight = FontWeight.Medium, color = content)
    }
}

@Composable
fun TonalButton(label: String, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Box(
        modifier = modifier.defaultMinSize(minHeight = 48.dp).clip(RoundedCornerShape(10.dp)).background(MaterialTheme.extras.chip)
            .clickable(role = Role.Button, onClick = onClick).padding(horizontal = 16.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(label, fontSize = 14.sp, fontWeight = FontWeight.Medium, color = MaterialTheme.colorScheme.onBackground)
    }
}

@Composable
fun TextButton(label: String, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Box(
        modifier = modifier.defaultMinSize(minHeight = 48.dp).clip(RoundedCornerShape(10.dp)).clickable(role = Role.Button, onClick = onClick),
        contentAlignment = Alignment.CenterStart,
    ) {
        Text(label, fontSize = 14.sp, fontWeight = FontWeight.Medium, color = MaterialTheme.colorScheme.primary)
    }
}
