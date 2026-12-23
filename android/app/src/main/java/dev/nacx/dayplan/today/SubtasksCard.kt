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
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectDragGesturesAfterLongPress
import androidx.compose.foundation.gestures.detectHorizontalDragGestures
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.boundsInRoot
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.CustomAccessibilityAction
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.customActions
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R
import dev.nacx.dayplan.ui.theme.extras
import kotlin.math.roundToInt

/** What the subtasks card's controls do (DetailModel's subtask intents). */
class SubtaskActions(
    val open: (String) -> Unit = {},
    val cycle: (String) -> Unit = {},
    val toggleDone: (String) -> Unit = {},
    val rename: (String, String) -> Unit = { _, _ -> },
    /** A subtask's title as typed so far (committed when the page is left). */
    val typing: (String, String) -> Unit = { _, _ -> },
    val add: (String) -> Unit = {},
    val reorder: (String, String?, String?) -> Unit = { _, _, _ -> },
    val delete: (String) -> Unit = {},
)

/**
 * The subtasks card (top-level tasks only): each subtask with its check (the row's cycle), its
 * title (a tap opens its detail; the pencil renames it in place), a long-press drag that reorders it
 * inside the parent (the landing line stays clear of the lifted card, as Today's drag), a swipe
 * right for Done and left for Delete (with Undo); "Add subtask" at the end while the parent is open.
 */
@Composable
internal fun SubtasksCard(ui: DetailUi, actions: SubtaskActions) {
    val drag = remember { SubtaskDrag() }
    val swipe = remember { SwipeState() }
    val haptics = LocalHapticFeedback.current
    val scope = rememberCoroutineScope()
    val density = LocalDensity.current
    val read = with(density) { READ_GAP.toPx() }
    val above = with(density) { CARD_ABOVE.toPx() }
    val subtasks by rememberUpdatedState(ui.subtasks)
    val onReorder by rememberUpdatedState(actions.reorder)
    Box {
        Column {
            for (s in ui.subtasks) {
                val lifted = drag.id == s.id
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .onGloballyPositioned { drag.bounds[s.id] = it.boundsInRoot() }
                        .graphicsLayer { alpha = if (lifted) LIFTED_ALPHA else 1f }
                        .pointerInput(s.id) {
                            detectDragGesturesAfterLongPress(
                                onDragStart = { at ->
                                    HapticTrace.perform(haptics, HapticFeedbackType.LongPress)
                                    val b = drag.bounds[s.id] ?: return@detectDragGesturesAfterLongPress
                                    drag.start(s.id, b.top + at.y)
                                },
                                onDrag = { change, amount ->
                                    change.consume()
                                    drag.move(amount.y, read, subtasks.map { it.id })
                                },
                                onDragEnd = {
                                    drag.end()?.let { (id, a, b) -> onReorder(id, a, b) }
                                },
                                onDragCancel = { drag.cancel() },
                            )
                        }
                        .pointerInput(s.id) {
                            detectHorizontalDragGestures(
                                onHorizontalDrag = { change, amount ->
                                    change.consume()
                                    swipe.follow(s.id, swipe.dx.takeIf { swipe.rowId == s.id }.let { (it ?: 0f) + amount }, size.width.toFloat(), haptics)
                                },
                                onDragEnd = {
                                    swipe.finish(scope, swipe.dx, cancelled = false) { right ->
                                        if (right) actions.toggleDone(s.id) else actions.delete(s.id)
                                    }
                                },
                                onDragCancel = { swipe.finish(scope, swipe.dx, cancelled = true) {} },
                            )
                        },
                ) {
                    if (swipe.rowId == s.id) SwipeBackground(swipe, s.done, Modifier.matchParentSize())
                    val i = ui.subtasks.indexOf(s)
                    SubtaskRow(
                        s,
                        ui.subtasks.getOrNull(i - 1)?.id,
                        ui.subtasks.getOrNull(i + 1)?.id,
                        ui.subtasks.getOrNull(i + 2)?.id,
                        ui.subtasks.getOrNull(i - 2)?.id,
                        actions,
                        Modifier
                            .background(MaterialTheme.colorScheme.surface)
                            .graphicsLayer { translationX = if (swipe.rowId == s.id) swipe.dx else 0f },
                    )
                }
            }
            if (!ui.done) AddSubtaskLine(actions.add)
        }
        // The landing line and the lifted card (android-polish's drag: the card floats CARD_ABOVE the
        // finger, the line sits between it and the finger, so neither the card nor the thumb covers it).
        val lifted = drag.id?.let { id -> ui.subtasks.firstOrNull { it.id == id } }
        val origin = drag.origin
        if (lifted != null && origin != null) {
            drag.lineY?.let { y ->
                Box(
                    modifier = Modifier
                        .offset { IntOffset(0, (y - origin.top).roundToInt()) }
                        .fillMaxWidth()
                        .padding(horizontal = 10.dp)
                        .height(2.dp)
                        .background(MaterialTheme.colorScheme.primary)
                        .testTag(TodayTags.DROP_LINE),
                )
            }
            val h = drag.bounds[lifted.id]?.height ?: 0f
            Box(
                modifier = Modifier
                    .offset { IntOffset(0, (drag.finger - above - h - origin.top).roundToInt()) }
                    .fillMaxWidth()
                    .padding(horizontal = 8.dp)
                    .clip(RoundedCornerShape(10.dp))
                    .background(MaterialTheme.colorScheme.surface)
                    .testTag(TodayTags.DRAG_FLOAT),
            ) {
                Text(lifted.title, fontSize = 16.sp, color = MaterialTheme.colorScheme.onSurface, modifier = Modifier.padding(horizontal = 14.dp, vertical = 14.dp))
            }
        }
    }
}

