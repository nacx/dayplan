# Design: Android reminder alarms (exact alarms, notifications, snooze)
Spec: ./spec.md · Exemplar feature: android-sync (`SyncDriver` / `SyncWorker` / `WorkManagerJobs` behind
`sync/SyncContracts.kt` seams, composed in `DayplanApp`; #76) · Visual option: **B · Card note**, chosen from
the 3-option prototype (`design-options.html`, https://claude.ai/artifact/KtxvyhyB47BmeYQowsnQyC)

## Overview
Android, plus one small bridge function. **No core, domain or public API change.** The core already provides:
- `WatchNextReminder`: the instant to arm.
- `WatchReminders`: consumes what is due and applies the ADR 0037 hold.
- `SetReminder`: snoozes.
- `WatchChanges`: completions and deletes.
- `CoreHandle.syncNow`: a sync pass from the background (ADR 0040).

The one Go addition is `bridge.SnoozeAt`. The snooze instant is stored and synced, so it comes from Go's
`domain.SnoozeAt` through the bridge, the way `ParseLink` exposes Go's parser. It is not a Kotlin copy.

A new Kotlin package `dev.nacx.dayplan.remind` holds the platform side of ADR 0031.
- **Arming.** One alarm (`AlarmManager`, behind a `WakeUps` seam) is armed from `WatchNextReminder`.
- **Re-arming.** It is re-armed by a foreground follower (`ReminderFollower`, the `SyncDriver` analogue), by the
  background sync job (through a `BackgroundHooks` seam that `DayplanApp` composes), by every wake-up and
  snooze, and by a re-arm receiver on boot, app update and exact-alarm permission change.
- **The wake-up.** `WakeRun` runs in a `goAsync` receiver.
  - It watches `WatchReminders` and `WatchNextReminder`, and posts a notification per `DueReminder` (behind a
    `ReminderNotifications` seam).
  - While the next instant stays in the past on a paired phone (a hold), it runs `syncNow` passes so the hold
    releases on a real attempt.
  - Once the next instant is more than `END_MARGIN_MS` in the future (or none), it keeps draining
    `WatchReminders` for a short quiet grace, because the core announces the next instant before it delivers
    the reminder. The margin is checked again just before the streams are cancelled: the core consumes a
    reminder when it sends it to the registered watchers, so a stream must never be cancelled while one can
    come due.
  - Then it pushes the consumption with one short pass, re-arms, and ends.
- **Today** gets the permission prompt, the option-B note card, reveal-on-tap with a one-time flash, and the
  keyboard fix (clear focus on `ON_STOP`). It reaches reminder state only through a narrow `ReminderStatus`
  seam, so `today/` never imports `remind/`.

Nothing runs between wake-ups (ADR 0031's battery rule). The process lives only for a wake-up run (≤ ~30 s), a
snooze, a re-arm, or the existing sync job.

## Diagrams

Placement and dependency direction. Feature packages (`remind/`, `sync/`, `today/`) never import each other.
They meet in neutral seams in `core/` and in `DayplanApp`. Legend: **new** = solid accent,
*changed* = dashed, existing = grey.
```mermaid
flowchart LR
  subgraph OS["Android OS"]
    AM[AlarmManager]
    NM[NotificationManager]
    BOOT["boot / package replaced / exact-alarm access changed"]
  end
  subgraph App["android/ (dev.nacx.dayplan)"]
    DA["DayplanApp (composes)"]
    subgraph corep["core/ (neutral seams)"]
      CH[CoreHolder]
      SEAMS["ForegroundSource (moved) / BackgroundHooks / ReminderStatus / EXTRA_REVEAL"]
    end
    subgraph remind["remind/ (new)"]
      RCV["WakeReceiver / SnoozeReceiver / RearmReceiver"]
      WR[WakeRun]
      RA[Rearm]
      RF[ReminderFollower]
      WD[withdrawDuring]
      SEAM2["AlarmWakeUps / SystemNotifications"]
      RH[RemindHooks]
    end
    SW["sync/SyncWorker"]
    TD["today/ TodayViewModel + TodayScreen"]
    MA[shell/MainActivity]
    UIT["ui/Times.kt (shortTime moved, lateText)"]
  end
  subgraph Go["Go via mobile/bridge"]
    P["PlannerService streams + SetReminder"]
    S["syncNow"]
    SZ["bridge.SnoozeAt (new) → domain.SnoozeAt"]
  end
  AM --> RCV
  BOOT --> RCV
  RCV --> WR
  RCV --> RA
  WR --> RA
  WR --> WD
  RF --> RA
  RF --> WD
  RA --> SEAM2
  WR --> SEAM2
  SEAM2 --> AM
  SEAM2 --> NM
  SEAM2 --> UIT
  RF --> SEAMS
  SW --> SEAMS
  TD --> SEAMS
  TD --> UIT
  MA --> TD
  MA --> SEAMS
  DA --> RF
  DA --> RH
  DA -->|openTask PendingIntent| SEAM2
  RH --> WD
  RH --> RA
  SEAM2 --> SEAMS
  RF --> SEAM2
  DA --> SEAMS
  RCV --> CH
  CH --> P
  CH --> S
  CH --> SZ
  classDef new fill:#fde3d6,stroke:#f2541b,stroke-width:2px,color:#18181b
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:5 4,color:#18181b
  classDef existing fill:#eee,stroke:#999,color:#333
  class RCV,WR,RA,RF,WD,SEAM2,SZ,RH new
  class DA,SEAMS,SW,TD,MA,UIT,CH changed
  class P,S,AM,NM,BOOT existing
```

Seams and implementations (names match "Interfaces & contracts").
```mermaid
classDiagram
  class WakeUps {
    <<interface>>
    +canExact() Boolean
    +arm(at: Instant, exact: Boolean)
    +cancel()
  }
  class ReminderNotifications {
    <<interface>>
    +enabled() Boolean
    +post(note: ReminderNote, now: Instant)
    +withdraw(taskId: String)
  }
  class ReminderStatus {
    <<interface>>
    +next: StateFlow~Instant?~
    +notificationsOn() Boolean
    +canExact() Boolean
  }
  class BackgroundHooks {
    <<interface>>
    +aroundSync(ready: CoreState.Ready, pass: suspend () -> Unit)
  }
  class ForegroundSource {
    <<interface>>
    +foreground: StateFlow~Boolean~
  }
  class CoreHandle {
    <<interface>>
    +syncNow(timeoutMs: Long)
    +snoozeAt(choice: String, nowMs: Long, zone: String) Long
  }
  class AlarmWakeUps
  class SystemNotifications
  class ReminderFollower {
    +next: StateFlow~Instant?~
    +start()
  }
  class Rearm {
    +invoke(planner, afterWake: Boolean) Arm
    +apply(next: Instant?, afterWake: Boolean) Arm
  }
  class WakeRun {
    +run(ready: CoreState.Ready) WakeResult
  }
  class FakeWakeUps
  class RemindHooks
  class NoHooks
  RemindHooks ..|> BackgroundHooks
  NoHooks ..|> BackgroundHooks
  RemindHooks --> Rearm
  ReminderFollower --> WakeUps
  class FakeNotifications
  AlarmWakeUps ..|> WakeUps
  FakeWakeUps ..|> WakeUps
  SystemNotifications ..|> ReminderNotifications
  FakeNotifications ..|> ReminderNotifications
  ReminderFollower ..|> ReminderStatus
  Rearm --> WakeUps
  Rearm --> ReminderNotifications
  WakeRun --> ReminderNotifications
  WakeRun --> Rearm
  WakeRun --> CoreHandle
  ReminderFollower --> Rearm
  ReminderFollower --> ForegroundSource
  ReminderFollower --> ReminderNotifications
```

The wake-up on a paired phone with one fresh and one late reminder (AC-1, AC-7). The failure path is
notifications being off (AC-12).
```mermaid
sequenceDiagram
  participant AM as AlarmManager
  participant R as WakeReceiver (goAsync)
  participant W as WakeRun
  participant C as Core (bridge)
  participant N as ReminderNotifications
  AM->>R: alarm broadcast
  R->>C: CoreHolder.ensureOpen() (≤ OPEN_MS)
  R->>W: run(ready)
  alt notifications off
    W->>N: enabled() = false
    W->>W: rearm.apply(null) → WakeUps.cancel(), consume nothing
  else notifications on
    par due reminders
      W->>C: WatchReminders
      C-->>W: (empty: live)
      C-->>W: DueReminder(fresh, late=false)
      W->>N: post(fresh)
    and next instant
      W->>C: WatchNextReminder
      C-->>W: remind_at ≤ now (late one held, ADR 0037)
      W->>C: syncNow(HOLD_PASS_MS) (paired only, again after HOLD_PAUSE_MS while still ≤ now)
      C-->>W: remind_at > now (or unset)
    end
    C-->>W: DueReminder(late, late=true) (may arrive after the next instant)
    W->>N: post(late, "Was due 14:02")
    W->>W: drain WatchReminders until quiet for DRAIN_QUIET_MS
    W->>C: syncNow(PUSH_MS) (push the consumption, skipped unpaired)
    W->>W: rearm(planner, afterWake = !settled) → WakeUps.arm(…)
  end
  R->>R: pendingResult.finish()
```

Snooze from the notification (AC-8, AC-9a).
```mermaid
sequenceDiagram
  participant U as User
  participant S as SnoozeReceiver (goAsync)
  participant C as Core (bridge)
  participant N as ReminderNotifications
  U->>S: action "1 hour" (taskId, Snooze.ONE_HOUR)
  S->>N: withdraw(taskId)
  S->>C: handle.snoozeAt("1h", nowMs, zoneId) → at
  S->>C: SetReminder(client android-reminders, taskId, at)
  alt ok
    S->>C: syncNow(PUSH_MS)
    S->>S: rearm(planner)
  else NOT_FOUND / FAILED_PRECONDITION / core failed
    S->>S: log (task id only), nothing shown
  end
```

The one alarm per process run, as a function of the core's next instant and the permissions.
```mermaid
stateDiagram-v2
  [*] --> None
  None --> Exact: next set, notifications on, canExact
  None --> Inexact: next set, notifications on, not canExact
  Exact --> Inexact: exact access revoked (Android 12)
  Inexact --> Exact: access granted (permission-changed broadcast)
  Exact --> Retry: run ended unsettled (next still past)
  Retry --> Exact: RETRY_MS later, re-read
  Exact --> None: no next, or notifications off
  Inexact --> None: no next, or notifications off
  Exact --> Exact: next moved (same PendingIntent)
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `mobile/bridge` `SnoozeAt(choice string, nowMillis int64, zone string) (int64, error)` | Go composition (bridge) | new | `domain.SnoozeAt` in the given zone (`time.LoadLocation`; unknown zone → `time.Local`); choice `10m`/`1h`/`tomorrow`, an unknown choice is an error. A package function like `ParseLink`, with a table test |
| `core/CoreHandle` (+ `GoCore`, test `FakeHandle`) | Android app | changed | `snoozeAt(choice, nowMs, zone): Long` |
| `core/Foreground.kt` | Android app | changed (moved) | `ForegroundSource` moves from `sync/SyncContracts.kt` (a process-wide seam) |
| `core/BackgroundHooks.kt` | Android app | new | `interface BackgroundHooks { suspend fun aroundSync(ready, pass) }`; `SyncWorker` calls `app.backgroundHooks.aroundSync(ready) { syncNow(...) }` (default: just runs `pass`) |
| `core/ReminderStatus.kt`, `core/Reveal.kt` | Android app | new | `interface ReminderStatus` (next, notificationsOn, canExact): what Today and `MainActivity` read; `EXTRA_REVEAL` |
| `ui/Times.kt` | Android app | new (move + add) | `shortTime` moves here from `today/Labels.kt` (24 h); `lateText` (the mirror of `notify.Body`: presentation only) |
| `remind/ReminderContracts.kt` | Android app | new | `WakeUps`, `ReminderNotifications`, `ReminderNote`, `Arm`, constants |
| `remind/Arming.kt` | Android app | new | pure `arm(next, now, notificationsOn, canExact, afterWake): Arm`; `Rearm` (process singleton, `Mutex` around read + arm) |
| `remind/AlarmWakeUps.kt` | Android app | new | `WakeUps` on `AlarmManager`: one `PendingIntent` to `WakeReceiver` (request code 0, `FLAG_IMMUTABLE`), `setExactAndAllowWhileIdle` / `setAndAllowWhileIdle`, `canScheduleExactAlarms()` on API 31–32, true below 31 and on 33+ |
| `remind/SystemNotifications.kt` | Android app | new | `ReminderNotifications` on `NotificationManagerCompat`: the "Reminders" channel (IMPORTANCE_HIGH), category REMINDER, tag = task ID, option-B look, content intent from an injected `openTask: (taskId, day) -> PendingIntent` that `DayplanApp` composes (targets `MainActivity` with `core.EXTRA_REVEAL`, so `remind/` never imports `shell/`), three snooze actions → `SnoozeReceiver`. `enabled()` = app notifications on, the channel not NONE, and `POST_NOTIFICATIONS` granted on 33+ |
| `remind/WakeRun.kt` | Android app | new | one wake-up (sequence above) |
| `remind/ReminderFollower.kt` | Android app | new | `ReminderStatus` impl. While foreground and Ready: `keptStream(WatchNextReminder)` → `next` + `rearm.apply`, and `keptStream(WatchChanges)` → withdraw. `notificationsOn`/`canExact` read the seams |
| `remind/Withdraw.kt` | Android app | new | pure `finishedOrRemoved(WatchChangesResponse): Set<String>`; `withdrawDuring(planner, notes, block)` |
| `remind/WakeReceiver.kt`, `SnoozeReceiver.kt`, `RearmReceiver.kt`, `RemindHooks.kt` | Android app | new | thin `goAsync` glue in `DayplanApp.scope` (open the core with `OPEN_MS`, call the logic, `finish()`); `RemindHooks : BackgroundHooks` = `withdrawDuring` + `rearm` |
| `core/Streams.kt` | Android app | changed | `firstOf(request, open)`: one-shot read of a stream's first message (`Rearm`), next to `keptStream` |
| `DayplanApp` | Android app | changed | exposes `scope`; composes `wakeUps`, `notifications`, `rearm`, `follower` (as `reminderStatus`), `backgroundHooks = RemindHooks(...)` |
| `sync/SyncWorker` | Android app | changed | its pass runs inside `backgroundHooks.aroundSync` (no `remind/` import) |
| `shell/MainActivity` | Android app | changed | `take(intent)` also accepts `EXTRA_REVEAL` → `screen = TODAY` + reveal; notification permission (`shouldAskNotifications(sdk, granted, asked, next)` + `RequestPermission` launcher, at most once, foreground only); `ON_RESUME` → `today.refreshAccess()` |
| `today/TodayViewModel`, `TodayUiState`, `TodayScreen`, `ReminderNoteCard` | Android app | changed / new | `TodayViewModel(holder, prefs, status: ReminderStatus)`. `Ready.reminderNote: ReminderNoteKind?` comes from pure `noteFor(next, notificationsOn, canExact, dismissed)`. `revealIndex(id)`, `dismissReminderNote()`, `refreshAccess()`. The card above the list (option B). `reveal` scrolls and flashes the row once. `ON_STOP` clears focus |
| `prefs/LocalPrefs`, `SharedLocalPrefs`, test `FakePrefs` | Android app | changed | `notificationsAsked`, `dismissedNotes: Flow<Set<ReminderNoteKind>>` (stored as the enum names) |
| `AndroidManifest.xml` | Android app | changed | `POST_NOTIFICATIONS`, `USE_EXACT_ALARM` (declared unconditionally, effective on 33+), `SCHEDULE_EXACT_ALARM` `maxSdkVersion=32`, `RECEIVE_BOOT_COMPLETED`. Receivers: `WakeReceiver`/`SnoozeReceiver` not exported; `RearmReceiver` exported for `BOOT_COMPLETED`, `MY_PACKAGE_REPLACED`, `SCHEDULE_EXACT_ALARM_PERMISSION_STATE_CHANGED`. `windowSoftInputMode="adjustResize\|stateAlwaysHidden"` |
| `res/drawable/ic_notify_check.xml`, strings | Android app | new | the monochrome check glyph (option B small icon), channel name/description, action labels, note texts |
| `test/androidpeer` (+ `Peer.kt`) | test | changed | `/remind`, `/clear-reminder`, `/complete`, `/reminder?id=` for the device tests |
| `docs/adr/0042-android-reminder-delivery.md` | docs | new | see Proposed ADRs |

### Option B (visual), as built
- **Notification:**
  - Small icon: the dayplan check (monochrome vector), tinted with the accent (`setColor(accent)`), so the app
    name and the actions show in accent.
  - Sub-text: "Reminder · HH:mm" (the reminder's time). Title: the task title, or "Untitled task".
  - Text: `lateText` ("Was due 14:02" / "Was due Mon 14:02"), empty when on time.
  - Actions: "10 minutes", "1 hour", "Until tomorrow". The lock-screen public version reads "Reminder".
- **Note card** (`ReminderNoteCard`, above the list card, same margins and `card-shadow` style as the list):
  - Layout: an icon (bell-off or clock, in the warning tone), a title, a one-line explanation, and two 48 dp
    text buttons: Dismiss (muted) and the fix action (accent).
  - NOTIFICATIONS_OFF: "Reminders won't notify here" / "Notifications are off for dayplan. Your Mac still shows
    them." / **Settings**. This opens the app's notification settings (`ACTION_APP_NOTIFICATION_SETTINGS`).
  - MAY_BE_LATE: "Reminders may be a few minutes late" / "Alarms & reminders is off for dayplan, so Android may
    delay them." / **Allow**. This opens `ACTION_REQUEST_SCHEDULE_EXACT_ALARM` on 31–32.
  - TalkBack: one item, title then explanation, with both buttons as their own controls.
- **Reveal:** scroll the target row into view (centered when possible), then flash it once. The flash is the
  same accent tint as the add highlight, fading over 1.2 s; it is skipped under reduced motion.

## Interfaces & contracts
```go
// mobile/bridge
// SnoozeAt returns domain.SnoozeAt(now, choice) in Unix ms, with now in zone (an IANA name; unknown or
// empty → time.Local). choice is "10m", "1h" or "tomorrow"; anything else is an error.
func SnoozeAt(choice string, nowMillis int64, zone string) (int64, error)
```
```kotlin
// core/ (neutral seams)
interface ForegroundSource { val foreground: StateFlow<Boolean> }                 // moved from sync/
interface BackgroundHooks { suspend fun aroundSync(ready: CoreState.Ready, pass: suspend () -> Unit) }
object NoHooks : BackgroundHooks { override suspend fun aroundSync(ready: CoreState.Ready, pass: suspend () -> Unit) = pass() }
interface ReminderStatus {
    /** The core's next reminder while foreground and Ready, else null. */
    val next: StateFlow<Instant?>
    fun notificationsOn(): Boolean
    fun canExact(): Boolean
}
// CoreHandle gains:
fun snoozeAt(choice: String, nowMs: Long, zone: String): Long   // throws on an unknown choice
const val EXTRA_REVEAL = "dev.nacx.dayplan.REVEAL_TASK"   // core/Reveal.kt: the notification → MainActivity scroll hint
// Streams.kt gains:
suspend fun <Req, Res> firstOf(request: Req, open: suspend () -> ServerOnlyStreamInterface<Req, Res>): Res

// ui/Times.kt
fun shortTime(at: Instant, zone: ZoneId): String           // moved, unchanged (24 h)
/** Mirror of notify.Body (presentation): "" on time; "Was due HH:mm" same local day as now, else "Was due EEE HH:mm". */
fun lateText(remindAt: Instant, late: Boolean, now: Instant, zone: ZoneId, locale: Locale): String
```
```kotlin
package dev.nacx.dayplan.remind

interface WakeUps {                       // idempotent; off the main thread
    fun canExact(): Boolean
    fun arm(at: Instant, exact: Boolean)  // replaces any armed wake-up
    fun cancel()
}
data class ReminderNote(val taskId: String, val title: String, val day: LocalDate?, val remindAt: Instant, val late: Boolean)
interface ReminderNotifications {         // off the main thread
    fun enabled(): Boolean
    fun post(note: ReminderNote, now: Instant)   // tag = taskId: replaces
    fun withdraw(taskId: String)                 // no-op when not shown
}
sealed interface Arm { data object None : Arm; data class At(val at: Instant, val exact: Boolean) : Arm }

/**
 * Pure. next = WatchNextReminder (null = none). Notifications off → None (AC-12). A past next arms at once,
 * except right after a wake-up that didn't settle (afterWake): then now + RETRY_MS, so a stuck reminder
 * can't loop the process (ARCH-5).
 */
fun arm(next: Instant?, now: Instant, notificationsOn: Boolean, canExact: Boolean, afterWake: Boolean): Arm

class Rearm(wakeUps: WakeUps, notifications: ReminderNotifications, clock: Clock = Clock.systemUTC()) {
    /** Reads WatchNextReminder's first message and applies it; read + arm under one process-wide Mutex. */
    suspend operator fun invoke(planner: PlannerServiceClientInterface, afterWake: Boolean = false): Arm
    suspend fun apply(next: Instant?, afterWake: Boolean = false): Arm
}

class WakeRun(notifications: ReminderNotifications, rearm: Rearm, clock: Clock = Clock.systemDefaultZone()) {
    /** Never throws; logs. See the sequence diagram. */
    suspend fun run(ready: CoreState.Ready): WakeResult
}
data class WakeResult(val posted: Int, val settled: Boolean, val arm: Arm)
/** Pure: nothing due or held remains by the next instant. */
fun settled(next: Instant?, now: Instant): Boolean          // next == null || next > now + END_MARGIN_MS (re-checked at cancel time)
/** Pure: whether the hold loop runs another pass (paired, still unsettled, time left). */
fun holdPass(settled: Boolean, lastError: SyncPassError?, left: Duration): Boolean   // stops on NOT_PAIRED / UNAUTHORIZED

class ReminderFollower(
    holder: CoreHolder, foreground: ForegroundSource, rearm: Rearm, wakeUps: WakeUps,
    notifications: ReminderNotifications, scope: CoroutineScope, io: CoroutineDispatcher = Dispatchers.IO,
) : ReminderStatus { fun start() }

fun finishedOrRemoved(change: WatchChangesResponse): Set<String>   // removed_ids ∪ upserted with PHASE_DONE
suspend fun <T> withdrawDuring(planner: PlannerServiceClientInterface, notes: ReminderNotifications, block: suspend () -> T): T

enum class Snooze(val action: String, val choice: String) { TEN_MINUTES("snooze-10m", "10m"), ONE_HOUR("snooze-1h", "1h"), TOMORROW("snooze-tomorrow", "tomorrow") }

const val REMINDER_CLIENT = "android-reminders"     // SetReminder client_id ("android-<area>" style)
const val OPEN_MS = 10_000L
const val WAKE_MAX_MS = 15_000L        // > core HoldMax (10 s)
const val HOLD_PASS_MS = 8_000L; const val HOLD_PAUSE_MS = 500L
const val DRAIN_QUIET_MS = 750L        // after settling, until WatchReminders is quiet (ARCH-1)
const val END_MARGIN_MS = 2_000L       // a next instant closer than this keeps the run watching (r2 ARCH-1)
const val PUSH_MS = 5_000L
const val RETRY_MS = 120_000L          // re-arm delay after an unsettled run
```
```kotlin
// today/
enum class ReminderNoteKind { NOTIFICATIONS_OFF, MAY_BE_LATE }
/** Pure: which note to show (null = none). OFF wins over LATE. */
fun noteFor(next: Instant?, notificationsOn: Boolean, canExact: Boolean, dismissed: Set<ReminderNoteKind>): ReminderNoteKind?
/** Pure: the dismissals to clear because their condition no longer holds (so the note can return). */
fun clearedDismissals(next: Instant?, notificationsOn: Boolean, canExact: Boolean, dismissed: Set<ReminderNoteKind>): Set<ReminderNoteKind>
// TodayUiState.Ready gains: val reminderNote: ReminderNoteKind?
class TodayViewModel(holder: CoreHolder, prefs: LocalPrefs, status: ReminderStatus, clock: Clock = …) {
    fun revealIndex(taskId: String): Int?   // the row's index; else its parent's row (subtask of a collapsed parent, from the view); else null
    fun dismissReminderNote()
    fun refreshAccess()                     // re-reads notificationsOn/canExact (called on ON_RESUME)
}
// TodayScreen gains: reveal: String?, onRevealed: () -> Unit, onNoteAction: (ReminderNoteKind) -> Unit
// LocalPrefs gains:
val notificationsAsked: Flow<Boolean>; suspend fun setNotificationsAsked()
val dismissedNotes: Flow<Set<ReminderNoteKind>>; suspend fun setNoteDismissed(kind: ReminderNoteKind, dismissed: Boolean)
// shell/
fun shouldAskNotifications(sdk: Int, granted: Boolean, asked: Boolean, next: Instant?): Boolean   // sdk ≥ 33 && !granted && !asked && next != null
```
`TodayViewModel` owns the dismissal reset. On every state it applies `clearedDismissals` through `prefs`,
so a note comes back only when its problem clears and then returns.

## Data model & migrations
None in the core. Two SharedPreferences keys in the existing "dayplan" file (`notificationsAsked`,
`dismissedNotes`). `PendingIntent`s carry the task ID, its day and the snooze choice, never the title.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|------------|--------|------------------------|---------------|
| Next instant, consumption, hold | reuse | `WatchNextReminder`, `WatchReminders`, `core.Syncer` (ADR 0037) | Built for this (ADR 0031) |
| Releasing the hold in the background | reuse | `CoreHandle.syncNow` | `Attempt` only signals the stopped loop. A `syncNow` pass that starts after the hold registered releases it (any outcome); repeated while unsettled, only when paired |
| Snooze instant | reuse via bridge (extend) | `bridge.SnoozeAt` → `domain.SnoozeAt` | A stored, synced value: no Kotlin copy of a domain rule (ADR 0028; `ParseLink` precedent) |
| Late text | new (presentation mirror) | `ui/Times.lateText` ↔ `notify.Body` | Presentation only, like the `Labels.kt` ports; header comment names the source |
| 24 h time | reuse (move) | `shortTime` → `ui/Times.kt` | Shared by `today/` and `remind/` without a package cycle |
| Opening the core from a receiver | reuse | `CoreHolder.ensureOpen` + `OPEN_MS` pattern (`SyncWorker`) | Same process singleton |
| Long-lived streams | reuse | `keptStream` | Never copy the loop |
| One-shot stream read | new | `firstOf` in `core/Streams.kt` | Only a test helper exists (`watchDayFirst`) |
| Foreground gating | reuse (move) | `ForegroundSource` → `core/` | Now used by `sync/` and `remind/` |
| Foreground follower | new (imitates) | `ReminderFollower` | `SyncDriver`'s shape |
| Withdraw on finish/delete | new | `finishedOrRemoved` over `WatchChanges` | The Mac's `deliverer.changed` rule; no new RPC |
| Permission request | extend | `MainActivity`'s `RequestPermission` launcher + `ON_RESUME` re-read + settings intents | Same pattern as camera/LAN |
| Persisted flags | extend | `LocalPrefs` / `SharedLocalPrefs` / `FakePrefs` | Existing seam |
| Scroll + flash | extend | hoisted `listState.animateScrollToItem` + the add flash | Rows keyed by task ID |
| Note card | new | `today/ReminderNoteCard` | Option B; the list card's surface and shadow |

No **Extract**. The two moves (`ForegroundSource`, `shortTime`) relocate existing code, and their callers are
updated in the same slice.

## Architecture compliance
| Rule | How this design honors it |
|------|---------------------------|
| Kotlin owns only the platform (ADR 0028); screens read core views (ADR 0039) | What is due, consumption, the hold, the next instant and the snooze instant all come from Go. Kotlin arms, posts, formats (`lateText` is presentation) and decides UI notes |
| One `CoreHolder` per process | Receivers use `DayplanApp.core` |
| Generated clients never on the main thread | Receivers and the follower run in `DayplanApp.scope` (Default/IO). `goAsync` keeps the broadcast alive |
| `core/` never imports feature packages; features don't import each other | `remind/`, `sync/` and `today/` meet only through `core/` seams (`ForegroundSource`, `BackgroundHooks`, `ReminderStatus`, `EXTRA_REVEAL`) and `ui/Times.kt`. `shell/` is composition-side: no feature package imports it, and the activity `PendingIntent` is composed in `DayplanApp` |
| No Google services; WorkManager on demand | AlarmManager and NotificationManager only |
| Streams in the background (ADR 0040: "nothing streams in the background") | Refined in ADR 0042. Bounded in-process streams may run during a background run: `WakeRun` (≤ `WAKE_MAX_MS`) and `withdrawDuring` around the sync job's pass (≤ 60 s). Long-lived ones run only in the foreground. A `WatchChanges` ABORTED during a big pull loses those withdrawals (the notification stays until dismissed): accepted |
| Permissions from user actions only (conventions) | **Exception settled by the spec**: `POST_NOTIFICATIONS` is asked in the foreground when a reminder first matters (Mac parity). It is never asked from the background. An inbox entry refines the convention |
| Platform calls above minSdk 26 guarded | `canScheduleExactAlarms` (31), `POST_NOTIFICATIONS` (33), exact-alarm settings intent (31) behind `SDK_INT` |
| License headers; androidTest `/* … */` | As usual |

## AC → component map
| AC | Components | Test level |
|----|------------|-----------|
| AC-1 | `WakeRun`, `WakeReceiver`, `AlarmWakeUps`, `SystemNotifications` | JVM (`WakeRun` over `FakeTransport` streams); device (real alarm at the next minute; peer sees the reminder consumed) |
| AC-2 | `WakeRun`, `SystemNotifications` (tag) | JVM; device (two reminders in the AC-1 minute) |
| AC-3 | `WakeRun` + `Rearm` | JVM; device (armed instant from `dumpsys alarm`) |
| AC-4 | `ReminderFollower`, `RemindHooks` via `SyncWorker` | JVM; device (peer moves/clears → armed instant changes) |
| AC-5 | `RearmReceiver`, manifest | device (receiver invoked with the system intents; registration via `queryBroadcastReceivers`) |
| AC-6 | `WakeRun`, `lateText` | JVM (`lateText` table; unpaired late → posted at once, no `syncNow` loop); device (alarm cancelled, wait past T+1 min, fire) |
| AC-7 | `WakeRun` hold loop, `holdPass` | JVM (next past → `syncNow`; settles on release; `WAKE_MAX_MS`; **next instant before the `DueReminder` still posts**, ARCH-1; **next 500 ms ahead, delivered at 700 ms → posted**, r2 ARCH-1); Go acceptance (existing hold tests); device with the peer (`/clear-reminder`, `/complete`, `/hang`) |
| AC-8 | `SnoozeReceiver`, `bridge.SnoozeAt` | Go table test (`SnoozeAt` incl. zone); JVM (receiver logic over `FakeHandle`); device (send the action's `PendingIntent`; peer reads the reminder; re-armed instant) |
| AC-9 | `SnoozeReceiver` errors, `ReminderFollower`, `withdrawDuring` | JVM (`finishedOrRemoved`); device |
| AC-10 | `MainActivity.take`, `TodayViewModel.revealIndex`, `TodayScreen` | JVM (`revealIndex` incl. collapsed parent); device (send the content intent; row visible) |
| AC-11 | `shouldAskNotifications`, `LocalPrefs.notificationsAsked` | JVM; device on an API 33+ AVD (UiAutomator sees and denies the dialog) |
| AC-12 | `arm` (None), `WakeRun` (enabled check), `noteFor` | JVM; device (`pm revoke` POST_NOTIFICATIONS; nothing armed or consumed; card shown) |
| AC-13 | `AlarmWakeUps.canExact`, `arm`, `noteFor` | JVM; device on an API 31/32 AVD (`appops set … SCHEDULE_EXACT_ALARM deny`); on 33+, no prompt |
| AC-14 | `arm` → None, `WakeUps.cancel` | JVM; device (`dumpsys alarm` shows none) |
| AC-15 | `TodayScreen` `ON_STOP` clearFocus, `stateAlwaysHidden` | device (focus field, Home, relaunch → IME hidden, field unfocused; android-editing AC-10 still passes) |
| AC-16 | logs in `remind/` | review trace + a JVM test with a recording log seam: no line contains the title |

Device tests that wait a real minute are grouped (one pair of reminders serves AC-1/2/3, one late case
serves AC-6/7). That adds about 4–6 minutes. The core's clock can't be faked on the device (the bridge uses
`SystemClock`).

## Security considerations
- `WakeReceiver` and `SnoozeReceiver` are `exported=false`. They are reached only through the app's own
  `FLAG_IMMUTABLE` `PendingIntent`s, whose extras are validated (a non-UUID ID or an unknown choice is
  ignored). `RearmReceiver` is exported for system broadcasts and reads no extras: it only re-arms from the
  core.
- The content intent targets `MainActivity` explicitly. `EXTRA_REVEAL` is only a scroll hint: an unknown ID
  scrolls nowhere.
- Logs carry task IDs and instants, never titles (AC-16). On the lock screen the visibility is PRIVATE, with a
  public version that reads "Reminder".
- `USE_EXACT_ALARM` limits Play distribution to reminder/calendar apps (accepted, settled).

## Alternatives considered
### Expedited WorkManager job instead of a `goAsync` receiver — rejected
Quotas can defer expedited work, and it adds a hop. A receiver started by an exact alarm runs at once and is
bounded (≈ 30 s). This is reconsidered if ARCH-8's check shows alarm broadcasts on the foreground queue.
### Start the sync loop for the wake-up — rejected
Stopping the loop races `SyncDriver` when the app comes to the foreground mid-run, and `Stop` cancels the
pass that pushes the consumption.
### A Go change: `Attempt` runs a one-shot pass when the loop is stopped — rejected for now
It changes `syncclient`'s contract (ADR 0037) for one caller. Paired-only `syncNow` passes do the same job.
### A Kotlin copy of `domain.SnoozeAt` — rejected (critique ARCH-2)
The value is stored and synced, so a drift would become data. The bridge function costs one exported
function and a table test.
### `setAlarmClock` — rejected
It shows an alarm icon and the user's "next alarm", which the spec rules out.
### Faking the core clock on the device — rejected
It would add a production entry point for tests.
### Visual options A (quiet line) and C (snackbar) — not chosen
User pick: B, whose notification reads as dayplan's in a busy shade and whose card explains the fix.

## Risks & open points
- **ARCH-8: the receiver's time budget.** The design assumes alarm broadcasts use the background queue
  (60 s). The first build slice checks it on the API 37 AVD: a wake run held ~20 s by the peer's `/hang`, then
  `dumpsys activity broadcasts` and logcat for an ANR. If it ANRs, the run moves to expedited work, or the
  receiver path is capped below 10 s with the push left to the sync job.
- **OEM battery management (Nord 4).** Checked by hand during build (settled: no hint for now).
- **First hold pass ordering.** A pass that started before the hold registered doesn't count. The loop starts
  another one, so at most one pass is wasted, and the worst case is `HoldMax`.
- **Duplicate posts.** Overlapping runs (an alarm and a boot re-arm) can both receive a `DueReminder`. The
  tag replaces, so the user sees one notification.
- **Spec wording on 24 h.** The spec says "(the phone's locale/24h setting)". The app shows 24 h everywhere
  (`shortTime`), so the design keeps 24 h with the locale's weekday name. To confirm at the gate.
- The permission prompt is a deliberate exception to "permissions from user actions only".

## Proposed ADRs
`docs/adr/0042-android-reminder-delivery.md` (0041 is the highest on `origin/mobile`; no in-flight claim),
written in build. It covers:
- the wake-up run: a bounded `goAsync` receiver that consumes through `WatchReminders`, ends when the next
  instant is beyond a margin, after a quiet drain (never cancels while one can come due), and pushes with one pass;
- the hold released by paired-only `syncNow` passes;
- the retry delay after an unsettled run;
- withdrawal over `WatchChanges` while the core runs;
- the re-arm sources, through the `BackgroundHooks` / `ReminderStatus` seams;
- `bridge.SnoozeAt`;
- `USE_EXACT_ALARM` + `SCHEDULE_EXACT_ALARM` (maxSdk 32);
- notifications off means no alarm and no consumption;
- the refinement of ADR 0040: bounded in-process streams during background runs.

It amends ADR 0031 (permissions bullet: exact alarms granted at install on 13+, and the notification prompt
when a reminder first matters).
