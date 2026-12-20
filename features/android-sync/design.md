# Design: Android sync (QR pairing, NSD discovery, sync triggers, status)
Spec: ./spec.md · Exemplar features: android-today (Kotlin screen + view model over a core stream, FakeCore
JVM acceptance, Go acceptance on `bridge.Open`), mac-hub-pairing (join/status/reset UX, `discovery_test.go`
address order), android-skeleton (bridge callbacks `LogSink`/`StreamListener`, `CoreHandle` seam)

## Overview
The Go side already pairs, syncs and computes status. This feature adds the **Android platform half**
(ADR 0028: Kotlin owns only the platform) plus three small, additive bridge calls that Kotlin can't do
without product rules:

- **Bridge (`mobile/bridge`)**: a Kotlin-implemented `NsdDiscoverer` callback passed to `Open` and adapted
  to `syncclient.Discoverer` (ADR 0038 anticipated it); `SyncNow(timeoutMs)`, one bounded pass that joins
  the live loop when it runs (Sync now, background job); `ParseLink(text)`, so the screen can show a
  tapped link's addresses with Go's own parser; fixed `ErrUnauthorizedMessage`/`ErrSyncTimeoutMessage`.
- **Sync client (`syncclient`)**: passes never overlap (a `SyncOnce` and the loop's pass are serialised).
- **Kotlin (`android/…/sync`)**: a process-scoped `SyncDriver` (foreground ⇄ live loop, schedules the
  WorkManager job while paired), `SyncWorker` (one `SyncNow(60 s)` per run), `NsdBrowser` (NsdManager,
  only during a Discover call), `SyncViewModel` over `WatchSyncStatus` + `JoinWorker` + `ResetSync`,
  `SyncScreen` (option A: full page, grouped rows) with an in-place `QrScanner` (CameraX + ZXing core,
  no Google Play services), `SyncLabels` (Kotlin port of the Mac's status wording, phone variants), and a
  status-toned `SyncEntry` glyph in Today's date row.
- **Shell**: `MainActivity` switches Today ⇄ Sync with saved state and `BackHandler` (no navigation
  library) and receives `dayplan://pair|setup` VIEW intents (`singleTop`, `onNewIntent`).
- The debug seed is deleted.

Visual: **option A "Corner glyph"** from the 3-option prototype
(https://claude.ai/artifact/3cpkRYVpKqz8ACx5GRPH2h), **with the glyph tinted by the status tone** (user
choice): green synced, yellow waiting/offline, red attention/removed, faint unpaired; the red attention dot
stays for > 1 day failing and removed (spec AC-24/25 require a mark, color alone isn't enough for
color-blind users or TalkBack).

## Diagrams

Placement: what changes in each layer (legend: green = new, dashed orange = changed, grey = existing).
```mermaid
flowchart LR
  classDef new fill:#e7f5ec,stroke:#3f8f5a,color:#111
  classDef changed fill:#fff4ec,stroke:#f2541b,stroke-dasharray:4 3,color:#111
  classDef existing fill:#f1f1f3,stroke:#a1a1aa,color:#111
  subgraph Android["android/ (Kotlin, platform only)"]
    MA[shell/MainActivity<br/>Today ⇄ Sync, VIEW intent]:::changed
    TS[today/TodayScreen<br/>SyncEntry slot]:::changed
    SS[sync/SyncScreen + QrScanner]:::new
    SVM[sync/SyncViewModel + SyncLabels]:::new
    SD[sync/SyncDriver]:::new
    SW[sync/SyncWorker]:::new
    NB[sync/NsdBrowser]:::new
    CH[core/CoreHandle, GoCore]:::changed
  end
  subgraph Bridge["mobile/bridge (composition root)"]
    BO[Open + NsdDiscoverer]:::changed
    BN[SyncNow / ParseLink]:::new
  end
  subgraph Go["internal/"]
    SC[adapter/syncclient<br/>Discoverer, passes serialised]:::changed
    CTL[adapter/syncctl<br/>SyncControlService]:::existing
    SL[synclink<br/>Parse, ServiceType]:::changed
  end
  WM[(WorkManager)]:::existing
  NSD[(NsdManager)]:::existing
  WK[(Mac hub / worker)]:::existing
  MA --> TS & SS
  SS --> SVM
  SVM -->|JoinWorker, ResetSync, WatchSyncStatus| CH
  SD -->|startSync/stopSync| CH
  SD --> WM
  WM --> SW -->|syncNow 60s| CH
  CH --> BO & BN
  BO -->|WithDiscovery| SC
  BO -.->|Discover callback| NB --> NSD
  APP[DayplanApp<br/>composes CoreHolder open seam]:::changed
  APP -->|"openGo with nsd"| CH
  APP -->|builds| NB
  BN --> SC & SL
  CH -->|Connect over transport| CTL --> SC
  SC -->|HTTPS pinned| WK
```

Interfaces and implementations (names match "Interfaces & contracts").
```mermaid
classDiagram
  class NsdDiscoverer {
    <<interface>>
    +Discover(fingerprint string, timeoutMs int64) string
  }
  note for NsdDiscoverer "Go: returns (string, error)"
  class Discoverer {
    <<interface>>
    +Discover(ctx Context, fingerprint string) URLs
  }
  note for Discoverer "Go: returns ([]string, error)"
  class nsdAdapter {
    -k NsdDiscoverer
    +Discover(ctx Context, fingerprint string) URLs
  }
  class NsdBrowser
  class FakeNsd
  nsdAdapter ..|> Discoverer
  nsdAdapter --> NsdDiscoverer
  NsdBrowser ..|> NsdDiscoverer
  FakeNsd ..|> NsdDiscoverer
  class CoreHandle {
    <<interface>>
    +startSync()
    +stopSync()
    +syncOnce()
    +syncNow(timeoutMs Long)
    +parseLink(text String) LinkInfo?
    +close()
  }
  class GoCore
  class FakeHandle
  GoCore ..|> CoreHandle
  FakeHandle ..|> CoreHandle
  class CoreHolder {
    +state StateFlow~CoreState~
    +ensureOpen()
  }
  CoreHolder --> CoreHandle
  class ForegroundSource {
    <<interface>>
    +foreground StateFlow~Boolean~
  }
  class SyncJobs {
    <<interface>>
    +schedule()
    +cancel()
  }
  class SyncDriver {
    +start()
  }
  SyncDriver --> CoreHolder
  SyncDriver --> ForegroundSource
  SyncDriver --> SyncJobs
  class SyncWorker {
    +doWork() Result
  }
  SyncWorker --> CoreHolder
  SyncWorker --> ForegroundSource
  SyncWorker --> SyncJobs
  class WorkManagerJobs
  WorkManagerJobs ..|> SyncJobs
  class ProcessForeground
  ProcessForeground ..|> ForegroundSource
  class QrSource {
    <<interface>>
    +codes(owner LifecycleOwner) Flow~String~
  }
  class CameraQrSource
  class FakeQrSource
  CameraQrSource ..|> QrSource
  FakeQrSource ..|> QrSource
```

Pairing by scan (AC-4, AC-28), with the failure path.
```mermaid
sequenceDiagram
  actor U as User
  participant S as SyncScreen
  participant VM as SyncViewModel
  participant Q as QrScanner (CameraX+ZXing)
  participant B as bridge Core (SyncControlService)
  participant D as SyncDriver
  participant W as Mac hub
  U->>S: tap Scan QR code
  S->>S: request ACCESS_LOCAL_NETWORK (Android 17+), CAMERA
  S->>Q: bind camera (only while shown)
  Q-->>VM: code "dayplan://pair?…"
  VM->>Q: unbind (camera released)
  VM->>B: JoinWorker(link)
  B->>W: Pair (pinned TLS, code)
  alt paired
    W-->>B: device token
    B-->>VM: JoinWorkerResponse + WatchSyncStatus(role JOINED)
    D->>B: startSync() (foreground + paired)
    D->>D: SyncJobs.schedule()
    B->>W: first pass: push full state, pull all
  else PERMISSION_DENIED / UNAVAILABLE / INVALID_ARGUMENT
    B-->>VM: Connect error code
    VM-->>S: in-place message (SyncLabels.joinError, + Allow if LAN denied)
  end
```

A sync attempt with discovery (AC-12, AC-13, AC-15).
```mermaid
sequenceDiagram
  participant SC as syncclient session
  participant A as nsdAdapter (Go)
  participant N as NsdBrowser (Kotlin)
  participant M as NsdManager
  participant W as worker
  SC->>W: Push via last working URL
  W--xSC: offline (dial fails)
  SC->>A: Discover(ctx ≤3 s, fp)
  A->>N: Discover(fp, timeoutMs) [goroutine]
  N->>M: discoverServices(_dayplan-sync._tcp)
  M-->>N: service found → resolve → TXT fp
  alt TXT fp == fp
    N->>M: stopServiceDiscovery
    N-->>A: "192.168.1.31:7443"
    A-->>SC: [https://192.168.1.31:7443]
    SC->>W: Push (pinned cert checked before the token)
    W-->>SC: ok → LastURL saved
  else no match within timeout / ctx cancelled
    N-->>A: "" (or late result dropped)
    A-->>SC: [] → link URLs in order
  end
```

Background run (AC-19, AC-21) and the driver's lifecycle.
```mermaid
sequenceDiagram
  participant WM as WorkManager
  participant SW as SyncWorker
  participant CH as CoreHolder
  participant B as bridge Core
  WM->>SW: doWork() (network connected)
  SW->>CH: ensureOpen(), await Ready
  alt Failed or foreground
    SW-->>WM: success (no pass)
  else Ready, background
    SW->>B: syncNow(60000) [IO]
    B->>B: SyncOnce(ctx deadline 60 s), serialised
    alt ErrUnauthorizedMessage
      SW->>WM: cancel periodic work
    end
    SW-->>WM: success (always, no retry storm)
  end
```

SyncDriver state (loop and job follow foreground × paired).
```mermaid
stateDiagram-v2
  [*] --> Background: app not foreground (no status stream)
  Background --> Watching: foreground and core Ready / subscribe WatchSyncStatus
  Watching --> Live: status paired / startSync(), jobs.schedule()
  Watching --> Watching: status UNPAIRED or UNAUTHORIZED / stopSync(), jobs.cancel()
  Live --> Watching: status UNPAIRED (unpaired) or UNAUTHORIZED / stopSync(), jobs.cancel()
  Live --> Background: leaves foreground / stopSync(), unsubscribe, keep job
  Watching --> Background: leaves foreground / unsubscribe; last status decides job
  note right of Background: no stream, no loop; job runs only if last status was paired
  note right of Live: loop running (Watch, 300 ms write kick)
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `bridge.NsdDiscoverer`, `nsdAdapter` (`mobile/bridge/nsd.go`) | Composition (Android) | new | Kotlin callback type; adapts it to `syncclient.Discoverer`: `timeoutMs` from `ctx.Deadline()` (the session already bounds it to `DiscoveryTimeout`), goroutine + `select ctx.Done()` (late result dropped), `host:port` lines → `https://` URLs (`net.JoinHostPort`), junk lines dropped. Capping (`maxDiscovered`) and trimming stay in the session |
| `bridge.Open(…, nsd NsdDiscoverer)` | Composition | changed | passes `WithDiscovery(nsdAdapter)` to the sync client when `nsd != nil` (pairing ignores options: `syncclient.Pair` tries the link's URLs) |
| `bridge.Core.SyncNow(timeoutMs)` | Composition | new | state check (not paired / unauthorized → fixed messages), then `SyncOnce(ctx with deadline)`; on `ErrRunning` waits on `syncer.Attempt` up to the deadline (see contract) |
| `bridge.ParseLink(text) (*LinkInfo, error)` | Composition | new | `synclink.Parse`; returns kind (`pair`/`setup`) and the display addresses (newline-joined); never the code or key |
| `bridge` constants `NsdServiceType`, `NsdTXTFingerprint`, `ErrUnauthorizedMessage`, `ErrSyncTimeoutMessage`, `ErrNotALinkMessage` | Composition | new | the one source Kotlin reads (gomobile exports constants) |
| `synclink.ServiceType`, `synclink.TXTFingerprint` (+ `TXTVersion`, `TXTWorkerID`) | Leaf | changed (moved) | advertisement names shared by `synchub` (which re-uses them) and the bridge (depguard denies `synchub` to `mobile/**`) |
| `syncclient.Client` pass serialisation | Adapter | changed | a ctx-aware pass semaphore (`chan struct{}` of 1) around every pass (loop's `runPass` and `SyncOnce`); `Start` cancels an in-flight `SyncOnce` so the loop takes over at once; `Stop` keeps its ~1 s bound |
| `core/CoreHandle`, `GoCore`, `core/LinkInfo` | Android core | changed | + `syncNow(timeoutMs)`, `parseLink(text)`; `openGo(dbPath, deviceName, zone, nsd: NsdDiscoverer?)` passes `nsd` to `Bridge.open`; `core/` never imports `sync/` |
| `DayplanApp` | Android | changed | composes: builds `NsdBrowser(applicationContext)`, `CoreHolder(open = { p, n, z -> openGo(p, n, z, nsd) })`, `SyncDriver(...).start()`; WorkManager uses the default initializer |
| `sync/NsdBrowser` | Android | new | implements `NsdDiscoverer` with `NsdManager`: no-op (returns "") on Android 17+ without `ACCESS_LOCAL_NETWORK`; discovers, resolves (`registerServiceInfoCallback` on 34+, `resolveService` below), matches TXT `fp` case-insensitively (`matches()` pure, unit-tested), prefers IPv4, stops discovery in `finally`, bounded by `timeoutMs` |
| `sync/SyncDriver` | Android | new | process singleton (built in `DayplanApp`): subscribes to `WatchSyncStatus` **only while foreground and core Ready** (the stream recomputes every 1 s, `syncctl.DefaultStatusPoll`); paired → `startSync` + `SyncJobs.schedule`; unpaired/unauthorized → `stopSync` + `SyncJobs.cancel`; on leaving the foreground `stopSync` and unsubscribe, keeping the job per the last status; all core calls on IO; idempotent |
| `sync/SyncJobs` (`WorkManagerJobs`) | Android | new | unique periodic work `dayplan-sync`, 15 min, `NetworkType.CONNECTED`, `KEEP` policy; `cancel()` |
| `sync/SyncWorker` | Android | new | `CoroutineWorker`: await core Ready (≤ 10 s, else success); skip if foreground; `syncNow(60_000)` on IO; unauthorized → `SyncJobs.cancel()`; returns `success()` always |
| `sync/SyncViewModel`, `sync/SyncUiState` | Android | new | status stream (resubscribe + backoff like `TodayViewModel`), minute ticker for relative time, pairing sub-state (choices/scan/paste, text, error, joining, link addresses, already-paired), Sync now (in-progress flag; presses while set are ignored), unpair confirm, permission facts fed by the screen |
| `sync/SyncLabels` | Android | new | ports of `ui/src/lib/sync.ts` `statusLine` + `time.ts` `relativeTime` with phone variants, and phone `joinError` texts (spec wording); `SyncTone` |
| `sync/SyncScreen`, `sync/QrScanner`, `sync/QrSource` (`CameraQrSource`) | Android | new | option A page (app bar + back, status block, grouped rows, inline confirm, paste field, viewfinder); scanner decodes with ZXing `QRCodeReader` on `ImageAnalysis` frames; camera bound only while composed |
| `sync/SyncEntry` + `Glyphs.Sync` | Android | new | 48 dp button, Mac glyph (16-viewport `ImageVector`), tinted by tone, attention dot, TalkBack `"Sync: <line>[, needs attention]"` |
| `today/TodayScreen` | Android | changed | `Header` takes an optional `syncEntry: (@Composable () -> Unit)?`, shown only in Ready |
| `shell/MainActivity`, manifest | Android | changed | `rememberSaveable` screen (Today/Sync), `BackHandler`, VIEW intent filter `dayplan` scheme hosts `pair`/`setup` (BROWSABLE), `singleTop` + `onNewIntent`; permissions CAMERA, ACCESS_LOCAL_NETWORK; `uses-feature camera required=false` |
| `ui/theme/Color.kt` | Android | changed | `extras.syncOk`, `extras.errorBg` (from `--sync-ok`, `--error-bg`) |
| Debug seed (`src/debug/**`, `SeedTest`, README, `check-apk.sh` seed check) | Android | removed | spec AC-30; `check-apk.sh` instead asserts no `com/google/android/gms` classes in the APK |
| `test/acceptance/android-sync/` | Tests | new | Go acceptance on `bridge.Open` replicas + `harness.NewMac`/`NewSyncStack` + a fake `NsdDiscoverer` backed by `syncfake.Bus.Discover` |
| `test/androidpeer` (+ `make android-peer`) | Tests | new | host test peer for instrumented end-to-end ACs: a worker on `0.0.0.0` behind a seeded desktop replica, with a tiny HTTP control API (`/link`, `/tasks`, `/add`, `/revoke`) the emulator reaches at `10.0.2.2` |

## Interfaces & contracts

### Go: `mobile/bridge`
```go
// NsdDiscoverer is implemented in Kotlin with NsdManager. Discover browses NsdServiceType for at most
// timeoutMs, stops at the first resolved service whose TXT NsdTXTFingerprint equals fingerprint
// (lowercase hex; compare case-insensitively), and returns "host:port" lines (IPv6 in brackets),
// "" for none. It is called from a Go goroutine and may block up to timeoutMs.
type NsdDiscoverer interface {
	Discover(fingerprint string, timeoutMs int64) (string, error)
}

const (
	NsdServiceType     = synclink.ServiceType    // "_dayplan-sync._tcp"
	NsdTXTFingerprint  = synclink.TXTFingerprint // "fp"
	ErrUnauthorizedMessage = "sync device not authorized"
	ErrSyncTimeoutMessage  = "sync pass timed out"
	ErrNotALinkMessage     = "not a dayplan pairing link"
)

// Open gains nsd (may be nil: no discovery, as today).
func Open(dbPath, deviceName, zone string, log LogSink, nsd NsdDiscoverer) (*Core, error)

// SyncNow runs or joins one sync pass and returns within timeoutMs (clamped to 1 s..120 s), in order:
//   1. reads the sync state: not paired → ErrNotPairedMessage; unauthorized → ErrUnauthorizedMessage;
//   2. SyncOnce(ctx with the deadline); its error is returned mapped (ErrUnauthorizedMessage for
//      syncclient.ErrUnauthorized, ErrSyncTimeoutMessage for the deadline, else the pass's text);
//   3. on ErrRunning (the loop runs): waits on syncer.Attempt until its channel closes (nil), the
//      deadline (ErrSyncTimeoutMessage) or Close (ErrClosedMessage). A pass cancelled by StopSync never
//      releases Attempt waiters (ADR 0037), so a Sync now interrupted by backgrounding ends in
//      ErrSyncTimeoutMessage; the VM treats it as "done" and reads the outcome from the status stream.
func (c *Core) SyncNow(timeoutMs int64) error

// LinkInfo describes a pairing link for display before pairing. It never carries the code or key.
type LinkInfo struct {
	Kind      string // "pair" or "setup"
	Addresses string // display addresses, one per line, as the client will try them
}

// ParseLink parses text with synclink.Parse (whitespace ignored, ≤ synclink.MaxLen bytes).
// Error: ErrNotALinkMessage.
func ParseLink(text string) (*LinkInfo, error)
```

### Go: `internal/adapter/syncclient`
No exported change. Internal:
- a pass semaphore `pass chan struct{}` (capacity 1) held for the whole of each pass (the loop's pass and
  `SyncOnce`), acquired with `select { case c.pass <- struct{}{}: case <-ctx.Done(): return ctx.Err() }`
  on both paths, so a waiting loop still sees its own cancellation and `Stop` keeps its ~1 s bound;
- `SyncOnce` records its pass's `cancel` under `mu`; `Start` calls it, so a background pass yields to the
  foreground loop at once (the cancelled pass is retried; sync is idempotent).
Go acceptance covers: a hanging `SyncNow` then `StartSync` → the loop's first pass starts within ~1 s;
`StopSync` returns within ~1 s while the loop waits for the semaphore.

### Go: `internal/synclink`
```go
const (
	ServiceType    = "_dayplan-sync._tcp" // moved from synchub (synchub keeps aliases)
	TXTVersion     = "v"
	TXTWorkerID    = "id"
	TXTFingerprint = "fp"
)
```

### Kotlin
```kotlin
// core/CoreHandle.kt (seam for JVM tests)
interface CoreHandle {
    fun startSync(); fun stopSync(); fun syncOnce()
    /** One bounded pass (Bridge SyncNow). Throws CoreError with the bridge's fixed message. */
    fun syncNow(timeoutMs: Long)
    /** Null when text isn't a pairing link. */
    fun parseLink(text: String): LinkInfo?
    fun close()
}
data class LinkInfo(val kind: LinkKind, val addresses: List<String>)
enum class LinkKind { PAIR, SETUP }

// sync/SyncDriver.kt
interface ForegroundSource { val foreground: StateFlow<Boolean> }
interface SyncJobs { fun schedule(); fun cancel() }
class SyncDriver(
    holder: CoreHolder, foreground: ForegroundSource, jobs: SyncJobs,
    scope: CoroutineScope, io: CoroutineDispatcher,
) { fun start() }

// sync/QrScanner.kt
fun interface QrSource { fun codes(owner: LifecycleOwner): Flow<String> }   // CameraQrSource in prod

// sync/SyncLabels.kt
enum class SyncTone { OK, WARN, ERROR, OFF }
data class StatusLine(val line: String, val meta: String?, val tone: SyncTone, val attention: Boolean)
fun statusLine(s: SyncStatus?, now: Instant, zone: ZoneId, res: Resources): StatusLine
fun relativeTime(then: Instant, now: Instant, res: Resources): String
fun joinError(code: Code, lanDenied: Boolean, res: Resources): String

// sync/SyncUiState.kt
sealed interface SyncUiState {
    data object Starting : SyncUiState
    data class Unpaired(val pairing: Pairing) : SyncUiState
    data class Paired(val status: StatusLine, val syncing: Boolean, val confirmUnpair: Boolean,
                      val lanDenied: Boolean, val alreadyPairedNotice: Boolean) : SyncUiState
    data class Removed(val status: StatusLine) : SyncUiState
}
data class Pairing(val mode: Mode, val text: String, val link: LinkInfo?, val error: String?,
                   val joining: Boolean, val cameraDenied: CameraDenied?, val scanNotice: Boolean) {
    enum class Mode { CHOICES, SCAN, PASTE }
}
```

### Wording (SyncLabels; strings.xml group "Sync")
| State | Line | Meta |
|---|---|---|
| unpaired (header label) | "Set up sync" | — |
| synced | "Synced just now" / "Synced N min ago" / "Synced N h ago" / "Synced N days ago" | "N changes waiting" (plural) |
| never synced | "Waiting for first sync" | changes waiting |
| offline | "Offline · last synced <rel>" (or "Offline") | "Changes are kept and sync when the hub is back." |
| attention | "Not synced since <MMM d>" (or "Not synced yet") | `last_error` + "." |
| removed | "This device was removed from sync" | "Pair again with a new code from your Mac." |
| join INVALID_ARGUMENT / not a link | "This isn't a dayplan pairing link. Copy it from Sync › Pair a device on your Mac." | |
| join PERMISSION_DENIED | "This code expired or was already used. Ask for a new one on your Mac." | |
| join UNAVAILABLE | "Couldn't reach the hub. Make sure this phone is on the same network as your Mac, then try again." (+ "Local network access is off for dayplan." and Allow when denied on 17+) | |
| join FAILED_PRECONDITION / link while paired | "This phone is already paired. Unpair it first to pair with another hub." | |
| QR not dayplan | "This QR code isn't a dayplan pairing code." | |

Tone: synced → OK; waiting/offline → WARN; attention/removed → ERROR; unpaired → OFF (the glyph tint).

## API design
No proto change. `SyncControlService` (`JoinWorker`, `ResetSync`, `GetSyncStatus`, `WatchSyncStatus`) is
used as is; hub RPCs keep answering FAILED_PRECONDITION on the phone. The gomobile API changes are additive
except `Open`'s new trailing parameter (one Kotlin caller, `GoCore`, plus Go tests) — the bridge is not a
public API (ADR 0038). `make breaking BREAKING_BASE=origin/mobile` stays clean.

## Data model & migrations
None. Pairing, token, key, last working URL and status are already persisted (`sync_pairing`, migrations
0009/0010). WorkManager keeps its own DB in app-private storage (excluded from backup by the existing
rules; check `data_extraction_rules.xml` covers `no_backup` + databases — it excludes everything today).

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Pair, status, attention rule, reset | Reuse | `SyncControlService` (`internal/adapter/syncctl`) over the bridge transport | settled in android-skeleton; attention (24 h) and `last_error` wording already in Go |
| Discovery order, last working URL, pinning | Reuse | `syncclient` session + `Discoverer` port | ADR 0035/0036; only an implementation is missing |
| Discovery implementation | New | `bridge.NsdDiscoverer` (Kotlin `NsdBrowser`) + `nsdAdapter` | crosses the gomobile boundary; fake in Go acceptance |
| Bounded pass / join live loop | Extend | `bridge.Core.SyncNow` over `syncclient.SyncOnce(ctx)` + `Attempt` | `SyncOnce` already takes a ctx; the bridge used an undeadlined one |
| No overlapping passes | Extend | `syncclient` `passMu` | fixes a real race the background job introduces |
| Link parsing for display | Reuse | `synclink.Parse` via `bridge.ParseLink` | no Kotlin copy of the link rules |
| Service type / TXT key names | Extract (small) | constants move to `synclink`; `synchub` uses them | bridge can't import `synchub`; avoids a third spelling (Kotlin reads the bridge constant). `internal/adapter/mdns` keeps its own copy (leaf, stdlib-only rule) — noted |
| Status wording | Extend (port) | `sync/SyncLabels.kt` ports `ui/src/lib/sync.ts` + `time.ts relativeTime` | presentation port like `today/Labels.kt`; phone variants for removed + join texts per spec |
| Status stream resubscribe + minute ticker | Reuse (pattern) | `TodayViewModel` (`flowOn`, `WhileSubscribed`, backoff, `minutes()`) | same conventions; small helpers copied only if they aren't already extractable — the plan extracts `minutes()` to `today/`→`ui/Ticker.kt` if used twice |
| Inline confirm | New (Compose) | `sync/InlineConfirm` composable | Mac `InlineConfirm.svelte` look; first in Android |
| Glyph | Extend | `today/Glyphs.kt` adds `Sync` (16 viewport helper) | same `ImageVector` style |
| Fakes | Extend | `core/Fakes.kt` (`FakeHandle.syncNow/parseLink`), `TodayAcceptanceTest` FakeCore pattern | JVM tests stay possible |
| QR decode | New (dependency) | ZXing `core` (Apache-2.0, pure Java) + CameraX | ML Kit's Play-services variant violates ADR 0030 (no Google services) |
| Background scheduling | New (dependency) | `androidx.work` | spec/ADR 0030 |
| Foreground detection | New (dependency) | `androidx.lifecycle:lifecycle-process` | process-level, survives activity recreation |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| ADR 0028: Kotlin owns only the platform, no product rules | Kotlin decides *when* (lifecycle, WorkManager, camera, NSD) and formats; pairing, discovery order, pinning, attention, link parsing stay in Go |
| ADR 0038: one core per process; bridge exports strings/bytes/ints/structs/callbacks | `SyncWorker` uses `DayplanApp.core`; new API uses `string`/`int64`/struct/interface only |
| depguard `mobile` block (no `synchub`/`syncworker`/`mdns`) | constants moved to leaf `synclink`; the bridge adds only a `synclink` import, still none of the denied packages |
| Adapters → `core.Planner` + own storage ports (ADR 0035) | `syncclient` change is internal (mutex) |
| Never call the core / generated clients on main thread (StrictMode) | `SyncDriver`, `SyncWorker`, VM calls on IO/Default; `stopSync` (≤ 1 s) on IO |
| Streams collected only while visible | `SyncViewModel` `WhileSubscribed(5_000)`; `SyncDriver` subscribes only while the app is foreground and the core Ready; in the background nothing streams (the job and `SyncNow`'s errors cover unauthorized) |
| Screen views come from core streams | status from `WatchSyncStatus`; no Kotlin copy of the attention rule |
| No modals, no loading states (tenets) | in-place confirm, in-place errors, viewfinder in the page; "Syncing…" lives on the Sync now row only; system permission dialogs are the platform's |
| DB excluded from backup | unchanged; WorkManager DB is app-private and excluded by the existing rules |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 header unpaired | SyncEntry, TodayScreen, SyncScreen | JVM VM test + instrumented UI |
| AC-2 pair by paste | SyncScreen, SyncViewModel, JoinWorker, SyncDriver | instrumented with `androidpeer` |
| AC-3 pairing pushes phone data | bridge + syncclient | Go acceptance (bridge replica + desktop) |
| AC-4 scan | QrScanner/QrSource (fake source), VM | instrumented (fake `QrSource`); real camera = human check |
| AC-5 non-dayplan QR | VM (`parseLink` null), QrScanner | JVM VM + instrumented |
| AC-6 camera denied | SyncScreen permission handling | instrumented (`UiAutomator` deny) |
| AC-7 camera only while scanning | QrScanner lifecycle | instrumented (CameraX bound state via `QrSource` probe) |
| AC-8 tapped link | MainActivity intent, VM `fillFromLink`, ParseLink | instrumented (`ActivityScenario` with VIEW intent); ParseLink Go unit |
| AC-9 link while paired | VM | JVM VM + instrumented |
| AC-10 setup link | bridge Join (setup) | Go acceptance |
| AC-11 join failures | SyncLabels.joinError, VM | Go acceptance (codes) + JVM VM (wording) |
| AC-12/13/15 discovery | nsdAdapter, syncclient session | Go acceptance with fake NsdDiscoverer on `syncfake.Bus`; NsdBrowser `matches()` JVM unit; real NSD = human check |
| AC-14 discovery bounded | nsdAdapter (timeout/cancel), NsdBrowser | Go acceptance (fake records calls + durations) + JVM unit |
| AC-16 foreground sync | SyncDriver, ForegroundSource | JVM driver unit + instrumented with `androidpeer` |
| AC-17 local writes | loop (existing) driven by SyncDriver | instrumented with `androidpeer` |
| AC-18 background stops loop | SyncDriver | JVM driver unit + Go acceptance (no Watch after StopSync) |
| AC-19/20 periodic job | SyncJobs, SyncWorker | instrumented (`work-testing` `TestDriver`) |
| AC-21 bounded offline run | SyncNow deadline, SyncWorker | Go acceptance (hanging proxy) + instrumented worker result |
| AC-22 unpaired no network | SyncDriver (no start/no job), NsdBrowser idle | JVM driver unit + Go acceptance (calls = 0) |
| AC-23/24 status wording, attention | SyncLabels, SyncEntry, SyncScreen | JVM labels + VM; instrumented a11y for the mark |
| AC-25 removed | VM, SyncDriver cancel, bridge ErrUnauthorizedMessage | Go acceptance + JVM |
| AC-26 Sync now | VM dedupe, bridge SyncNow (Attempt) | JVM VM + Go acceptance |
| AC-27 unpair | VM, ResetSync, SyncDriver cancel | JVM VM + Go acceptance |
| AC-28 LAN permission | SyncScreen, NsdBrowser, SyncLabels | instrumented on API 37 AVD (grant/deny via `pm`); OxygenOS 16 phone: no prompt (human check) |
| AC-29 never wait | SyncDriver off main thread, TodayScreen | existing StrictMode + `@Perf` budget run paired to an unreachable peer |
| AC-30 seed removed | deletion, check-apk.sh | `check-apk.sh` + README |

## Security considerations
- **Secrets**: link (code + key) never logged (log lines name the via and outcome only), never in
  `SavedStateHandle`/`rememberSaveable` beyond the paste field's text while unpaired (cleared on success),
  never in an intent extra we create; `ParseLink`'s `LinkInfo` carries no code or key.
- **Intent filter**: any app can send `dayplan://`; it only fills the field (AC-8), refuses when paired
  (AC-9), and pairing requires the user's Pair press. The activity stays `exported` (launcher) — the
  filter adds BROWSABLE VIEW only.
- **NSD**: answers are untrusted; only `host:port` strings cross into Go, which builds `https://` URLs and
  the pinned transport verifies the certificate before the Bearer token (TLS `VerifyConnection`). Junk
  lines are dropped; ≤ 4 candidates.
- **Camera**: frames analysed in memory by ZXing, never stored; camera unbound when the viewfinder leaves
  composition.
- **Permissions**: CAMERA and ACCESS_LOCAL_NETWORK requested only from user actions; none from the
  worker. No POST_NOTIFICATIONS. `check-apk.sh` asserts no Google Play services classes.
- **WorkManager**: job input carries nothing secret.
- Security specialist runs in review.

## Alternatives considered
### Kotlin starts the loop while unpaired too (so Join's Kick starts the first pass) — rejected
Polls the DB every 2 s forever on unpaired phones; the driver starting the loop on the JOINED transition
gives the same "first pass immediately" with zero idle work (AC-22).
### SyncOnce in Kotlin with `withTimeout` — rejected
Can't stop a blocked gomobile thread; the deadline must live in Go's ctx (AC-21).
### A `SyncNow` RPC in `SyncControlService` — rejected
Would be a proto change for the phone only; the Mac doesn't need it, and the bridge already owns
`StartSync`/`StopSync`/`SyncOnce` (skeleton decision).
### `Core.SetDiscoverer` after Open — rejected
`WithDiscovery` is construction-time; a setter needs atomics in the bridge for no gain (one caller).
### Kotlin re-implements link parsing for AC-8 — rejected
A product rule in Kotlin (ADR 0028); `ParseLink` reuses `synclink.Parse`.
### NSD system picker (`FLAG_SHOW_PICKER`) — rejected
User-facing dialog per discovery; background runs couldn't reach the LAN (user choice at design).
### ML Kit barcode scanning — rejected
The Play-services artifact needs Google Play services (ADR 0030); the bundled one is large (~2.4 MB per
ABI) and still pulls GMS basement. ZXing core is small and pure Java; QR decoding of a crisp screen is
its strong case.
### A navigation library — rejected
Two screens; `rememberSaveable` + `BackHandler` is enough and keeps dependencies down.

## Risks & open points
- **NSD can't be exercised on the emulator** (host mDNS doesn't cross the emulator NAT): AC-12/13/15 are
  proven at the Go seam with a fake discoverer; `NsdBrowser` gets JVM tests for matching/timeout logic and a
  **human check** on the user's phone with the Mac hub (change the Mac's address, reopen the app).
- **Instrumented end-to-end needs a host peer** (`test/androidpeer`, reached at `10.0.2.2`): new test infra,
  local-only like the other instrumented tests (not in CI, per android-skeleton).
- **Android 17 local network enforcement** can only be checked on an API 37 AVD; the user's phone is
  Android 16 (no prompt). If the emulator's 10.0.2.2 counts as local, the peer tests also cover the grant.
- **Watch reconnects in the foreground also run discovery** (per failing call): bounded by 3 s and the
  client's backoff; acceptable.
- **A standalone `dayplan-sync` doesn't advertise over mDNS**: NSD only finds a Mac hub; the standalone
  worker is reached by its link addresses (no change here).
- **CameraX + ZXing APK size** (~1 MB): acceptable; measured in the build.
- `internal/adapter/mdns` keeps its own `_dayplan-sync._tcp` constant (stdlib-only leaf rule).

## Proposed ADRs
- **`docs/adr/0040-android-sync-triggers-and-discovery.md`** (claimed; 0039 is the highest on every branch
  and no in-flight design claims 0040): the phone's sync driver (foreground ⇄ live loop, WorkManager job
  while paired, one bounded `SyncNow` per run), the Kotlin `NsdDiscoverer` bridge callback, `ParseLink`,
  ZXing + CameraX with no Google Play services, ACCESS_LOCAL_NETWORK requested at pairing on Android 17+.
  Amends 0038 (bridge API: `Open` gains `nsd`, `SyncNow`, `ParseLink`) and 0030 (Android 17 local network
  permission). Written to `docs/adr` during build (repo convention; BRAIN/decisions unused).