/** One subtask: its check, its title (opens its detail) or the rename field, and the pencil. */
@Composable
private fun SubtaskRow(
    s: SubtaskUi,
    previous: String?,
    next: String?,
    afterNext: String?,
    beforePrevious: String?,
    actions: SubtaskActions,
    modifier: Modifier,
) {
    var renaming by rememberSaveable(s.id) { mutableStateOf(false) }
    val name = stringResource(statusLabel(s.status))
    // TalkBack's alternatives to the pencil, the swipe and the drag (AC-23).
    val renameLabel = stringResource(R.string.detail_rename)
    val deleteLabel = stringResource(R.string.delete_task)
    val upLabel = stringResource(R.string.detail_move_up)
    val downLabel = stringResource(R.string.detail_move_down)
    val custom = listOfNotNull(
        CustomAccessibilityAction(renameLabel) { renaming = true; true },
        CustomAccessibilityAction(deleteLabel) { actions.delete(s.id); true },
        previous?.let { p -> CustomAccessibilityAction(upLabel) { actions.reorder(s.id, beforePrevious, p); true } },
        next?.let { n -> CustomAccessibilityAction(downLabel) { actions.reorder(s.id, n, afterNext); true } },
    )
    Row(
        modifier = modifier
            .fillMaxWidth()
            .defaultMinSize(minHeight = 52.dp)
            // A tap on the row opens the subtask's detail, as a row of the day list; the check and
            // the pencil are their own controls.
            .clickable(enabled = !renaming, onClickLabel = stringResource(R.string.detail_open_named, s.title)) { actions.open(s.id) }
            .semantics { customActions = custom }
            .testTag(DetailTags.subtask(s.id)),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            modifier = Modifier
                .size(48.dp)
                .clip(RoundedCornerShape(12.dp))
                .clickable(role = Role.Checkbox) { actions.cycle(s.id) }
                .semantics { stateDescription = name }
                .testTag(DetailTags.subtaskCheck(s.id)),
            contentAlignment = Alignment.Center,
        ) { StatusCheck(s.status) }
        if (renaming) {
            RenameField(s.title, Modifier.weight(1f), { actions.typing(s.id, it) }) { title ->
                renaming = false
                actions.rename(s.id, title)
            }
        } else {
            Text(
                s.title,
                fontSize = 15.5.sp,
                color = if (s.done) MaterialTheme.colorScheme.onSurfaceVariant else MaterialTheme.colorScheme.onSurface,
                textDecoration = if (s.done) TextDecoration.LineThrough else null,
                modifier = Modifier.weight(1f).padding(vertical = 14.dp),
            )
        }
        val rename = stringResource(R.string.detail_rename_named, s.title)
        Box(
            modifier = Modifier
                .size(48.dp)
                .clip(CircleShape)
                .clickable(role = Role.Button, onClickLabel = rename) { renaming = true }
                .semantics { contentDescription = rename }
                .testTag(DetailTags.subtaskRename(s.id)),
            contentAlignment = Alignment.Center,
        ) {
            Icon(Glyphs.Pencil, contentDescription = null, tint = MaterialTheme.extras.faint, modifier = Modifier.size(16.dp))
        }
    }
}

/** A title edited in place: Done (or leaving it) renames; an empty title keeps the old one. */
@Composable
private fun RenameField(title: String, modifier: Modifier, onTyping: (String) -> Unit, onDone: (String) -> Unit) {
    var text by rememberSaveable { mutableStateOf(title) }
    var focused by remember { mutableStateOf(false) }
    val focus = remember { FocusRequester() }
    LaunchedEffect(Unit) { focus.requestFocus() }
    BasicTextField(
        value = text,
        onValueChange = {
            text = titleInput(it)
            onTyping(text)
        },
        singleLine = true,
        textStyle = TextStyle(fontSize = 15.5.sp, color = MaterialTheme.colorScheme.onSurface),
        cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
        keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Done),
        keyboardActions = KeyboardActions(onDone = { onDone(text) }),
        modifier = modifier
            .padding(vertical = 14.dp)
            .focusRequester(focus)
            .onFocusChanged { f ->
                if (focused && !f.isFocused) onDone(text)
                focused = f.isFocused
            },
    )
}

