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

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.disabled
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R
import dev.nacx.dayplan.proto.dayplan.v1.LinkKind
import dev.nacx.dayplan.ui.theme.extras
import java.time.LocalDate

/** What the links card's controls do (DetailModel's link intents). */
class LinkActions(
    val follow: (String) -> Unit = {},
    val link: (String, LinkKind) -> Unit = { _, _ -> },
    val unlink: (String) -> Unit = {},
    val search: (String, LinkKind) -> Unit = { _, _ -> },
)

/**
 * The links card: the four groups (Blocked by, Blocks, Depends on, Needed by), each link with the
 * other task's title, its day when it isn't the detail's, an unfinished blocker emphasised and a
 * done task dimmed; a tap follows the link (the other task's detail), the glyph unlinks it. "Add
 * link" unfolds the picker in place (the Mac's LinkPopover): a Blocked by / Depends on switch and a
 * title search across days; a pick links (or unlinks a task already linked so), and the picker
 * stays open for more; one that would close a Blocked by loop is disabled, saying so.
 */
@Composable
internal fun LinksCard(ui: DetailUi, today: LocalDate, candidates: List<LinkCandidateUi>, actions: LinkActions) {
    var picking by rememberSaveable(ui.id) { mutableStateOf(false) }
    for (g in ui.links) {
        Text(
            stringResource(groupName(g.group)),
            fontSize = 13.sp,
            fontWeight = FontWeight.Medium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            modifier = Modifier.padding(start = 16.dp, end = 16.dp, top = 6.dp, bottom = 2.dp).semantics { heading() },
        )
        for (l in g.links) LinkRow(g.group, l, today, actions)
    }
    if (!picking) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .defaultMinSize(minHeight = 48.dp)
                .clickable(role = Role.Button) { picking = true }
                .testTag(DetailTags.ADD_LINK)
                .padding(horizontal = 16.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(Glyphs.Link, contentDescription = null, tint = MaterialTheme.extras.faint, modifier = Modifier.size(16.dp))
            Spacer(Modifier.width(14.dp))
            Text(stringResource(R.string.detail_add_link), fontSize = 15.sp, color = MaterialTheme.extras.faint)
        }
    } else {
        LinkPicker(today, candidates, actions) { picking = false }
    }
}

/** One link: the other task (a tap follows it), its day and state, and its unlink control. */
@Composable
private fun LinkRow(group: LinkGroup, l: LinkUi, today: LocalDate, actions: LinkActions) {
    val groupName = stringResource(groupName(group))
    val open = stringResource(R.string.detail_open_named, l.title)
    // TalkBack: "Blocked by: Buy paint, To do, Thursday 24 December" (its day only when not the detail's).
    val status = stringResource(sheetName(l.status))
    val spoken = listOfNotNull("$groupName: ${l.title}", status, l.day?.let(::spokenDay)).joinToString(", ")
    val color = when {
        l.blocking -> MaterialTheme.extras.linkBlocked
        l.done -> MaterialTheme.colorScheme.onSurfaceVariant
        else -> MaterialTheme.colorScheme.onSurface
    }
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .defaultMinSize(minHeight = 48.dp)
            .clickable(onClickLabel = open) { actions.follow(l.id) }
            .semantics(mergeDescendants = true) { contentDescription = spoken }
            .testTag(DetailTags.link(l.id))
            .padding(start = 16.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(
            if (group == LinkGroup.BLOCKED_BY || group == LinkGroup.BLOCKS) Glyphs.Blocked else Glyphs.Linked,
            contentDescription = null,
            tint = if (l.blocking) MaterialTheme.extras.linkBlocked else MaterialTheme.extras.faint,
            modifier = Modifier.size(16.dp),
        )
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                l.title,
                fontSize = 15.sp,
                fontWeight = if (l.blocking) FontWeight.Medium else FontWeight.Normal,
                color = color,
                textDecoration = if (l.done) TextDecoration.LineThrough else null,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            l.day?.let { Text(dayLabel(it, today), fontSize = 12.5.sp, color = MaterialTheme.colorScheme.onSurfaceVariant) }
        }
        val unlink = stringResource(R.string.link_unlink_named, l.title)
        Box(
            modifier = Modifier
                .size(48.dp)
                .clip(CircleShape)
                .clickable(role = Role.Button, onClickLabel = unlink) { actions.unlink(l.id) }
                .semantics { contentDescription = unlink }
                .testTag(DetailTags.unlink(l.id)),
            contentAlignment = Alignment.Center,
        ) {
            Icon(Glyphs.Unlink, contentDescription = null, tint = MaterialTheme.extras.faint, modifier = Modifier.size(16.dp))
        }
    }
}

