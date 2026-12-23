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

import android.animation.ValueAnimator
import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.CustomAccessibilityAction
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.customActions
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.paneTitle
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import dev.nacx.dayplan.R
import dev.nacx.dayplan.ui.theme.extras
import java.time.LocalDate
import java.time.YearMonth
import java.time.ZoneId
import java.util.UUID
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.StateFlow

/** What the detail page's controls do: [DetailModel]'s intents, and the "Move to day…" grid's month. */
class DetailActions(
    val back: () -> Unit = {},
    val follow: (String) -> Unit = {},
    /** Renames a task (the shown one) by ID; and its title as typed so far, committed when the page is left. */
    val rename: (String, String) -> Unit = { _, _ -> },
    val typingTitle: (String, String) -> Unit = { _, _ -> },
    val setStatus: (Status, String) -> Unit = { _, _ -> },
    val setPriority: (Priority) -> Unit = {},
    val moveToDay: (LocalDate) -> Unit = {},
    val delete: () -> Unit = {},
    /** The notes typed in an edit session (autosaved), and a checklist line's toggle. */
    val notes: (String, String) -> Unit = { _, _ -> },
    val toggleChecklist: (Int) -> Unit = {},
    /** The subtasks card's intents. */
    val subtasks: SubtaskActions = SubtaskActions(),
    /** The links card's intents. */
    val links: LinkActions = LinkActions(),
    /** The repeat card's intents. */
    val repeat: RepeatActions = RepeatActions(),
    /** The reminder card's intents. */
    val reminder: ReminderActions = ReminderActions(),
    /** The "Move to day…" grid's month (null: closed): Today's picker, shared with the list. */
    val pickerMonth: (YearMonth?) -> Unit = {},
)

/**
 * A task's detail page (android-details option B): a full page over the list with a Sync-style app
 * bar (round Back, the task's day), the title editable in place, then the sections as cards: status
 * and priority, notes, subtasks, links, repeat, reminder, and Move to day… / Delete. Every edit
 * applies at once (no save button); Back pops one page.
 */
@Composable
fun TaskDetail(
    ui: DetailUi,
    today: LocalDate,
    picker: MonthUi?,
    actions: DetailActions,
    modifier: Modifier = Modifier,
    /** The link picker's candidates for its last search. */
    candidates: List<LinkCandidateUi> = emptyList(),
    /** Today's quiet note that reminders won't notify on this phone, shown in the Reminder card. */
    reminderNote: @Composable (() -> Unit)? = null,
    /** The snackbar, docked under the page's content while it shows. */
    notice: @Composable (() -> Unit)? = null,
) {
    // AC-25's in-app timing: an edit's result is composed once a new state reaches the page (tests only).
    val seen = remember { arrayOfNulls<DetailUi>(1) }
    SideEffect {
        if (seen[0] !== ui) {
            seen[0] = ui
            EditTiming.composed()
        }
    }
    Column(
        modifier = modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            // A pane: TalkBack moves into it and announces it, as it did the sheet.
            .semantics { paneTitle = ui.title }
            .testTag(DetailTags.PAGE),
    ) {
        DetailBar(dayLabel(ui.day, today), actions.back)
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .weight(1f)
                .verticalScroll(rememberScrollState())
                .imePadding()
                .padding(start = 16.dp, end = 16.dp, top = 4.dp, bottom = 24.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            TitleField(ui, { actions.rename(ui.id, it) }, { actions.typingTitle(ui.id, it) })
            Card { StatusSection(ui, actions) }
            DetailCard(DetailTags.NOTES, R.string.detail_notes) { NotesSection(ui, actions) }
            if (!ui.isSubtask) {
                DetailCard(DetailTags.SUBTASKS, R.string.detail_subtasks) { SubtasksCard(ui, actions.subtasks) }
            }
            DetailCard(DetailTags.LINKS, R.string.detail_links) { LinksCard(ui, today, candidates, actions.links) }
            if (!ui.isSubtask) {
                DetailCard(DetailTags.REPEAT, R.string.detail_repeat) { RepeatCard(ui, actions.repeat) }
            }
            DetailCard(DetailTags.REMINDER, R.string.detail_reminder) { ReminderCard(ui, today, ZoneId.systemDefault(), reminderNote, actions.reminder) }
            Card {
                if (!ui.done) {
                    MoveToDayRow({ actions.pickerMonth(if (picker == null) YearMonth.from(ui.day) else null) }, tag = DetailTags.MOVE)
                    if (picker != null) {
                        MonthGrid(
                            picker,
                            onPick = { d ->
                                actions.pickerMonth(null)
                                actions.moveToDay(d)
                            },
                            onPage = { delta -> actions.pickerMonth(picker.month.plusMonths(delta.toLong())) },
                            arrows = true,
                            modifier = Modifier.padding(bottom = 8.dp),
                        )
                    }
                }
                DeleteRow(actions.delete, tag = DetailTags.DELETE)
            }
        }
        notice?.invoke()
    }
}

