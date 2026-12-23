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

import android.Manifest
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.util.Log
import android.view.accessibility.AccessibilityManager
import androidx.activity.ComponentActivity
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.activity.viewModels
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import dev.nacx.dayplan.DayplanApp
import dev.nacx.dayplan.core.CoreState
import dev.nacx.dayplan.core.EXTRA_REVEAL
import dev.nacx.dayplan.core.LogcatSink
import dev.nacx.dayplan.core.ReminderNoteKind
import dev.nacx.dayplan.sync.CameraDenied
import dev.nacx.dayplan.sync.Pairing
import dev.nacx.dayplan.sync.PasteLink
import dev.nacx.dayplan.sync.QrScanner
import dev.nacx.dayplan.sync.SyncActions
import dev.nacx.dayplan.sync.SyncEntry
import dev.nacx.dayplan.sync.SyncScreen
import dev.nacx.dayplan.sync.SyncViewModel
import dev.nacx.dayplan.sync.hasLanAccess
import dev.nacx.dayplan.sync.needsLanRequest
import dev.nacx.dayplan.today.DetailActions
import dev.nacx.dayplan.today.EditActions
import dev.nacx.dayplan.today.LinkActions
import dev.nacx.dayplan.today.ReminderActions
import dev.nacx.dayplan.today.RepeatActions
import dev.nacx.dayplan.today.SubtaskActions
import dev.nacx.dayplan.today.SearchUi
import dev.nacx.dayplan.today.TodayScreen
import dev.nacx.dayplan.today.TodayViewModel
import dev.nacx.dayplan.ui.theme.DayplanTheme
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.launch
import java.time.Instant

/** The app's two screens; the shell switches between them (no navigation library). */
enum class Screen { TODAY, SYNC }

/** The launcher activity: Today, and the sync page behind its header entry, edge to edge. */
class MainActivity : ComponentActivity() {
    private val today: TodayViewModel by viewModels {
        viewModelFactory {
            initializer { (application as DayplanApp).let { TodayViewModel(it.core, it.prefs, status = it.reminderStatus, lastSearch = it.lastSearch) } }
        }
    }

    /** The Today screen's edit intents. */
    private val edits by lazy {
        EditActions(
            tapCheck = today::tapCheck,
            add = today::add,
            setStatus = today::setStatus,
            setPriority = today::setPriority,
            delete = today::delete,
            undoDelete = today::undoDelete,
            dismissNotice = today::dismissNotice,
            background = today::onBackground,
            restoreTitle = today.restoreTitle,
            go = today::go,
            goToday = today::goToday,
            foreground = today::onForeground,
            drop = today::drop,
            nest = today::nest,
            unnest = today::unnest,
            toggleDone = today::toggleDone,
            showMode = today::showMode,
            addTo = today::add,
            toggleFilterPriority = today::toggleFilter,
            toggleFilterStatus = today::toggleFilter,
            clearFilters = today::clearFilters,
            toggleMonth = today::toggleMonth,
            pageMonth = today::pageMonth,
            pick = today::pick,
            dropIn = today::dropIn,
            nestIn = today::nest,
            unnestIn = today::unnest,
            moveToDay = today::moveToDay,
            pickerMonth = today::pickerMonth,
            openDetail = today.detail::open,
        )
    }

    /** The task detail's intents (android-details). */
    private val detailActions by lazy {
        val d = today.detail
        DetailActions(
            back = {
                today.pickerMonth(null)
                d.back()
            },
            follow = d::follow,
            rename = { id, title -> d.rename(id, title) },
            typingTitle = d::typingTitle,
            setStatus = d::setStatus,
            setPriority = d::setPriority,
            moveToDay = d::moveToDay,
            delete = d::delete,
            notes = d::notes,
            toggleChecklist = d::toggleChecklist,
            subtasks = SubtaskActions(
                open = d::follow,
                cycle = d::cycleSubtask,
                toggleDone = d::toggleSubtaskDone,
                rename = d::renameSubtask,
                typing = d::typingTitle,
                add = d::addSubtask,
                reorder = d::reorderSubtask,
                delete = d::deleteSubtask,
            ),
            links = LinkActions(follow = d::follow, link = d::link, unlink = d::unlink, search = d::search),
            repeat = RepeatActions(set = d::setRepeat, stop = d::stopRepeat),
            reminder = ReminderActions(presets = d::presets, set = d::setReminder, clear = d::clearReminder),
            pickerMonth = today::pickerMonth,
        )
    }

    private val sync: SyncViewModel by viewModels {
        viewModelFactory {
            initializer { SyncViewModel((application as DayplanApp).core) }
        }
    }

    /** A pairing link opened from another app, waiting for the sync page to take it. */
    private val openedLink = MutableStateFlow<String?>(null)

    /** A tapped reminder's task, to scroll Today to (a hint: an unknown ID scrolls nowhere). */
    private val revealTask = MutableStateFlow<String?>(null)

