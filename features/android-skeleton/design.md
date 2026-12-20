# Design: Android app skeleton (Go core AAR, bridge, Compose shell, build and CI)
Spec: ./spec.md · Exemplar: `main.go:72-138` (the desktop composition root) for the bridge; the spike `spike/android` (e96d83f, 5f12475) for the transport, `BridgeHttpClient` and the Gradle project; `syncwiring.go` for adapting syncctl's ports.

## Overview
`mobile/bridge` is a second **composition root**, next to `main.go` (ADR 0028). It is a Go package
bound by `gomobile bind` into an AAR. It wires the same stack as the desktop:

- `core.SystemClock`, the store's HLC (`sqlite.WithClock`), and `core.New` with a logger;
- the planner Connect handler;
- a `syncclient.Client` bound with `UseSyncer`;
- the `syncctl.Controller`.

Phone ports refuse the hub, and the device name comes from Kotlin. Both Connect handlers sit on one mux,
exactly as `main.go:136-138` does. The mux is exposed as an **in-process HTTP transport**: `Call` for
unary calls, `StartStream`/`Cancel` for server streams. The bridge adds three lifecycle methods for the
sync loop (`StartSync`/`StopSync`/`SyncOnce`), because no RPC covers them. Logging goes to a
Kotlin-implemented `LogSink`, so lines reach logcat under the tag `dayplan`, not gomobile's "GoLog" at
ERROR.

The Kotlin app (`android/`, package `dev.nacx.dayplan`) is platform only:

- an `Application` that opens one core per process, off the main thread, through a `CoreHolder`;
- the spike's `BridgeHttpClient`, now behind a small `Transport` seam so it can be unit-tested on the JVM;
- the generated `PlannerService` and `SyncControlService` connect-kotlin clients, unchanged;
- one Compose screen (`ShellScreen`) fed by a `ShellViewModel` that follows `WatchPendingCount`;
- a Material 3 theme mapped from `tokens.css`.

Tooling:

- gomobile and gobind are pinned in `tools/go.mod`.
- Kotlin/Java generation is a second `buf generate` template in `make gen`. It uses pinned remote plugins,
  and its output is committed.
- A `##@ Android` Makefile section holds the AAR, APK, test, device-test and perf targets.
- A required `android` CI job runs on ubuntu.

There is no proto, schema or core change.

## Diagrams

Placement. Legend: **new** = solid accent, **changed** = dashed accent, **existing** = grey.
```mermaid
flowchart LR
  classDef new fill:#fde3d6,stroke:#f2541b,stroke-width:2px,color:#18181b
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:5 3,color:#18181b
  classDef existing fill:#f4f4f5,stroke:#a1a1aa,color:#52525b
  subgraph Kotlin["android/ (Kotlin, dev.nacx.dayplan)"]
    App["DayplanApp + CoreHolder"]:::new
    Shell["MainActivity / ShellScreen / ShellViewModel"]:::new
    BHC["BridgeHttpClient + Transport"]:::new
    Gen["generated PlannerService / SyncControlService clients (app/gen)"]:::new
    Sink["LogcatSink (implements bridge.LogSink)"]:::new
  end
  subgraph Root["Composition roots"]
    Bridge["mobile/bridge (AAR)"]:::new
    Main["main.go (desktop)"]:::existing
  end
  subgraph Adapters
    CA["connectapi"]:::existing
    SC["syncclient"]:::existing
    CTL["syncctl"]:::existing
  end
  Core["internal/core"]:::existing
  Store["internal/store/sqlite"]:::existing
  Worker["sync worker (Mac hub / dayplan-sync)"]:::existing
  Shell --> App --> Gen --> BHC -->|"Call / StartStream (gomobile)"| Bridge
  App -->|"StartSync/StopSync/SyncOnce"| Bridge
  Bridge -.->|"LogSink.Log callback"| Sink
  Bridge --> CA & CTL & SC & Store & Core
  CTL --> SC
  CA --> Core
  SC --> Core
  SC -->|"HTTPS, pinned"| Worker
  Store -.->|"implements core.Store"| Core
```