/** The Sync screen's app bar: a round Back and the task's day as the title. */
@Composable
private fun DetailBar(day: String, onBack: () -> Unit) {
    Row(modifier = Modifier.height(56.dp).padding(horizontal = 8.dp), verticalAlignment = Alignment.CenterVertically) {
        val back = stringResource(R.string.detail_back)
        Box(
            modifier = Modifier
                .size(48.dp)
                .clip(CircleShape)
                .clickable(role = Role.Button, onClickLabel = back, onClick = onBack)
                .semantics { contentDescription = back }
                .testTag(DetailTags.BACK),
            contentAlignment = Alignment.Center,
        ) {
            Icon(Glyphs.Back, contentDescription = null, tint = MaterialTheme.colorScheme.onBackground, modifier = Modifier.size(20.dp))
        }
        Spacer(Modifier.width(4.dp))
        Text(
            day,
            fontSize = 20.sp,
            fontWeight = FontWeight.Medium,
            color = MaterialTheme.colorScheme.onBackground,
            modifier = Modifier.testTag(DetailTags.DAY).semantics { heading() },
        )
    }
}

/**
 * The title, edited in place (22 sp, one line): Done or leaving the field renames; an empty title
 * reverts to the saved one. While the field has the focus it keeps the typed text whatever the
 * view says (spec: a field being edited keeps the user's text); otherwise it follows the view.
 */
@Composable
private fun TitleField(ui: DetailUi, onRename: (String) -> Unit, onTyping: (String) -> Unit) {
    var text by rememberSaveable(ui.id) { mutableStateOf(ui.title) }
    var focused by remember { mutableStateOf(false) }
    LaunchedEffect(ui.title, focused) { if (!focused) text = ui.title }
    val focus = LocalFocusManager.current
    val label = stringResource(R.string.detail_title)
    val commit = {
        if (text.isBlank()) {
            text = ui.title
            onTyping(ui.title) // nothing left to commit
        } else {
            onRename(text)
        }
    }
    BasicTextField(
        value = text,
        onValueChange = {
            text = titleInput(it)
            onTyping(text)
        },
        singleLine = true,
        textStyle = TextStyle(fontSize = 22.sp, fontWeight = FontWeight.Medium, color = MaterialTheme.colorScheme.onBackground),
        cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
        keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Done),
        keyboardActions = KeyboardActions(onDone = {
            commit()
            focus.clearFocus()
        }),
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 4.dp, vertical = 6.dp)
            .onFocusChanged { f ->
                if (focused && !f.isFocused) commit()
                focused = f.isFocused
            }
            .semantics { contentDescription = label }
            .testTag(DetailTags.TITLE),
    )
}

/**
 * Status and priority: a chip with the current status unfolds the seven (a waiting status or
 * Blocked first asks for its optional note); a pick folds them again. Priority is the segmented
 * control.
 */
@Composable
private fun StatusSection(ui: DetailUi, actions: DetailActions) {
    var open by rememberSaveable(ui.id) { mutableStateOf(false) }
    var noting by rememberSaveable(ui.id) { mutableStateOf<Status?>(null) }
    val name = stringResource(sheetName(ui.status))
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .defaultMinSize(minHeight = 52.dp)
            .clickable(role = Role.Button, onClickLabel = stringResource(R.string.detail_status)) { open = !open }
            .semantics { stateDescription = name }
            .testTag(DetailTags.STATUS_CHIP)
            .padding(horizontal = 16.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        StatusCheck(ui.status)
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(name, fontSize = 15.5.sp, fontWeight = FontWeight.Medium, color = MaterialTheme.colorScheme.onSurface)
            if (ui.statusNote.isNotEmpty()) Text(ui.statusNote, fontSize = 13.sp, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Icon(
            Glyphs.Caret,
            contentDescription = null,
            tint = MaterialTheme.colorScheme.onSurfaceVariant,
            modifier = Modifier.size(16.dp).rotate(if (open) 180f else 0f),
        )
    }
    if (open) {
        StatusList(ui.status, ui.statusNote, noting, { noting = it }) { s, note ->
            open = false
            noting = null
            actions.setStatus(s, note.orEmpty())
        }
    }
    ControlSection(stringResource(R.string.sheet_priority))
    PriorityChoice(ui.priority, actions.setPriority)
    Spacer(Modifier.height(12.dp))
}

/** A surface card of the page (14 dp corners, as the Sync screen's). */
@Composable
internal fun Card(content: @Composable ColumnScope.() -> Unit) {
    Column(
        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(MaterialTheme.colorScheme.surface).padding(vertical = 4.dp),
        content = content,
    )
}

/** A section card tagged [tag], headed by [title] (a TalkBack heading). */
@Composable
internal fun DetailCard(tag: String, title: Int, content: @Composable ColumnScope.() -> Unit) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(14.dp))
            .background(MaterialTheme.colorScheme.surface)
            .testTag(tag)
            .padding(bottom = 10.dp),
    ) {
        ControlSection(stringResource(title))
        content()
    }
}