/** "Add subtask": a faint line that becomes a field; Enter adds and keeps it open for the next one. */
@Composable
private fun AddSubtaskLine(onAdd: (String) -> Unit) {
    var open by rememberSaveable { mutableStateOf(false) }
    val label = stringResource(R.string.detail_add_subtask)
    if (!open) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .defaultMinSize(minHeight = 48.dp)
                .clickable(role = Role.Button) { open = true }
                .testTag(DetailTags.ADD_SUBTASK)
                .padding(horizontal = 16.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(Glyphs.Plus, contentDescription = null, tint = MaterialTheme.extras.faint, modifier = Modifier.size(16.dp))
            Spacer(Modifier.width(14.dp))
            Text(label, fontSize = 15.sp, color = MaterialTheme.extras.faint)
        }
        return
    }
    var text by rememberSaveable { mutableStateOf("") }
    val focus = remember { FocusRequester() }
    LaunchedEffect(Unit) { focus.requestFocus() }
    Row(modifier = Modifier.fillMaxWidth().defaultMinSize(minHeight = 48.dp).padding(horizontal = 16.dp), verticalAlignment = Alignment.CenterVertically) {
        Icon(Glyphs.Plus, contentDescription = null, tint = MaterialTheme.extras.faint, modifier = Modifier.size(16.dp))
        Spacer(Modifier.width(14.dp))
        BasicTextField(
            value = text,
            onValueChange = { text = titleInput(it) },
            singleLine = true,
            textStyle = TextStyle(fontSize = 15.sp, color = MaterialTheme.colorScheme.onSurface),
            cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
            keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Done),
            keyboardActions = KeyboardActions(onDone = {
                if (text.isNotBlank()) onAdd(text)
                text = ""
            }),
            decorationBox = { inner ->
                if (text.isEmpty()) Text(label, fontSize = 15.sp, color = MaterialTheme.extras.faint)
                inner()
            },
            modifier = Modifier
                .weight(1f)
                .padding(vertical = 12.dp)
                .focusRequester(focus)
                .semantics { contentDescription = label }
                .testTag(DetailTags.ADD_SUBTASK),
        )
    }
}

/**
 * A subtask drag in progress: the lifted subtask, the finger (root y), the gap it would land in
 * (read READ_GAP above the finger, as Today's drag), and each row's bounds.
 */
@Stable
private class SubtaskDrag {
    val bounds = mutableStateMapOf<String, Rect>()
    var id by mutableStateOf<String?>(null)
        private set
    var finger by mutableFloatStateOf(0f)
        private set

    /** The subtask the landing gap opens under (null: before the first); null too when a drop would change nothing. */
    val gapAfter: String? get() = null

    /** The gap's slide; the rows read slide.shiftOf(id) inside their graphicsLayer. */
    val slide = GapSlide()

    /** The card's top-left in root coordinates, to place the floating layers (the first row's). */
    val origin: Rect? get() = bounds.values.minByOrNull { it.top }

    /** Where the landing line is drawn (root y), or null when the read point is outside the list. */
    var lineY by mutableStateOf<Float?>(null)
        private set
    private var landing: Pair<String?, String?>? = null

    fun start(id: String, at: Float) {
        this.id = id
        finger = at
        lineY = null
        landing = null
    }

    /** The finger moved by [dy]: the gap under the read point among the other subtasks ([order]). */
    fun move(dy: Float, read: Float, order: List<String>) {
        val lifted = id ?: return
        finger += dy
        val y = finger - read
        val others = order.filter { it != lifted }.mapNotNull { o -> bounds[o]?.let { o to it } }
        val first = others.firstOrNull()?.second ?: return
        val last = others.last().second
        // Outside the subtasks (beyond half a row): no landing, and a release changes nothing.
        if (y < first.top - first.height / 2 || y > last.bottom + last.height / 2) {
            lineY = null
            landing = null
            return
        }
        val i = others.indexOfFirst { (_, b) -> y < b.center.y }.let { if (it < 0) others.size else it }
        val a = others.getOrNull(i - 1)
        val b = others.getOrNull(i)
        lineY = a?.second?.bottom ?: b?.second?.top
        val here = order.indexOf(lifted)
        val same = order.getOrNull(here - 1) == a?.first && order.getOrNull(here + 1) == b?.first
        landing = if (same) null else a?.first to b?.first
    }

    /** Ends the drag: the move to make (the subtask, above, below), or null for none. */
    fun end(): Triple<String, String?, String?>? {
        val lifted = id
        val l = landing
        cancel()
        return if (lifted != null && l != null) Triple(lifted, l.first, l.second) else null
    }

    fun cancel() {
        id = null
        lineY = null
        landing = null
    }
}

/** A lifted subtask's source row dims while its card floats (Today's drag). */
private const val LIFTED_ALPHA = 0.35f

private fun statusLabel(status: Status): Int = when (status) {
    Status.TODO -> R.string.status_todo
    Status.DOING -> R.string.status_doing
    Status.FEEDBACK -> R.string.status_feedback
    Status.REVIEW -> R.string.status_review
    Status.FOLLOW_UP -> R.string.status_followup
    Status.BLOCKED -> R.string.status_blocked
    Status.DONE -> R.string.status_done
}