Interfaces and implementations.
```mermaid
classDiagram
  class Core {
    +OpenMillis int64
    +Call(method, path, headers string, body []byte) (*Response, error)
    +StartStream(method, path, headers string, body []byte, l StreamListener) (*Stream, error)
    +StartSync()
    +StopSync()
    +SyncOnce() error
    +Close() error
  }
  class LogSink {
    <<interface>>
    +Log(level int, message string)
  }
  class StreamListener {
    <<interface>>
    +OnHeaders(status int, headers string)
    +OnData(chunk []byte)
    +OnEnd(trailers string, errMessage string)
  }
  class Stream { +Cancel() }
  class Response { +Status int; +Headers string; +Body []byte }
  class Transport {
    <<interface>>
    +call(method, path, headers, body) TransportResponse
    +startStream(method, path, headers, body, listener) StreamHandle
  }
  class GoTransport
  class FakeTransport
  class BridgeHttpClient
  class LogcatSink
  class TransportListener {
    <<interface>>
    +onHeaders(status, headers)
    +onData(chunk)
    +onEnd(trailers, error)
  }
  class StreamHandle {
    <<interface>>
    +cancel()
  }
  class CoreHandle {
    <<interface>>
    +startSync()
    +stopSync()
    +syncOnce()
    +close()
  }
  class GoCore
  class CoreState {
    <<sealed>>
    Starting
    Ready(planner, sync, handle)
    Failed(reason)
  }
  class CoreHolder {
    +state StateFlow~CoreState~
    +opens Int
    +ensureOpen()
  }
  class ShellViewModel {
    +state StateFlow~ShellUiState~
    +onResume()
  }
  Core ..> StreamListener : calls back
  Core ..> LogSink : logs to
  Core --> Stream
  Core --> Response
  GoTransport ..|> Transport
  FakeTransport ..|> Transport
  GoTransport --> Core
  BridgeHttpClient --> Transport
  LogcatSink ..|> LogSink
  GoCore ..|> CoreHandle
  GoCore --> Core
  Transport ..> TransportListener : calls back
  Transport --> StreamHandle
  CoreHolder --> CoreState
  CoreHolder ..> GoTransport : builds via open()
  CoreHolder ..> GoCore : builds via open()
  CoreHolder --> BridgeHttpClient
  ShellViewModel --> CoreHolder : collects state
```

Happy path: launch, open the core, live pending count (AC-13, AC-15).
```mermaid
sequenceDiagram
  participant A as DayplanApp
  participant H as CoreHolder
  participant B as bridge.Open
  participant VM as ShellViewModel
  participant P as PlannerServiceClient
  participant T as BridgeHttpClient
  participant C as Core (mux)
  A->>A: onCreate: StrictMode thread policy (debug)
  A->>H: ensureOpen()  (also from MainActivity.onCreate)
  H-->>VM: state = Starting
  H->>B: on Dispatchers.IO: dir = noBackupFilesDir, then Open(dir/dayplan.db, Build.MODEL, LogcatSink)
  B->>B: sqlite.Open(WithClock) → core.New → connectapi + syncclient + UseSyncer + syncctl
  alt opened
    B-->>H: *Core
    H-->>VM: state = Ready(clients)
    VM->>P: watchPendingCount()
    P->>T: stream(POST /dayplan.v1.PlannerService/WatchPendingCount)
    T->>C: StartStream(…, Listener) on the core executor
    C-->>T: OnHeaders, OnData(envelope n=0)
    T-->>P: StreamResult.Message (one per envelope)
    P-->>VM: count = 0 → "No tasks today"
    Note over C: AddTask from any client
    C-->>T: OnData(envelope n=3)
    T-->>VM: count = 3 → "3 tasks today"
  else Open fails (corrupt DB, no space)
    B-->>H: error
    H-->>VM: state = Failed(reason)
    VM-->>VM: "dayplan couldn't open its data" + reason
  end
```

Close and stream end (AC-12).
```mermaid
sequenceDiagram
  participant K as Kotlin
  participant C as Core
  participant S as syncclient.Client
  participant L as StreamListener (per stream)
  K->>C: Close()
  C->>C: closed = true (Call/StartStream/SyncOnce → ErrClosed, StartSync/StopSync no-ops)
  C->>C: cancel core ctx (in-flight Calls, SyncOnce passes, streams)
  C->>S: Stop() (bounded: returns within 1 s)
  C->>C: control.Close()
  par every open stream
    C->>C: handler returns on ctx done
    C-->>L: OnEnd("", "") exactly once
  end
  C->>C: wait streams + in-flight Calls + SyncOnce (WaitGroup)
  C->>C: store.Close()
  C-->>K: nil
```