/**
 * The detail page over the list (option B): it slides in from the right, a followed link or
 * subtask pushes the next page the same way and Back pops it back out; with "Remove animations"
 * on every change is instant (AC-24). The list behind keeps its day and scroll position. Back
 * (system or gesture) pops one page while a detail is open.
 */
@Composable
fun DetailOverlay(
    details: StateFlow<DetailUi?>,
    open: StateFlow<Boolean>,
    today: LocalDate,
    picker: MonthUi?,
    actions: DetailActions,
    candidateFlow: StateFlow<List<LinkCandidateUi>>,
    reminderNote: @Composable (() -> Unit)? = null,
    /** The snackbar while the page is open, docked at its bottom. */
    notice: @Composable (() -> Unit)? = null,
) {
    // Read here, not by Today: an edit in the detail recomposes the page, never the list behind it.
    val detail by details.collectAsStateWithLifecycle()
    val opened by open.collectAsStateWithLifecycle()
    val candidates by candidateFlow.collectAsStateWithLifecycle()
    BackHandler(enabled = opened || detail != null) { actions.back() }
    val motion = ValueAnimator.areAnimatorsEnabled()
    AnimatedContent(
        targetState = detail,
        contentKey = { it?.let { d -> d.id to d.depth } },
        transitionSpec = {
            val push = initialState == null || (targetState?.depth ?: -1) > (initialState?.depth ?: -1)
            when {
                !motion -> EnterTransition.None togetherWith ExitTransition.None
                push -> slideInHorizontally { it } togetherWith slideOutHorizontally { -it / 4 }
                else -> slideInHorizontally { -it / 4 } togetherWith slideOutHorizontally { it }
            }
        },
        label = "detail",
        modifier = Modifier.fillMaxSize(),
    ) { d ->
        if (d != null) TaskDetail(d, today, picker, actions, Modifier.windowInsetsPadding(WindowInsets.safeDrawing), candidates, reminderNote, notice)
    }
}

/**
 * The notes card: the Markdown rendered (headings, emphasis, lists, code, quotes; web links open
 * outside the app; a task-list line's box toggles it at once), or "Add notes". A tap anywhere else
 * edits the raw text in place: it autosaves as typed (one edit session), keeps its own text while
 * it has the focus, and Back or leaving the field shows the rendered notes again.
 */
@Composable
private fun NotesSection(ui: DetailUi, actions: DetailActions) {
    var editing by rememberSaveable(ui.id) { mutableStateOf(false) }
    val editLabel = stringResource(R.string.detail_edit_notes)
    if (editing) {
        NotesField(ui, actions) { editing = false }
        return
    }
    val colors = NotesColors(
        text = MaterialTheme.colorScheme.onSurface,
        muted = MaterialTheme.colorScheme.onSurfaceVariant,
        link = MaterialTheme.colorScheme.primary,
        codeBackground = MaterialTheme.extras.chip,
    )
    val context = LocalContext.current
    val blocks = remember(ui.notes, colors) { noteBlocks(ui.notes, colors) { url -> openNotesLink(context, url) } }
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClickLabel = editLabel) { editing = true }
            .semantics { customActions = listOf(CustomAccessibilityAction(editLabel) { editing = true; true }) }
            .padding(horizontal = 16.dp, vertical = 4.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        if (blocks.isEmpty()) {
            Text(stringResource(R.string.detail_add_notes), fontSize = 15.sp, color = MaterialTheme.extras.faint)
        }
        // Long notes compose progressively: a screenful at once, the rest over the next frames, so
        // the page shows within its budget whatever the notes' length (AC-25).
        var shown by remember(blocks) { mutableIntStateOf(minOf(blocks.size, FIRST_BLOCKS)) }
        LaunchedEffect(blocks) {
            while (shown < blocks.size) {
                withFrameNanos { }
                shown = minOf(blocks.size, shown + MORE_BLOCKS)
            }
        }
        for (i in 0 until shown) NoteLine(blocks[i], colors, actions.toggleChecklist)
    }
}