/** The link picker, unfolded in the card: the kind switch, the search field and the candidates. */
@Composable
private fun LinkPicker(today: LocalDate, candidates: List<LinkCandidateUi>, actions: LinkActions, onClose: () -> Unit) {
    var kind by rememberSaveable { mutableStateOf(LinkKind.LINK_KIND_BLOCKED_BY) }
    var query by rememberSaveable { mutableStateOf("") }
    val focus = remember { FocusRequester() }
    LaunchedEffect(query, kind) { actions.search(query, kind) }
    LaunchedEffect(Unit) { focus.requestFocus() }
    BackHandler { onClose() }
    // AC-25's in-app timing: a search's results are composed once a new list reaches the picker (tests only).
    val seen = remember { arrayOfNulls<List<LinkCandidateUi>>(1) }
    SideEffect {
        if (seen[0] !== candidates) {
            seen[0] = candidates
            EditTiming.composed()
        }
    }
    Column(Modifier.padding(horizontal = 12.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .clip(RoundedCornerShape(10.dp))
                .border(1.dp, MaterialTheme.colorScheme.outlineVariant, RoundedCornerShape(10.dp)),
        ) {
            KindChip(R.string.link_blocked_by, kind == LinkKind.LINK_KIND_BLOCKED_BY, DetailTags.LINK_KIND_BLOCKED, Modifier.weight(1f)) {
                kind = LinkKind.LINK_KIND_BLOCKED_BY
            }
            KindChip(R.string.link_depends_on, kind == LinkKind.LINK_KIND_DEPENDS_ON, DetailTags.LINK_KIND_DEPENDS, Modifier.weight(1f)) {
                kind = LinkKind.LINK_KIND_DEPENDS_ON
            }
        }
        val search = stringResource(R.string.link_search)
        BasicTextField(
            value = query,
            onValueChange = { query = singleLine(it).take(MAX_QUERY) },
            singleLine = true,
            textStyle = TextStyle(fontSize = 15.sp, color = MaterialTheme.colorScheme.onSurface),
            cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
            keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
            decorationBox = { inner ->
                Box(
                    Modifier
                        .fillMaxWidth()
                        .background(MaterialTheme.colorScheme.background, RoundedCornerShape(10.dp))
                        .padding(horizontal = 12.dp, vertical = 12.dp),
                ) {
                    if (query.isEmpty()) Text(search, fontSize = 15.sp, color = MaterialTheme.extras.faint)
                    inner()
                }
            },
            modifier = Modifier
                .fillMaxWidth()
                .focusRequester(focus)
                .semantics { contentDescription = search }
                .testTag(DetailTags.LINK_SEARCH),
        )
        for (c in candidates) CandidateRow(c, today) {
            // The Mac's pick: an existing link of this kind unlinks it; otherwise it links (a link of
            // the other kind is replaced).
            if (c.linked == kind) actions.unlink(c.id) else actions.link(c.id, kind)
            actions.search(query, kind)
        }
        Text(
            stringResource(R.string.link_close_picker),
            fontSize = 14.sp,
            fontWeight = FontWeight.Medium,
            color = MaterialTheme.colorScheme.primary,
            modifier = Modifier
                .align(Alignment.End)
                .clip(RoundedCornerShape(10.dp))
                .clickable(role = Role.Button, onClick = onClose)
                .padding(horizontal = 14.dp, vertical = 12.dp),
        )
    }
}

/** One segment of the kind switch. */
@Composable
private fun KindChip(label: Int, selected: Boolean, tag: String, modifier: Modifier, onClick: () -> Unit) {
    Box(
        modifier = modifier
            .defaultMinSize(minHeight = 44.dp)
            .background(if (selected) MaterialTheme.colorScheme.primary.copy(alpha = 0.10f) else MaterialTheme.colorScheme.surface)
            .selectable(selected = selected, role = Role.RadioButton, onClick = onClick)
            .testTag(tag),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            stringResource(label),
            fontSize = 14.sp,
            fontWeight = if (selected) FontWeight.Medium else FontWeight.Normal,
            color = if (selected) MaterialTheme.colorScheme.onSurface else MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

/** A candidate: its title, its day when not the shown one, whether it is linked, and why it is disabled. */
@Composable
private fun CandidateRow(c: LinkCandidateUi, today: LocalDate, onPick: () -> Unit) {
    val loop = stringResource(R.string.link_loop)
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .defaultMinSize(minHeight = 48.dp)
            .clip(RoundedCornerShape(10.dp))
            .clickable(enabled = !c.disabled, role = Role.Button, onClick = onPick)
            .semantics(mergeDescendants = true) { if (c.disabled) disabled() }
            .testTag(DetailTags.candidate(c.id))
            .padding(horizontal = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(
                c.title,
                fontSize = 15.sp,
                color = if (c.disabled) MaterialTheme.extras.faint else MaterialTheme.colorScheme.onSurface,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            val sub = listOfNotNull(c.day?.let { dayLabel(it, today) }, loop.takeIf { c.disabled })
            if (sub.isNotEmpty()) Text(sub.joinToString(" · "), fontSize = 12.5.sp, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        if (c.linked != null) Icon(Glyphs.Tick, contentDescription = null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(18.dp))
    }
}

private fun groupName(g: LinkGroup): Int = when (g) {
    LinkGroup.BLOCKED_BY -> R.string.link_blocked_by
    LinkGroup.BLOCKS -> R.string.link_blocks
    LinkGroup.DEPENDS_ON -> R.string.link_depends_on
    LinkGroup.NEEDED_BY -> R.string.link_needed_by
}

/** The longest search the core takes (SearchLinkCandidatesRequest.query). */
private const val MAX_QUERY = 1000

/** A day as TalkBack reads it: "Thursday 24 December". */
private fun spokenDay(day: LocalDate): String {
    val locale = java.util.Locale.getDefault()
    return "${day.dayOfWeek.getDisplayName(java.time.format.TextStyle.FULL, locale)} ${day.dayOfMonth} ${day.month.getDisplayName(java.time.format.TextStyle.FULL, locale)}"
}