Core lifecycle in the app.
```mermaid
stateDiagram-v2
  [*] --> Starting: Application.onCreate
  Starting --> Ready: Open ok
  Starting --> Failed: Open error
  Ready --> [*]: process death
  Failed --> Starting: activity created again (ensureOpen)
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `mobile/bridge/bridge.go` | Composition (gomobile) | new (from spike) | `Open`; `Core` with `Call`, `StartStream`, `StartSync`/`StopSync`/`SyncOnce`, `Close`, `OpenMillis`; closed gate and stream registry |
| `mobile/bridge/transport.go` | Composition | new (from spike) | `writer` (ResponseWriter+Flusher), header lines encode/decode, `newRequest` |
| `mobile/bridge/wiring.go` | Composition | new | the phone's syncctl ports: `noHub` (OpenHub returns a wrapped `syncctl.ErrRole`), `noRemove` (**returns nil**: no hub dir on a phone, so `BecomeHub` reaches `noHub`'s `ErrRole` → FAILED_PRECONDITION), `noBrowser` (an error: Android browses with NSD), and `phone` `Network` (no addrs or host name; `ComputerName` = `syncclient.DeviceName(name, "Android phone")`) |
| `mobile/bridge/log.go` | Composition | new | `LogSink` and `sinkHandler` (`slog.Handler` formatting each record with `slog.TextHandler` and calling `Log(level, line)`) |
| `mobile/bridge/tools.go` | Composition | new | `//go:build tools`, blank import `golang.org/x/mobile/bind`, so `go mod tidy` keeps x/mobile, which `gomobile bind` requires in the module (x/mobile's `bind/seq` is linked into the AAR: an app runtime dependency, recorded as an ADR 0012 amendment in 0038) |
| `go.mod`/`go.sum` | module | changed | `golang.org/x/mobile`, regenerated with `go get` and tidy (not cherry-picked) |
| `tools/go.mod`/`go.sum` | tools | changed | `tool golang.org/x/mobile/cmd/gomobile`, `…/cmd/gobind` (ADR 0012) |
| `.golangci.yml` | lint | changed | a `mobile` depguard block that denies Wails, `internal/adapter/mdns`, `dockbadge`, `notify`, `apphttp` (desktop only) and direct `internal/synchub`/`internal/syncworker` (reached only through syncctl); the `production` testutil rule already covers `mobile/` (a deliberate narrowing of ADR 0028's "same imports as main", recorded in 0038) |
| `android/` Gradle project | Android | new (from spike) | wrapper (with `distributionSha256Sum`), settings, root/app `build.gradle.kts`, `gradle.properties`, `.gitignore` (anchored), `README.md` |
| `android/buf.gen.yaml` | codegen | new (from spike) | remote `buf.build/protocolbuffers/java:v32.1` (lite) and `buf.build/connectrpc/kotlin:v0.10.0`, each with a pinned `revision`; `java_package_prefix: dev.nacx.dayplan.proto`; out `../android/app/gen` |
| `android/app/gen/**` | codegen | new, committed | generated Java lite messages + connect-kotlin clients |
| `…/core/Transport.kt`, `GoTransport.kt`, `CoreHandle.kt`, `GoCore.kt` | Android platform | new | seams over the gomobile `Core` (gomobile classes load `gojni` in their static init, so JVM unit tests can't touch them): `Transport` for calls and streams, `CoreHandle` for the sync lifecycle and close |
| `…/core/BridgeHttpClient.kt` | Android platform | new (from spike) | `HTTPClientInterface` over `Transport`; core executor; envelope re-framing; `ErrClosed`/exception → `ConnectException` |
| `…/core/LogcatSink.kt` | Android platform | new | `LogSink` → `android.util.Log` with the tag `dayplan`, at the slog level mapped to a priority |
| `…/core/CoreHolder.kt` | Android platform | new | one core per process: `ensureOpen()` is idempotent, opens on `Dispatchers.IO` from the initial state or from `Failed` only (never from `Starting`/`Ready`); `StateFlow<CoreState>` (`Starting`, `Ready(planner, sync, handle)`, `Failed(reason)`); `opens` counts real opens (AC-13); logs core-ready / core-failed |
| `…/DayplanApp.kt` | Android platform | new | `Application`: installs the debug StrictMode thread policy **first** in `onCreate`, then holds one `CoreHolder` (the DB dir is resolved inside the IO block via a `() -> File` provider) and calls `ensureOpen()` |
| `…/shell/MainActivity.kt` | Android UI | new | `ComponentActivity`, `enableEdgeToEdge`, calls `holder.ensureOpen()` in `onCreate` (the retry path after a failure, since a cached process doesn't re-run `Application.onCreate`), `DayplanTheme { ShellScreen(...) }` |
| `…/shell/ShellViewModel.kt` | Android UI | new | `UiState(date, count?, failure?)`: follows `CoreHolder.state`; the count flow is `watchPendingCount` with resubscribe on end (1 s backoff) exposed via `stateIn(SharingStarted.WhileSubscribed(5_000))`, collected with `collectAsStateWithLifecycle`, so the stream and the core's day watcher stop in the background (battery); refreshes the date on `ON_RESUME` |
| `…/shell/ShellScreen.kt` | Android UI | new | the ready, empty, starting and failed renderings; plurals |
| `…/ui/theme/{Color,Theme}.kt` | Android UI | new | `lightColorScheme`/`darkColorScheme` from tokens; `isSystemInDarkTheme()`; no dynamic color |
| `res/`: manifest, `mipmap-anydpi-v26/ic_launcher.xml`, vector `ic_launcher_{background,foreground,monochrome}.xml`, `values/strings.xml` (plurals), `xml/{backup_rules,data_extraction_rules}.xml` | Android | new | identity, icon, backup exclusion, `INTERNET` permission |
| `android/scripts/check-apk.sh` | Android build check | new | AC-19 and AC-20 on the built APK (`apkanalyzer` and `unzip -l`) |
| `Makefile` | toolchain | changed | `GOMOBILE`, a `$(GOBIND)` rule building `bin/tools/gobind` from `tools/go.mod` (gomobile finds gobind only on PATH via `exec.LookPath`), the `##@ Android` targets, `gen` gains the Android template, `test-unit` gains `./mobile/...`, `LICENSE_IGNORE`, `clean`, the header line |
| `.github/workflows/ci.yml` | CI | changed | the `android` job; `ci-checks` needs it and treats its cancellation as a failure |
| `test/acceptance/android-skeleton/` | tests | new | Go host acceptance tests for AC-1 to AC-12, plus `README.md` mapping every AC |
| `android/app/src/test/**`, `src/androidTest/**` | tests | new | JVM unit tests; instrumented tests for AC-13 to AC-18 and AC-21 |
| `docs/architecture.md`, `docs/adr/0038-android-composition-and-build.md`, ADR 0028 and 0036 status lines | docs | changed/new | see Proposed ADRs |

## Interfaces & contracts

### Go: `mobile/bridge` (gomobile-exported; only these names are exported)
```go
package bridge

// LogSink receives the core's log lines; implemented in Kotlin. level is slog's (-4 debug, 0 info,
// 4 warn, 8 error). Calls come from Go goroutines, possibly concurrently.
type LogSink interface {
	Log(level int, message string)
}

// StreamListener receives a streaming response, in order: OnHeaders once, OnData per flushed
// chunk, OnEnd exactly once (also after Cancel or Close). Called from a Go goroutine.
type StreamListener interface {
	OnHeaders(status int, headers string)
	OnData(chunk []byte)
	OnEnd(trailers string, errMessage string)
}

// Response is a complete unary response. Headers are "Name: value" lines, one per value.
type Response struct {
	Status  int
	Headers string
	Body    []byte
}

// Stream is an in-flight server stream.
type Stream struct{ /* unexported */ }

// Cancel ends the stream; the listener still gets OnEnd exactly once. Idempotent and
// non-blocking: it only cancels the stream's ctx (safe to call from inside OnData).
func (s *Stream) Cancel()

// Core is one open replica: the core, its store, sync client and sync control.
type Core struct {
	OpenMillis int64 // Open's duration: store open + migrations + load
	/* unexported */
}

// Open opens (or creates) the replica at dbPath and wires it like main.go. deviceName names this
// device when it pairs (the phone's model; blank falls back to "Android phone"). log may be nil
// (discard). It never touches the network; the sync loop starts only with StartSync.
func Open(dbPath, deviceName string, log LogSink) (*Core, error)

// Call serves one unary request through the mux (PlannerService + SyncControlService), on a
// request ctx derived from the core's ctx (Close cancels it). body is used only during the call.
// A handler panic is recovered and answered as a 500 Connect "internal" error response, logged.
// After Close: ErrClosed.
func (c *Core) Call(method, path, headers string, body []byte) (*Response, error)

// StartStream serves a server-streaming request on a goroutine; body is copied before return
// (ADR 0028 "copy what you keep"). After Close: ErrClosed.
func (c *Core) StartStream(method, path, headers string, body []byte, l StreamListener) (*Stream, error)

// StartSync starts the sync loop (idempotent; idle while unpaired). StopSync stops it (idempotent;
// returns within ~1 s, syncclient's Stop bound). Both are no-ops after Close.
func (c *Core) StartSync()
func (c *Core) StopSync()

// SyncOnce runs one sync pass now, on a ctx Close cancels, counted in Close's wait, and returns its
// error. Errors (messages Kotlin matches): ErrNotPairedMessage while unpaired,
// ErrSyncRunningMessage while StartSync's loop runs (the loop already syncs), ErrClosedMessage
// after Close; otherwise the pass's error (offline, unauthorized, worker error).
func (c *Core) SyncOnce() error

// Close stops sync, ends every open stream (each listener gets OnEnd once), waits for in-flight
// calls, and closes the store. A second Close returns nil.
func (c *Core) Close() error

// Error messages Kotlin matches (gomobile turns returned errors into java.lang.Exception with the
// error's message). The bridge maps syncclient.ErrNotPaired / ErrRunning to these exact texts.
const (
	ErrClosedMessage      = "dayplan core is closed"
	ErrNotPairedMessage   = "sync is not paired"
	ErrSyncRunningMessage = "sync is already running"
)
```
**Closed gate.** Every exported method checks `closed` under the core's lock. `Call`, `StartStream`
and `SyncOnce` register with a `sync.WaitGroup` before they release that lock. So `Close`:
1. sets `closed`;
2. cancels the core ctx, which reaches every request, stream and `SyncOnce` pass;
3. calls `syncer.Stop()` and `control.Close()`;
4. waits for the group;
5. closes the store.

A `StartSync` that races `Close` sees `closed` and does nothing. "No request after `Close` returns" is
bounded by `syncclient.Stop`'s 1 s wait (`loop.go:70-74`). The AC-12 test checks the worker's call
count after `Close` returns plus that bound.

Wiring inside `Open` mirrors `main.go:88-138`. Phone differences:
- **No `syncclient.WithDiscovery`.** The NSD discoverer comes with `android-sync`, as a bridge callback,
  like `LogSink`.
- **Phone syncctl ports.** syncctl gets `noHub`/`noRemove`/`noBrowser`/`phone{name}`.
- **No `syncctl.Controller.Start`.** It opens the hub only when the hub is enabled, which never happens on
  a phone. `Close` is still called.
- **No `notify`, `dockbadge`, `mdns` or `apphttp`.**

### Kotlin seams (`dev.nacx.dayplan.core`)
```kotlin
interface Transport {
    fun call(method: String, path: String, headers: String, body: ByteArray): TransportResponse
    fun startStream(method: String, path: String, headers: String, body: ByteArray, listener: TransportListener): StreamHandle
}
data class TransportResponse(val status: Int, val headers: String, val body: ByteArray)
interface TransportListener { fun onHeaders(status: Int, headers: String); fun onData(chunk: ByteArray); fun onEnd(trailers: String, error: String) }
fun interface StreamHandle { fun cancel() }

class GoTransport(private val core: dev.nacx.dayplan.bridge.Core) : Transport   // adapts the AAR
class BridgeHttpClient(transport: Transport, executor: ExecutorService = coreExecutor()) : HTTPClientInterface

interface CoreHandle { fun startSync(); fun stopSync(); fun syncOnce(); fun close() }   // syncOnce throws on error
class GoCore(private val core: dev.nacx.dayplan.bridge.Core) : CoreHandle
data class Opened(val transport: Transport, val handle: CoreHandle)

sealed interface CoreState {
    data object Starting : CoreState
    data class Ready(val planner: PlannerServiceClientInterface, val sync: SyncControlServiceClientInterface, val handle: CoreHandle) : CoreState
    data class Failed(val reason: String) : CoreState
}
class CoreHolder(
    dbDir: () -> File, deviceName: String, scope: CoroutineScope,
    io: CoroutineDispatcher = Dispatchers.IO,
    open: (dbPath: String, deviceName: String) -> Opened = ::openGo,   // the only place touching the AAR
) {
    val state: StateFlow<CoreState>
    val opens: Int                       // real opens (AC-13)
    fun ensureOpen()                     // idempotent: opens from initial/Failed only
}
data class ShellUiState(val date: LocalDate, val count: Int?, val failure: String?)
class ShellViewModel(holder: CoreHolder, clock: java.time.Clock = Clock.systemDefaultZone()) : ViewModel() {
    val state: StateFlow<ShellUiState>
    fun onResume()                       // recompute the date
}
```

### Toolchain contracts
| Target (`##@ Android`) | Does | Needs |
|---|---|---|
| `$(GOBIND)` (file rule) | `go build -modfile=$(ROOT)tools/go.mod -o $(ROOT)bin/tools/ golang.org/x/mobile/cmd/gobind` (`bin/` is already ignored) | Go |
| `android-aar` | depends on `$(GOBIND)`; `PATH=$(ROOT)bin/tools:$$PATH env -u CGO_CFLAGS -u CGO_LDFLAGS -u MACOSX_DEPLOYMENT_TARGET $(GOMOBILE) bind -target=android/arm64 -androidapi 26 -trimpath -ldflags "-s -w" -javapkg dev.nacx.dayplan -o android/app/libs/dayplan-core.aar ./mobile/bridge` | Go, SDK, NDK r30 (`ANDROID_HOME`, `ANDROID_NDK_HOME`) |
| `android-apk` | `android-aar`, then `./gradlew :app:assembleDebug` | + JDK (`JAVA_HOME`, Studio's JBR locally) |
| `android-test` | `go test -race ./mobile/...`, `./gradlew :app:testDebugUnitTest`, `android-apk`, `scripts/check-apk.sh` | as above (CI runs this) |
| `android-test-device` | `./gradlew :app:connectedDebugAndroidTest`, excluding `@Perf` | + a running emulator or device |
| `android-perf` | `connectedDebugAndroidTest` with the annotation `dev.nacx.dayplan.Perf` | the `dayplan-spike` AVD |
| `gen` (changed) | after the API template: `cd api && $(BUF) generate --template ../android/buf.gen.yaml` | buf, network (BSR) |

## API design
No API change. The phone reuses `dayplan.v1.PlannerService` and `dayplan.v1.SyncControlService` as
they are. `make breaking BREAKING_BASE=origin/mobile` is expected to be clean.
The phone's answers to the hub RPCs:

| RPC | Answer |
|---|---|
| `BecomeHub` | `FAILED_PRECONDITION`: `noRemove` returns nil, then `noHub` returns a wrapped `ErrRole` (host test over `Call`) |
| `CreatePairingLink` | `FAILED_PRECONDITION`: role Off or Joined, never hub (`ErrRole`) |
| `StartHub`, `StopHub`, `SetHubPort`, `SetHubAddresses`, `ListSyncDevices`, `RevokeSyncDevice` | `FAILED_PRECONDITION`: role isn't hub |
| `WatchDiscoveredWorkers` | streams a `Discovered{Error}` |

## Data model & migrations
None. The DB is the existing replica schema, at `noBackupFilesDir/dayplan.db`.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| In-process HTTP transport | **New** (port the spike) | `mobile/bridge` `Call`/`StartStream`/`writer` | Nothing in-process exists. `apphttp`'s chunkWriter re-frames for the webview inside Wails semantics; the bridge streams raw chunks and Kotlin re-frames, as ADR 0028 decided |
| Composition (store, core, handlers, sync client, UseSyncer, syncctl) | **Reuse** the constructors; the ~25-line sequence is **duplicated** from `main.go` | `mobile/bridge/bridge.go` | Architecture names composition roots as the only wiring places, and ADR 0028 makes the bridge one. A shared "open stack" package would be a third kind of package allowed to import everything (rule change), for one copy |
| Pairing by link, sync status, unpair | **Reuse** | `syncctl.Controller` + `syncctl.NewHandler` over the bridge transport | Settled (hybrid): no Go duplicated; `android-sync` needs only Kotlin |
| Sync loop control | **Reuse** | `syncclient.Client.Start/Stop/SyncOnce` behind 3 bridge methods | syncctl has no RPC for them |
| syncctl ports on the phone | **New** (tiny) | `mobile/bridge/wiring.go` | Same pattern as `syncwiring.go`; phone-specific values |
| Logging to logcat | **New** | `LogSink` + `sinkHandler` | gomobile's stderr redirect logs as "GoLog" at ERROR; cgo `__android_log_write` would break the no-cgo-outside-main rule |
| Kotlin HTTP client over the bridge | **Extend** the spike's | `BridgeHttpClient` over a `Transport` seam | The seam exists so the JVM can test re-framing and error mapping |
| Generated clients | **Reuse** | connect-kotlin output in `app/gen` | ADR 0028: Kotlin uses the generated client unchanged |
| Test worker / second replica | **Reuse** | `harness.NewSyncStack`, `harness.NewDesktop`, `Proxy().Cut()` | Same as the sync-client and device-reminders acceptance tests |
| Theme colors | **Reuse** the values | `tokens.css` → `Color.kt` (a hand-kept mapping, documented in the file header) | Generating Kotlin from CSS is speculative for ~12 values |
| Icon | **Reuse** the art | `build/appicon.svg` → adaptive vector layers | Squircle/shadow/gloss dropped; the launcher masks |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| Wiring happens only in composition roots (`main.go`; ADR 0028 adds `mobile/bridge`) | All the constructors are called in `mobile/bridge/bridge.go`; `docs/architecture.md` lists it next to `main.go` |
| Adapters never import each other (syncctl is the one exception) | The bridge adapts syncctl's ports itself (`wiring.go`), as `syncwiring.go` does |
| No cgo outside package main and darwin-only adapters | The bridge is pure Go; gomobile generates the cgo glue at bind time; logs go through a Go interface |
| Plain types at every boundary | Only strings, `[]byte`, ints, and Kotlin-implemented interfaces cross gomobile; protos only on the Kotlin side |
| Tools pinned in `tools/go.mod`, run with `go tool -modfile` (ADR 0012) | `GOMOBILE := $(GO_TOOL) gomobile`. gobind is built from the same pinned `tools/go.mod` into `bin/tools` and put on PATH for the bind, because gomobile looks it up with `exec.LookPath`. The x/mobile runtime in the app's `go.mod` is an ADR 0012 amendment (0038): it is linked into the AAR, not a tool |
| `make check` = clean tree | The Android gen is part of `gen`; the ignore patterns are anchored, so the committed `app/gen/build/buf/validate/*.java` aren't ignored |
| Apache header on every source | `make license` covers `.kt`/`.kts`/`.xml`/`.yaml`; `LICENSE_IGNORE` skips `android/app/gen`, Gradle outputs and `libs` |
| depguard for every new package | A `mobile` block (Wails, mdns, dockbadge, notify, apphttp denied) |
| ADR 0036: SyncControlService "served to the webview only, never on the network" | Still never on a network: the phone's transport is in-process. ADR 0038 amends the wording to "to the local UI" |
| Tenet: never wait | Core open (including resolving `noBackupFilesDir`) off the main thread; a Starting state with no spinner; StrictMode installed first in `Application.onCreate` (AC-17) |
| ADR 0028 "battery is an open gate" | Streams are collected only while the UI is started (`WhileSubscribed`), so the core's day watcher stops in the background |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 to AC-7, AC-12 | `bridge.go`, `transport.go` | acceptance (Go host, `test/acceptance/android-skeleton`) |
| AC-8 | `bridge.go` wiring (`WithClock`) | acceptance (reopen the DB with `sqlite.Open`, read `Outbox`, `LastStamp().Replica`) |
| AC-9, AC-10 | `bridge.go` sync methods, syncctl over `Call` (`GetSyncStatus`, `JoinWorker` with a `synclink` pair link) | acceptance (`harness.NewSyncStack`, `.Calls`, `harness.NewDesktop`). AC-9 order: `SyncOnce` → `ErrNotPairedMessage`, then `StartSync` → no request |
| AC-11 | `UseSyncer` wiring | acceptance (seed an overdue reminder via a harness stack on the same path; `Proxy().Cut()`; stream `WatchReminders`) |
| AC-13 | `DayplanApp`, `CoreHolder` | instrumented (`ActivityScenario.recreate`, `opens == 1`, same path across launches) + JVM unit tests of `ensureOpen` (idempotent; reopens only from `Failed`) |
| AC-14 | `BridgeHttpClient`, `GoTransport`, generated client | instrumented (+ JVM unit tests for re-framing and error mapping on `FakeTransport`) |
| AC-15 | `ShellViewModel`, `ShellScreen` | instrumented (Compose UI test) + JVM unit test of `ShellViewModel` with a fake planner |
| AC-16 | `CoreHolder`, `ShellScreen` | instrumented (a `CoreHolder` on a junk file) + JVM unit test (an `open` that throws → `Failed(reason)`) |
| AC-17 | `DayplanApp` (StrictMode first), `CoreHolder` | instrumented (debug build, `penaltyDeath`) |
| AC-18 | `Theme.kt` | instrumented (`UiModeManager.setApplicationNightMode` / `uiAutomation` night mode; assert the background color) |
| AC-19, AC-20 | manifest, `res/xml`, Gradle config | build check (`check-apk.sh`, in `android-test`, CI) |
| AC-21 | `@Perf` instrumented test (seeds 10k via `Core.call` `AddTask`, then reopens and times it) | local `android-perf` |
| AC-22 | Makefile, `tools/go.mod` | manual / CI run of `android-test` |
| AC-23 | `gen` + `check` | scripted check in the plan's verification (touch a proto comment) |
| AC-24 | Makefile (no Android deps in lint, test, check or build) | CI's existing jobs (no JDK in them) |
| AC-25 | `ci.yml` | CI |

## Security considerations
- **The replica is never backed up.** It lives in `noBackupFilesDir`. `android:allowBackup="false"`, and
  the `dataExtractionRules` exclude every domain from `cloud-backup` and `device-transfer`, so the device
  token never reaches Google Drive or a new phone.
- **The new network surface is the existing sync client.** The manifest gains `INTERNET`. TLS pinning is
  unchanged. Cleartext stays disabled (the default).
- **No listening port.** SyncControlService is reachable only in process.
- **Logs.** The `sinkHandler` passes along what the core and the client already log (IDs, never titles).
  logcat is readable only by the app and adb.
- **Supply chain.**
  - Gradle wrapper with `distributionSha256Sum`.
  - Versions pinned in `build.gradle.kts`.
  - buf remote plugins pinned by version and revision.
  - CI uses first-party actions by major tag (the repo's convention) and Google's `sdkmanager` for the NDK
    and platforms.
  - The protos are sent to buf.build to run the plugins (settled).

## Alternatives considered
### All sync controls as gomobile methods. Rejected (settled)
They would duplicate syncctl's join (link parsing, URLs, setup key, device name) and its status reasons.
A status screen would also need new Go.
### A cgo logcat writer (`__android_log_write`). Rejected
It breaks the no-cgo-outside-main rule, and can't be tested on the host.
### Extract an "open replica stack" helper shared with `main.go`. Rejected
It would need a new package kind that may import everything, to save one ~25-line copy. Composition roots
are meant to be explicit.
### Local codegen plugins (pinned protoc + connect-kotlin jar on a JVM). Rejected (settled)
`make gen`/`check` would then need a JDK and a native binary.
### Gradle protobuf plugin generating at build time. Rejected
Nothing would be committed, so `make check` couldn't guard it (spec).
### `android-actions/setup-android` in CI. Rejected
A third-party action. The runner's preinstalled `sdkmanager` does the same with first-party sources.
### Keep the spike's `mobile/cmd/corebench`. Rejected
AC-21 measures through connect-kotlin on the AVD. A host CLI adds a binary without an AC.

## Risks & open points
- **CGO env leaks into gomobile.** The Makefile exports darwin `-mmacosx-version-min`, which NDK clang
  rejects. `android-aar` unsets the variables; verify it in slice 1.
- **x/mobile tidy.** Without the `tools.go` blank import, `go mod tidy` drops x/mobile and
  `gomobile bind` fails. The file is build-tagged, so it isn't linked into the AAR.
- **AAR size.** syncctl links synchub and syncworker. Record the size in the implementation notes
  (spike: 6.3 MB). It's accepted (settled), but flag it if it grows more than about 2 MB.
- **"This Mac" wording.** syncctl's errors and logs say "this Mac" (`controller.go:98`, `hub.go`), and the
  phone only ever hits these on hub RPCs it refuses. Left as is; `android-sync` may generalize it.
- **BSR availability in CI.** `make check` already depends on buf.build. Cache `~/.cache/buf` in the setup
  action to cut calls.
- **The ignore trap.** protoc Java writes `app/gen/build/buf/validate/…`, so an unanchored `build/` ignore
  would hide committed sources from `make check`. Anchored patterns are required.
- **AC-18 on CI-less emulators.** Night-mode switching via `UiModeManager` needs API 31+ on the AVD
  (Android 17 is fine).
- **`StopSync` and `Close` are bounded, not instant.** `syncclient.Stop` returns after at most ~1 s even
  if the loop goroutine hasn't finished. AC-12 is tested with that tolerance.
- **The retry path depends on activity creation.** A process the user keeps cached retries a failed open
  only when `MainActivity` is created again (back, then reopen, or swiping it out of recents). This is
  documented in ADR 0038.
- **ADR 0012 amendment.** `golang.org/x/mobile` (and its indirect `x/tools`/`x/mod`) enters the app's
  `go.mod`. The alternative is a separate `mobile/` module (`replace … => ../`), which keeps the Mac's
  graph untouched at the cost of a second module in lint and test. It was rejected because x/mobile's
  `bind/seq` is a real runtime dependency of the AAR, not a tool.
- **NSD later.** `android-sync` will add a Kotlin-implemented `Discoverer` callback to the bridge. That is a
  small, planned Go change, not a gap.

## Proposed ADRs
- **`docs/adr/0038-android-composition-and-build.md`** (0038 is free on every branch, and no in-flight
  design claims it). Decisions:
  - the bridge wires syncctl with phone ports, plus `StartSync`/`StopSync`/`SyncOnce`;
  - `LogSink`;
  - the device name in `Open`;
  - DB in `noBackupFilesDir`, excluded from backup and transfer;
  - generated Kotlin committed, via pinned buf remote plugins;
  - `dev.nacx.dayplan` identity;
  - the Makefile Android section and the required CI job.

  It also records:
  - gobind is built into `bin/tools` and put on PATH;
  - the reopen-on-activity retry;
  - the narrowed `mobile` depguard rule.

  Amendments:
  - **ADR 0028:** "amended by 0038: syncctl over the transport, log sink, app id, depguard narrower than
    main".
  - **ADR 0036:** "SyncControlService also served in-process to the Android UI".
  - **ADR 0012:** x/mobile is an app runtime dependency, kept by a `tools`-tagged import.