/** One rendered block: indented, after its list marker or its checkbox (the whole line toggles). */
@Composable
private fun NoteLine(b: NoteBlock, colors: NotesColors, onToggle: (Int) -> Unit) {
    val style = TextStyle(fontSize = 15.sp, color = if (b.quote) colors.muted else colors.text)
    val task = b.task
    val row = Modifier.fillMaxWidth().padding(start = (b.indent * 18).dp)
    if (task != null) {
        Row(
            modifier = row
                .toggleable(value = task.checked, role = Role.Checkbox) { onToggle(task.line) }
                .semantics(mergeDescendants = true) {}
                .testTag(DetailTags.checkbox(task.line))
                .defaultMinSize(minHeight = 40.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Box(
                modifier = Modifier
                    .size(20.dp)
                    .clip(RoundedCornerShape(5.dp))
                    .background(if (task.checked) MaterialTheme.extras.doneCheck else Color.Transparent)
                    .border(1.5.dp, if (task.checked) MaterialTheme.extras.doneCheck else MaterialTheme.extras.faint, RoundedCornerShape(5.dp)),
                contentAlignment = Alignment.Center,
            ) {
                if (task.checked) Icon(Glyphs.Tick, null, tint = MaterialTheme.colorScheme.surface, modifier = Modifier.size(14.dp))
            }
            Spacer(Modifier.width(10.dp))
            Text(b.text, style = style.copy(color = if (task.checked) colors.muted else style.color))
        }
        return
    }
    Row(modifier = row) {
        if (b.marker != null) Text(b.marker, style = style.copy(color = colors.muted), modifier = Modifier.padding(end = 6.dp))
        Text(b.text, style = style)
    }
}

/**
 * The raw notes, edited in place: the typed text is the field's own while it has the focus (a
 * synced change doesn't replace it), saved as typed in one session; "Saved" shows once the typing
 * pauses. Back, or the focus leaving, ends the edit.
 */
@Composable
private fun NotesField(ui: DetailUi, actions: DetailActions, onDone: () -> Unit) {
    // The caret starts at the end of the notes, where typing continues them.
    var field by remember(ui.id) { mutableStateOf(TextFieldValue(ui.notes, TextRange(ui.notes.length))) }
    val text = field.text
    val session = rememberSaveable(ui.id) { UUID.randomUUID().toString() }
    var saved by remember { mutableStateOf(true) }
    var focused by remember { mutableStateOf(false) }
    val focus = remember { FocusRequester() }
    LaunchedEffect(Unit) { focus.requestFocus() }
    LaunchedEffect(text) {
        saved = false
        delay(SAVED_AFTER_MS)
        saved = true
    }
    BackHandler { onDone() }
    val label = stringResource(R.string.detail_notes)
    BasicTextField(
        value = field,
        onValueChange = { v ->
            val next = v.text.takeCodePoints(MAX_NOTES)
            val changed = next != field.text
            field = if (next == v.text) v else v.copy(text = next, selection = TextRange(minOf(v.selection.end, next.length)))
            if (changed) actions.notes(next, session)
        },
        textStyle = TextStyle(fontSize = 15.sp, color = MaterialTheme.colorScheme.onSurface),
        cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
        keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
        modifier = Modifier
            .fillMaxWidth()
            .defaultMinSize(minHeight = 96.dp)
            .padding(horizontal = 16.dp, vertical = 4.dp)
            .focusRequester(focus)
            .onFocusChanged { f ->
                if (focused && !f.isFocused) onDone()
                focused = f.isFocused
            }
            .semantics { contentDescription = label }
            .testTag(DetailTags.NOTES_FIELD),
    )
    if (saved && text == ui.notes) {
        Text(
            stringResource(R.string.detail_saved),
            fontSize = 12.sp,
            color = MaterialTheme.extras.faint,
            modifier = Modifier.padding(horizontal = 16.dp).testTag(DetailTags.SAVED),
        )
    }
}

/** How long after the last keystroke the field says "Saved" (the model's autosave pause, and a bit). */
private const val SAVED_AFTER_MS = 400L

/** How many note blocks compose with the page (more than a screenful); the rest follow per frame. */
private const val FIRST_BLOCKS = 80

/** How many more note blocks compose each following frame. */
private const val MORE_BLOCKS = 400