    override fun onStop() {
        super.onStop()
        // A real trip to the background, not a rotation: Today goes back to today when it returns.
        if (!isChangingConfigurations) today.onStopped()
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (savedInstanceState == null) take(intent)
        enableEdgeToEdge()
        // Notices stay until dismissed while TalkBack is on, and honour a longer timeout the user
        // chose (spec: Accessibility).
        today.noticeTimeout = { ms ->
            val am = getSystemService(AccessibilityManager::class.java)
            when {
                am == null -> ms
                am.isTouchExplorationEnabled -> Long.MAX_VALUE
                // getRecommendedTimeoutMillis exists from Android 10; before it, the notice's own time.
                Build.VERSION.SDK_INT < Build.VERSION_CODES.Q -> ms
                else -> am.getRecommendedTimeoutMillis(
                    ms.toInt(),
                    AccessibilityManager.FLAG_CONTENT_TEXT or AccessibilityManager.FLAG_CONTENT_CONTROLS,
                ).toLong()
            }
        }
        // Retries a failed open: a cached process doesn't run Application.onCreate again.
        (application as DayplanApp).core.ensureOpen()
        setContent {
            DayplanTheme {
                var screen by rememberSaveable { mutableStateOf(Screen.TODAY) }
                ReminderAccess()
                val link by openedLink.collectAsStateWithLifecycle()
                LaunchedEffect(link) {
                    link?.let {
                        openedLink.value = null
                        sync.fillFromLink(it)
                        screen = Screen.SYNC
                    }
                }
                val reveal by revealTask.collectAsStateWithLifecycle()
                LaunchedEffect(reveal) { if (reveal != null) screen = Screen.TODAY }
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
                            actions = edits,
                            reveal = reveal,
                            onRevealed = { revealTask.value = null },
                            revealIndex = today::revealOnToday,
                            onNoteAction = ::openNoteSettings,
                            onNoteDismiss = today::dismissReminderNote,
                            detail = today.detail.detail,
                            detailActions = detailActions,
                            candidates = today.detail.candidates,
                            detailStack = today.detail.open,
                            search = remember(today) {
                                SearchUi(today.search.query, today.search.state, today.search::setQuery, today.search::showMore, today.search::refresh, today::revealOn)
                            },
                        )
                    }
                    Screen.SYNC -> {
                        val state by sync.state.collectAsStateWithLifecycle()
                        val lan = rememberLanAccess()
                        BackHandler { if (!sync.back()) leave() }
                        SyncScreen(
                            state,
                            SyncActions(
                                back = { if (!sync.back()) leave() },
                                // Android 17+: local network access is asked when pairing starts.
                                choose = { mode -> if (mode == Pairing.Mode.CHOICES) sync.choose(mode) else lan.thenChoose(mode) },
                                syncNow = sync::syncNow,
                                askUnpair = sync::askUnpair,
                                cancelUnpair = sync::cancelUnpair,
                                confirmUnpair = sync::confirmUnpair,
                                pairAgain = sync::pairAgain,
                                allowLan = lan.allow,
                                pairingContent = { p ->
                                    when (p.mode) {
                                        Pairing.Mode.PASTE ->
                                            PasteLink(p, sync::setText, { sync.pair() }, { sync.choose(Pairing.Mode.CHOICES) }, lan.allow)
                                        Pairing.Mode.SCAN -> QrScanner(
                                            p,
                                            (application as DayplanApp).qrSource,
                                            onCode = sync::scanned,
                                            onCancel = { sync.choose(Pairing.Mode.CHOICES) },
                                            onPaste = { sync.choose(Pairing.Mode.PASTE) },
                                            onSettings = ::openAppSettings,
                                        )
                                        Pairing.Mode.CHOICES -> Unit
                                    }
                                },
                            ),
                        )
                    }
                }
            }
        }
    }

    /** Local network access (Android 17+): asked when pairing starts and from Allow. */
    private class LanAccess(val thenChoose: (Pairing.Mode) -> Unit, val allow: () -> Unit)

    @androidx.compose.runtime.Composable
    private fun rememberLanAccess(): LanAccess {
        var pending by androidx.compose.runtime.remember { mutableStateOf<Pairing.Mode?>(null) }
        var fromAllow by androidx.compose.runtime.remember { mutableStateOf(false) }
        // Scanning also needs the camera, asked only on Scan (never before, never in the background).
        val camera = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
            sync.setCameraDenied(
                when {
                    granted -> null
                    shouldShowRequestPermissionRationale(Manifest.permission.CAMERA) -> CameraDenied.DENIED
                    else -> CameraDenied.PERMANENTLY
                },
            )
            sync.choose(Pairing.Mode.SCAN)
        }
        val afterLan = { mode: Pairing.Mode ->
            if (mode == Pairing.Mode.SCAN && checkSelfPermission(Manifest.permission.CAMERA) != PackageManager.PERMISSION_GRANTED) {
                camera.launch(Manifest.permission.CAMERA)
            } else {
                if (mode == Pairing.Mode.SCAN) sync.setCameraDenied(null)
                sync.choose(mode)
            }
        }
        val launcher = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
            sync.setLanDenied(!granted)
            pending?.let(afterLan)
            pending = null
            // Denied for good: the system shows no dialog any more, so Allow opens the app's settings.
            if (!granted && fromAllow && !shouldShowRequestPermissionRationale(Manifest.permission.ACCESS_LOCAL_NETWORK)) {
                openAppSettings()
            }
            fromAllow = false
        }
        // The user may grant it in the system settings: read it again whenever the page resumes.
        LifecycleEventEffect(Lifecycle.Event.ON_RESUME) { sync.setLanDenied(!hasLanAccess(this@MainActivity)) }
        return LanAccess(
            thenChoose = { mode ->
                if (needsLanRequest(Build.VERSION.SDK_INT, hasLanAccess(this))) {
                    pending = mode
                    launcher.launch(Manifest.permission.ACCESS_LOCAL_NETWORK)
                } else {
                    afterLan(mode)
                }
            },
            allow = {
                if (needsLanRequest(Build.VERSION.SDK_INT, hasLanAccess(this))) {
                    fromAllow = true
                    launcher.launch(Manifest.permission.ACCESS_LOCAL_NETWORK)
                }
            },
        )
    }

    private fun openAppSettings() {
        startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", packageName, null)))
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        take(intent)
    }

    /** Takes a dayplan://pair or dayplan://setup link from a VIEW intent. */
    /**
     * Reminders' access (android-alarms): the notification permission is asked once, in the
     * foreground, when the core first has an active reminder (AC-11); coming back to the app or
     * answering the prompt re-reads the access for Today's note and re-arms the wake-up from the
     * core (allowed again → armed, AC-12).
     */
    @Composable
    private fun ReminderAccess() {
        val app = application as DayplanApp
        val next by app.reminderStatus.next.collectAsStateWithLifecycle()
        // Assumed asked until the stored value arrives, so nothing is asked twice.
        val asked by app.prefs.notificationsAsked.collectAsStateWithLifecycle(initialValue = true)
        val prompt = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
            // The prompt's outcome, once (spec Observability; no task data).
            Log.i(LogcatSink.TAG, "notification permission ${if (granted) "granted" else "denied"}")
            accessChanged()
        }
        LaunchedEffect(next, asked) {
            val granted = checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED
            if (shouldAskNotifications(Build.VERSION.SDK_INT, granted, asked, next)) {
                app.prefs.setNotificationsAsked()
                prompt.launch(Manifest.permission.POST_NOTIFICATIONS)
            }
        }
        LifecycleEventEffect(Lifecycle.Event.ON_RESUME) { accessChanged() }
    }

    /** The notification or exact-alarm access may have changed: Today's note and the wake-up follow. */
    private fun accessChanged() {
        today.refreshAccess()
        val app = application as DayplanApp
        val ready = app.core.state.value as? CoreState.Ready ?: return
        app.scope.launch(Dispatchers.IO) {
            try {
                app.rearm(ready.planner)
            } catch (e: Exception) {
                if (e is kotlinx.coroutines.CancellationException) throw e
                Log.w(LogcatSink.TAG, "reminder re-arm on resume failed: ${e.javaClass.simpleName}")
            }
        }
    }

    /** A reminder note's fix: the app's notification settings, or (Android 12) Alarms & reminders. */
    private fun openNoteSettings(kind: ReminderNoteKind) {
        val intent = when {
            kind == ReminderNoteKind.NOTIFICATIONS_OFF ->
                Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS).putExtra(Settings.EXTRA_APP_PACKAGE, packageName)
            Build.VERSION.SDK_INT >= Build.VERSION_CODES.S ->
                Intent(Settings.ACTION_REQUEST_SCHEDULE_EXACT_ALARM, Uri.parse("package:$packageName"))
            else -> null
        }
        if (intent == null) openAppSettings() else startActivity(intent)
    }

    private fun take(intent: Intent?) {
        intent?.getStringExtra(EXTRA_REVEAL)?.let { revealTask.value = it }
        if (intent?.action != Intent.ACTION_VIEW) return
        val link = intent.dataString ?: return
        if (link.startsWith("dayplan://")) openedLink.value = link
    }
}

/**
 * Whether to ask for the notification permission now: Android 13+ ([sdk]), not [granted], never
 * [asked] before, and a reminder matters ([next], the core's next reminder, isn't null).
 */
fun shouldAskNotifications(sdk: Int, granted: Boolean, asked: Boolean, next: Instant?): Boolean =
    sdk >= Build.VERSION_CODES.TIRAMISU && !granted && !asked && next != null
