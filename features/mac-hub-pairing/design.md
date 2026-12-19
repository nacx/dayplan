# Design: Mac as sync hub, QR pairing and discovery
Spec: ./spec.md · Exemplar features: sync-client (#71, ports satisfied by `*sqlite.Store`, wired by
main), theme-switch (#57, corner button + `Popover`, darwin cgo file pair), notify (ADR 0024, an
OS loop behind ports with an e2e recorder)

## Overview
The Mac gets a **sync control plane**: a new UI-facing Connect service, `dayplan.v1.SyncControlService`,
served in-process next to the planner API, implemented by a new adapter `internal/adapter/syncctl`.
`syncctl` owns the sync **role** (Off/Hub/Joined) and orchestrates three things through ports:

- the existing **sync client** (`syncclient.Client`), extended with a reusable pair call, a
  client-side `CreatePairingCode`, persisted last-working URL, and an mDNS discovery step;
- a new **hub host**, `internal/synchub`: the embedded `syncworker.Worker` behind a restartable TLS
  listener and an mDNS advertisement (the same relay `cmd/dayplan-sync` runs);
- an **mDNS adapter**, `internal/adapter/mdns`, over macOS's own responder (`dns_sd`, cgo), which
  both advertises and browses.

Persistent state stays in the planner DB (ADR 0035): migration 0010 adds the sync key and paired
time to `sync_pairing` and a one-row `sync_hub` table. The pairing link is a small stdlib-only
codec, `internal/synclink`, shared by the Mac, `cmd/dayplan-sync` and (later) Android's Go core.
The UI gets a corner sync button and an in-place panel (visual option chosen at the gate), reading
status from a latest-value stream (ADR 0016) and rendering the QR with a tiny JS encoder.

## Diagrams

**Placement.** Legend: solid accent = new, dashed accent = changed, grey = existing.
```mermaid
flowchart LR
  classDef new fill:#e8f0ff,stroke:#2f6fed,stroke-width:2px
  classDef changed fill:#fff,stroke:#2f6fed,stroke-dasharray:5 3
  classDef existing fill:#f2f2f2,stroke:#999

  subgraph UI["ui/"]
    SyncPanel["SyncButton + SyncPanel"]:::new
    SyncState["SyncState (sync.svelte.ts)"]:::new
  end
  subgraph Contract["api/ (generated)"]
    SCS["dayplan.v1.SyncControlService"]:::new
    SS["dayplan.sync.v1.SyncService"]:::existing
  end
  subgraph Adapters["internal/adapter"]
    syncctl["syncctl"]:::new
    syncclient["syncclient"]:::changed
    mdns["mdns (darwin cgo)"]:::new
    apphttp["apphttp"]:::existing
  end
  subgraph Hosts["hosts"]
    synchub["internal/synchub"]:::new
    cmd["cmd/dayplan-sync"]:::changed
  end
  syncworker["internal/syncworker"]:::changed
  synclink["internal/synclink"]:::new
  store["store/sqlite (0010)"]:::changed
  core["core (seam types)"]:::changed
  main["package main"]:::changed

  SyncPanel --> SyncState --> SCS
  syncctl --> SCS
  syncctl --> syncclient
  syncctl --> synchub
  syncctl --> synclink
  syncctl --> core
  syncclient --> SS
  syncclient --> core
  synchub --> syncworker
  synchub --> synclink
  syncworker --> SS
  cmd --> syncworker
  cmd --> synclink
  store --> core
  main --> syncctl
  main --> synchub
  main --> mdns
  main --> store
  main --> apphttp
```
Arrows are imports. Requests flow webview → `apphttp.Route` (a mux `main` builds with both Connect
handlers) → `syncctl`'s handler; `syncctl` reaches the store only through its `Settings` port.

**Interfaces and implementations.**
```mermaid
classDiagram
  class Settings {
    <<interface>>
    SyncState(ctx) core.SyncState
    HubConfig(ctx) core.HubConfig
    BecomeHub(ctx, cfg, pairing) error
    SetHubConfig(ctx, cfg, selfURLs) error
    ResetSync(ctx) error
  }
  class Client {
    <<interface>>
    Status() syncclient.Status
    Pair(ctx, PairRequest) core.Pairing
    CreatePairingCode(ctx) code, expires
    Kick()
  }
  class Hub {
    <<interface>>
    Start(port) error
    Stop() error
    Running() port, error
    Advertising() bool, error
    RegisterDevice(ctx, name) synchub.Device, token
    Devices(ctx) []synchub.Device
    Revoke(ctx, id) error
  }
  class Browser {
    <<interface>>
    Browse(ctx, timeout) []Found, error
  }
  class Network {
    <<interface>>
    Addrs() []netip.Addr, error
    LocalHostName() string
    ComputerName() string
  }
  class Advertiser {
    <<interface>>
    Advertise(ctx, Service) stop, error
  }
  class Discoverer {
    <<interface>>
    Discover(ctx, fingerprint) []string, error
  }
  Settings <|.. sqliteStore : *sqlite.Store
  Client <|.. clientPort : main (syncclient.Client + store)
  Hub <|.. synchubHub : *synchub.Hub
  Browser <|.. browser : main adapter over mdns
  Network <|.. network : main (synclink + mdns names)
  Advertiser <|.. advertiser : main adapter over mdns
  Discoverer <|.. mdnsResponder : *mdns.Responder
  Hub <|.. fakeHub : syncctl tests
  Browser <|.. fakeBus : tests / e2e
  Advertiser <|.. fakeBus
  Discoverer <|.. fakeBus
  Controller --> Settings
  Controller --> Client
  Controller --> Hub
  Controller --> Browser
  Controller --> Network
  synchubHub --> Advertiser
  syncclientClient --> Discoverer
  clientPort --> syncclientClient
```
(`Settings`, `Client`, `Hub`, `Browser`, `Network` are declared in `syncctl`; `Advertiser` in
`synchub`; `Discoverer` in `syncclient`.)

**Make this Mac the hub (AC-1), with the port-in-use failure (AC-18).**
```mermaid
sequenceDiagram
  participant UI as SyncPanel
  participant C as syncctl.Controller
  participant H as synchub.Hub
  participant W as syncworker.Worker
  participant S as sqlite.Store
  participant CL as syncclient.Client
  UI->>C: BecomeHub()
  C->>S: SyncState / HubConfig (role must be Off)
  C->>H: OpenHub(ctx) (cert + worker ID created)
  C->>H: RegisterDevice(ctx, ComputerName)
  H->>W: RegisterDevice
  C->>S: BecomeHub(cfg{port 7443}, Pairing{device, token, fp, https://127.0.0.1:7443, key})
  C->>H: Start(7443)
  alt port free
    H-->>C: ok (listening, advertising _dayplan-sync._tcp)
    C->>CL: Kick()
    CL->>W: Push / Pull over loopback (pinned TLS)
    C-->>UI: status stream: role=HUB, state=SYNCING
  else port in use
    H-->>C: listen error
    C-->>UI: status stream: role=HUB, hub.listen_error="address already in use"
  end
```

**Join with a pairing link (AC-10), with the refused-code failure (AC-12b).**
```mermaid
sequenceDiagram
  participant UI as JoinForm
  participant C as syncctl.Controller
  participant L as synclink
  participant CL as clientPort (syncclient.Pair)
  participant A as Hub Mac (SyncService)
  participant S as sqlite.Store
  UI->>C: JoinWorker(link)
  C->>L: Parse(link)
  alt not a link
    C-->>UI: INVALID_ARGUMENT
  end
  C->>CL: Pair(ctx, PairRequest{URLs, fp, code, name})
  CL->>A: Pair(code, device_name) (pinned, no token)
  alt code refused
    A-->>CL: PERMISSION_DENIED
    C-->>UI: PERMISSION_DENIED (role stays Off)
  else paired
    A-->>CL: device_id, device_token
    CL->>S: Store.Pair(Pairing{..., Key: link key or new key})
    C->>CL: Kick()
    C-->>UI: role=JOINED
  end
```

**Discovery on a moved worker (AC-27, AC-28).**
```mermaid
sequenceDiagram
  participant CL as syncclient session
  participant D as Discoverer (mdns)
  participant W as worker
  CL->>W: call(last working URL)
  W--xCL: unreachable
  CL->>D: Discover(ctx, pinned fingerprint) (≤ 3 s)
  D-->>CL: [https://192.168.1.9:7443] (TXT fp matches)
  CL->>W: call(discovered URL)
  W-->>CL: ok
  CL->>CL: SaveProgress(LastURL = discovered)
  Note over CL: no match → pairing URLs in stored order (LAN, .local, manual, Tailscale)
```

**Data model (planner DB, migration 0010; worker DB, migration 0002).**
```mermaid
erDiagram
  sync_pairing {
    int id PK "always 1"
    text device_id
    text token
    text fingerprint
    text urls "JSON"
    int cursor
    blob sync_key "NEW: 32 bytes or NULL"
    int paired_at_ms "NEW"
    text last_url "NEW: last URL that answered"
  }
  sync_hub {
    int id PK "always 1 (NEW table)"
    int port "1024-65535, default 7443"
    text addresses "JSON, ≤10 manual"
    int stopped "0/1"
  }
  devices {
    text id PK
    text name
    int paired_at
    int last_seen_ms "NEW (worker 0002)"
  }
  meta {
    text key PK "NEW (worker 0002): worker_id"
    text value
  }
```

**Sync role and hub state.**
```mermaid
stateDiagram-v2
  [*] --> Off
  Off --> Hub: BecomeHub
  Off --> Joined: JoinWorker / CLI pair
  Joined --> Off: ResetSync / CLI unpair
  Hub --> Off: ResetSync
  state Hub {
    [*] --> Listening
    Listening --> Stopped: StopHub
    Stopped --> Listening: StartHub
    Listening --> ListenFailed: port taken
    ListenFailed --> Listening: SetHubPort (free) / restart
  }
```

## Visual design (chosen: option A, corner popover)
Prototype: `./design-options.html` (published privately). The user picked **A** over B (header
status text + tabbed popover) and C (side drawer), on 2026-12-19:
- **Entry point:** a third 24px corner button left of Appearance (`right: calc(var(--space-corner) +
  2 * (24px + var(--space-2)))`), the sync glyph (two arcs with arrowheads, 14×14, 1.5 stroke,
  `currentColor`); accent while open. **Attention** = a 7px `--error` dot at its top-right with a
  1.5px `--surface` ring. `aria-label`/`title` = "Sync: <status line>". No status text anywhere else.
- **Container:** the shared `Popover` (role dialog, Esc/outside close, App owns the exclusive `open`
  flag with ThemeMenu and ShortcutHelp), 300px wide, anchored above the button, `align="end"`.
- **Views (drill-in with a back chevron in the title line):** *main* = status (dot + line + muted
  meta) then items "Pair a device ›", (hub) "Devices n ›", "Hub settings  Port 7443 ›", (joined)
  "Reset sync…"; *pair* = 168px QR on white with 8px quiet zone, "expires in m:ss", the link in a
  one-line mono box with Copy, a hint that it holds the sync key; expired state dims the QR with
  "Code expired" + *New code*; *devices* = rows (glyph, name, "Last seen 2 h ago · paired Dec 19",
  "this Mac" tag), hover/focus reveals *Remove* → in-place confirm block on `--error-bg`; empty state
  with a *Pair a device* link; *hub settings* = port field (Enter applies; error below), manual
  address chips + add field, Stop/Start hub with a one-line state, then *Reset sync…* in-place
  confirm; *off* = two choice cards (Make this Mac the hub / Join an existing hub) and *join* = a
  mono textarea, errors in place below it, "Found on this network: <name>" hint, Cancel/Join.
- **Keys:** the popover follows ThemeMenu's focus handling; Esc first cancels an open confirm,
  then closes; Enter submits fields. No global shortcut is added (none was asked for).
- Strings as in the prototype ("Synced 5 min ago", "Offline · last synced 3 h ago", "Not synced
  since Dec 17", "This device was removed from sync", "Hub stopped", "Can't listen on port n: …").

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `api/dayplan/v1/sync_control.proto` | Contract | new | `SyncControlService` (UI ↔ local app only); TS generated (package `dayplan.v1`) |
| `internal/synclink` | leaf (stdlib only) | new | Pairing/setup link encode/parse (`Link`), address list building (`Addresses`), Tailscale range check, `InterfaceAddrs()` |
| `internal/adapter/syncctl` | Adapter | new | `Controller`: role, BecomeHub/Join/Reset/Stop/Start/SetPort/SetAddresses, pairing links, devices, status + attention rule, discovered-worker browse; Connect handler for `SyncControlService` |
| `internal/synchub` | Host (beside `cmd/dayplan-sync`) | new | `Hub`: opens the worker in a data dir, restartable TLS listener on a port, advertises while listening, forwards device/code calls |
| `internal/adapter/mdns` | Adapter (OS) | new | `Responder`: `dns_sd` register/browse/resolve (darwin cgo), `LocalHostName`/`ComputerName` (SystemConfiguration), stub elsewhere |
| `internal/syncworker` | Sync relay | changed | `ID()` (worker 0002 `meta`), `Device.LastSeen` + throttled touch in `requireToken`, `NewServer()` (shared `http.Server` setup) |
| `cmd/dayplan-sync` | Host | changed | uses `Worker.NewServer`; prints a setup link (`--address` repeatable); `devices` prints last seen |
| `internal/adapter/syncclient` | Adapter | changed | `Pair(ctx, PairRequest)` extracted from `runPair`; `Client.CreatePairingCode`; `Client.Kick`; `WithDiscovery(Discoverer)`; persisted last URL; session rebuilt when URLs change; CLI pair/unpair refuse on a hub |
| `internal/core/syncstate.go` | Core seam types | changed | `Pairing.Key`, `Pairing.PairedAt`, `SyncProgress.LastURL`, `HubConfig`, `ErrHub` |
| `internal/store/sqlite` | Store | changed | migration 0010; `HubConfig`/`BecomeHub`/`SetHubConfig`/`ResetSync`; `Pair`/`Unpair` refuse while a hub row exists |
| `main.go` | Composition | changed | builds `mdns.Responder`, `synchub` opener, `syncctl.Controller`; mounts both Connect handlers under `/dayplan.v1.`; `Start` on `ApplicationStarted`, `Close` in `OnShutdown` |
| `build/darwin/Info*.plist`, `Makefile` | Packaging | changed | `NSLocalNetworkUsageDescription`, `NSBonjourServices`; `plist-check` asserts them |
| `ui/src/lib/api/sync.ts` | UI | new | `createSyncClient()` (generated `SyncControlService`) |
| `ui/src/lib/sync.svelte.ts` + `sync.ts` | UI | new | `SyncState` (stream with resync backoff, like `TaskStore`); pure `statusLine`, `relativeTime` |
| `ui/src/lib/qr.ts` | UI | new | link → SVG path via `uqr` |
| `SyncButton`, `SyncPanel`, `PairView`, `JoinForm`, `DevicesList`, `HubSettings`, `InlineConfirm` | UI components | new | per the chosen visual option |
| `test/e2e/server` | Test | changed | wires `syncctl` with a real `synchub` on a free loopback port and an in-memory mDNS fake; `/__e2e/sync/*` knobs |
| `test/acceptance/harness` | Test | changed | `Stack.SyncControl()` client; `harness.Mac(t)` = stack + hub wiring with a fake mDNS bus |

## Interfaces & contracts

### `internal/synclink` (stdlib only)
```go
package synclink

// Kind tells a pairing link (an existing device invites a new one) from a setup link (a fresh
// standalone worker invites its first device, which then creates the sync key).
type Kind int

const (
	KindPair Kind = iota + 1
	KindSetup
)

// Link is the content of a pairing QR code. Addresses are tried in order; each is host[:port] or
// an https URL (normalised to https://host:port by URLs()).
type Link struct {
	Kind        Kind
	Addresses   []string
	Fingerprint string // lowercase hex SHA-256 of the worker's DER certificate (64 chars)
	Code        string // pairing or setup code, normalised (base32, upper case, no separators)
	Key         []byte // 32 bytes on a pairing link from a device holding a key; nil otherwise
}

// Version is the link format version. Parse refuses any other.
const Version = 1

// MaxAddresses caps the addresses a link carries (LAN + .local + 10 manual + Tailscale).
const MaxAddresses = 16

var ErrInvalid = errors.New("not a dayplan pairing link")

// String encodes the link as one line:
//   dayplan://pair?v=1&f=<fp b64url>&c=<code>&k=<key b64url>&a=<addr>&a=<addr>...
//   dayplan://setup?v=1&f=<fp b64url>&c=<code>&a=<addr>...
func (l Link) String() string
// Parse trims surrounding white space and line breaks and decodes a link; ErrInvalid wraps every
// failure (wrong scheme/kind, version ≠ 1, missing or malformed field, key on a setup link).
func Parse(s string) (Link, error)
// URLs returns the https URLs to try, in order, with defaultPort for addresses without one.
func (l Link) URLs(defaultPort int) []string

// Addresses builds a hub's address list in the spec's order: IPv4 LAN addresses (not loopback,
// link-local or Tailscale) with the port, "<localHost>.local:<port>", the manual addresses as
// given, then Tailscale (100.64.0.0/10) addresses with the port. Duplicates are dropped.
func Addresses(addrs []netip.Addr, localHost string, port int, manual []string) []string
func IsTailscale(a netip.Addr) bool
// CheckAddress validates a manual address (host, host:port or https URL; port 1-65535).
func CheckAddress(s string) error
// InterfaceAddrs lists the machine's interface addresses (net.InterfaceAddrs, parsed).
func InterfaceAddrs() ([]netip.Addr, error)
```

### `internal/core/syncstate.go` (seam types; additive)
```go
type Pairing struct {
	DeviceID    string
	Token       string
	Fingerprint string
	URLs        []string
	Key         []byte    // NEW: the sync key, 32 bytes, or nil (CLI pairing, feature 6)
	PairedAt    time.Time // NEW: set by Store.Pair / BecomeHub
}

type SyncProgress struct {
	// ...existing fields...
	LastURL string // NEW: the URL that last answered; tried first
}

// HubConfig is this Mac's hub settings; the zero value (Enabled false) means not a hub.
type HubConfig struct {
	Enabled   bool
	Port      int      // 1024..65535
	Addresses []string // manual addresses, ≤ MaxHubAddresses
	Stopped   bool
}

const (
	DefaultHubPort  = 7443
	MaxHubAddresses = 10
)

// ErrHub: a pairing command was refused because this Mac is the hub (reset sync first).
var ErrHub = errors.New("this Mac is the sync hub")
```

### `internal/store/sqlite` (satisfies `syncctl.Settings` and still `syncclient.Pairings`)
```go
func (s *Store) HubConfig(ctx context.Context) (core.HubConfig, error)
// BecomeHub stores the hub row and the hub's own pairing in one transaction (MakePrivate first,
// registers re-enqueued like Pair). Fails with core.ErrPrecondition when already paired.
func (s *Store) BecomeHub(ctx context.Context, cfg core.HubConfig, p core.Pairing) error
// SetHubConfig updates the hub row and replaces the hub's own pairing URLs with selfURLs (built
// by syncctl: https://127.0.0.1:<port>) in one transaction. ErrPrecondition when not a hub.
func (s *Store) SetHubConfig(ctx context.Context, cfg core.HubConfig, selfURLs []string) error
// ResetSync deletes the pairing (with its key) and the hub row in one transaction.
func (s *Store) ResetSync(ctx context.Context) error
// Pair / Unpair (existing) now return core.ErrHub while a hub row exists.
```

### `internal/syncworker` (additive)
```go
func (w *Worker) ID() string // random UUID, created once (meta table)
type Device struct {
	ID, Name string
	PairedAt time.Time
	LastSeen time.Time // NEW: zero until the first authenticated call after pairing
}
// LastSeenResolution: a device's last seen is written at most once per this interval.
const LastSeenResolution = time.Minute
// NewServer returns the http.Server both hosts serve: the worker's handler and TLS config,
// ReadHeaderTimeout 10 s, IdleTimeout 2 min, errors to log at Debug.
func (w *Worker) NewServer(log *slog.Logger) *http.Server
```

### `internal/synchub`
```go
package synchub

type Service struct { Instance string; Port int; TXT map[string]string }

// Advertiser publishes the hub on the LAN. stop withdraws it. Satisfied by main's `advertiser`
// adapter over *mdns.Responder (and an in-memory fake in tests and e2e).
type Advertiser interface {
	Advertise(ctx context.Context, s Service) (stop func(), err error)
}

type Option func(*options) // WithLogger, WithClock, WithAdvertiser, WithInstanceName

// Open opens (creating on first use) the worker in dir. Nothing listens until Start.
func Open(ctx context.Context, dir string, opts ...Option) (*Hub, error)
// Start listens on all interfaces at port (closing any previous listener) and advertises
// _dayplan-sync._tcp with TXT v=1, id=<worker ID>, fp=<fingerprint>. A listen error is returned
// and kept for Running.
func (h *Hub) Start(port int) error
// Stop closes the listener and withdraws the advertisement; open streams end. Data is kept.
func (h *Hub) Stop() error
// Running reports the port being served, or 0 and the last listen error.
func (h *Hub) Running() (port int, err error)
// Advertising reports whether the advertisement is registered, or the last advertise error.
func (h *Hub) Advertising() (bool, error)
func (h *Hub) Fingerprint() string
func (h *Hub) WorkerID() string
// Device is a paired device (converted from syncworker.Device, so adapters never see the worker).
type Device struct { ID, Name string; PairedAt, LastSeen time.Time }
// ErrNotFound is syncworker.ErrNotFound re-exported.
var ErrNotFound = syncworker.ErrNotFound
func (h *Hub) RegisterDevice(ctx context.Context, name string) (Device, string, error)
func (h *Hub) CreatePairingCode(ctx context.Context) (string, time.Time, error)
func (h *Hub) Devices(ctx context.Context) ([]Device, error)
func (h *Hub) Revoke(ctx context.Context, id string) error
func (h *Hub) Close() error
// Remove deletes the hub's data directory (after Close).
func Remove(dir string) error

const ServiceType = "_dayplan-sync._tcp"
```

### `internal/adapter/syncclient` (additive)
```go
// PairRequest is what pairing needs; RunCommand's pair builds one from flags, syncctl from a link.
type PairRequest struct {
	URLs        []string
	Fingerprint string
	Code        string
	Name        string
	Key         []byte
}
// Pair calls the worker's Pair on the URLs in order (moving on only when the request was never
// written) and stores the result through p. Errors: ErrFingerprint, ErrCodeRefused,
// ErrUnreachable, ErrInvalid (validation), core.ErrHub.
func Pair(ctx context.Context, p Pairings, req PairRequest, opts ...Option) (core.Pairing, error)

// CreatePairingCode asks the paired worker for a pairing code (with this device's token).
// ErrUnpaired when not paired; ErrUnreachable/ErrUnauthorized as for a sync pass.
func (c *Client) CreatePairingCode(ctx context.Context) (string, time.Time, error)
// Kick re-reads the pairing and starts a pass now instead of at the next 2 s poll.
func (c *Client) Kick()

// Discoverer finds the URLs a worker with this fingerprint is advertised at (mDNS).
type Discoverer interface {
	Discover(ctx context.Context, fingerprint string) ([]string, error)
}
func WithDiscovery(d Discoverer) Option // tried after the last URL fails, before the stored URLs
// DiscoveryTimeout bounds one Discover call.
const DiscoveryTimeout = 3 * time.Second

type Status struct {
	// ...existing fields...
	PairedAtMs int64 // NEW
	HasKey     bool  // NEW
}
```
Session order (`session.call`): `LastURL` (persisted; falls back to the first stored URL) → on an
offline-class failure, `Discover` results not already tried → the stored URLs in order. A URL that
answers becomes `LastURL` (saved with the pass's progress). `reconcile` rebuilds the session when
the stored device ID **or URLs** change.

### `internal/adapter/mdns`
```go
// Responder uses the system mDNS responder (dns_sd) on macOS; elsewhere every call returns
// ErrUnsupported and the name lookups fall back to os.Hostname.
type Responder struct{ /* log */ }
func New(log *slog.Logger) *Responder
func (r *Responder) Advertise(ctx context.Context, s Service) (func(), error)
type Service struct { Instance string; Port int; TXT map[string]string } // mirrors synchub.Service
func (r *Responder) Browse(ctx context.Context, timeout time.Duration) ([]Found, error)
func (r *Responder) Discover(ctx context.Context, fingerprint string) ([]string, error)
func (r *Responder) LocalHostName() string // SCDynamicStoreCopyLocalHostName, e.g. "Studio-Mac"
func (r *Responder) ComputerName() string  // SCDynamicStoreCopyComputerName, e.g. "Studio Mac"
type Found struct { Instance, WorkerID, Fingerprint string; URLs []string }
var ErrUnsupported = errors.New("mdns: unsupported on this platform")
```
Note: `mdns` must not import `synchub` or `syncctl`; it declares its own `Service`/`Found`, and
main adapts: `advertiser` (→ `synchub.Advertiser`), `browser` (→ `syncctl.Browser`, mapping
`mdns.Found` → `syncctl.Found`) and `network` (→ `syncctl.Network`: `synclink.InterfaceAddrs` plus
the responder's `LocalHostName`/`ComputerName`). `*mdns.Responder` satisfies `syncclient.Discoverer`
directly (its signature uses only stdlib types). `synclink.InterfaceAddrs` is the one
interface-address lister.

### `internal/adapter/syncctl`
```go
type Settings interface {
	SyncState(ctx context.Context) (core.SyncState, error)
	HubConfig(ctx context.Context) (core.HubConfig, error)
	BecomeHub(ctx context.Context, cfg core.HubConfig, p core.Pairing) error
	SetHubConfig(ctx context.Context, cfg core.HubConfig, selfURLs []string) error
	ResetSync(ctx context.Context) error
}
type Client interface {
	Status() syncclient.Status
	// Pair is syncclient.Pair over the store; main's `clientPort` adapts *syncclient.Client + the
	// store, so the controller's join path is fakeable.
	Pair(ctx context.Context, req syncclient.PairRequest) (core.Pairing, error)
	CreatePairingCode(ctx context.Context) (string, time.Time, error)
	Kick()
}
// Hub is satisfied by *synchub.Hub (synchub types only; never syncworker's).
type Hub interface {
	Start(port int) error
	Stop() error
	Running() (port int, err error)
	Advertising() (bool, error)
	Fingerprint() string
	WorkerID() string
	RegisterDevice(ctx context.Context, name string) (synchub.Device, string, error)
	CreatePairingCode(ctx context.Context) (string, time.Time, error)
	Devices(ctx context.Context) ([]synchub.Device, error)
	Revoke(ctx context.Context, id string) error
	Close() error
}
type OpenHub func(ctx context.Context) (Hub, error) // opens <data>/hub with the advertiser
type RemoveHub func() error
type Browser interface { Browse(ctx context.Context, timeout time.Duration) ([]Found, error) }
type Network interface { Addrs() ([]netip.Addr, error); LocalHostName() string; ComputerName() string }

type Role int // RoleOff, RoleHub, RoleJoined

type Status struct {
	Role       Role
	State      syncclient.State
	LastSuccess, PairedAt, FailingSince time.Time
	Pending    int
	LastError  string
	Attention  bool // unauthorized, or offline with no success for > AttentionAfter
	HasKey     bool
	Hub        *HubStatus // nil unless RoleHub
}
type HubStatus struct {
	Port int; Serving bool; Stopped bool; ListenError string
	Addresses []string; Fingerprint string
}
const AttentionAfter = 24 * time.Hour

func New(s Settings, c Client, open OpenHub, remove RemoveHub, b Browser, n Network, opts ...Option) *Controller
func (c *Controller) Start(ctx context.Context) error // starts the hub when configured and not stopped
func (c *Controller) Close() error
func (c *Controller) Status(ctx context.Context) (Status, error)
func (c *Controller) WatchStatus(ctx context.Context) <-chan Status // latest-value (ADR 0016), 1 s poll of Client.Status while watched
func (c *Controller) BecomeHub(ctx context.Context) error
func (c *Controller) Join(ctx context.Context, link string) error
func (c *Controller) PairingLink(ctx context.Context) (synclink.Link, time.Time, error)
func (c *Controller) Devices(ctx context.Context) ([]Device, error)
func (c *Controller) Revoke(ctx context.Context, id string) error
func (c *Controller) SetPort(ctx context.Context, port int) error
func (c *Controller) SetAddresses(ctx context.Context, addrs []string) error
func (c *Controller) StopHub(ctx context.Context) error
func (c *Controller) StartHub(ctx context.Context) error
func (c *Controller) Reset(ctx context.Context) error
func (c *Controller) WatchWorkers(ctx context.Context) <-chan []Found // browses every 5 s while watched
// NewHandler serves SyncControlService over the controller.
func NewHandler(c *Controller) (string, http.Handler)

// Sentinel errors mapped by the handler: ErrRole (FAILED_PRECONDITION), ErrThisDevice
// (FAILED_PRECONDITION), syncclient.ErrCodeRefused (PERMISSION_DENIED), ErrUnreachable/
// ErrFingerprint (UNAVAILABLE), synclink.ErrInvalid / invalid settings (INVALID_ARGUMENT),
// synchub.ErrNotFound (NOT_FOUND). The depguard block keeps denying `syncworker`, the store,
// sqlitedb, the driver, Wails and every adapter except `syncclient` (listed explicitly).
```
Commands are serialised by a controller mutex; each ends with `Client.Kick` and a status recompute.

## API design
`api/dayplan/v1/sync_control.proto` (package `dayplan.v1`, so `make gen` writes Go, TS and the
planner OpenAPI). This is a **local control API** for the app's own UI: it is only ever served
in-process through the Wails asset server, never on the hub's listener.

The full commented contract is `./sync_control.proto` (becomes `api/dayplan/v1/sync_control.proto`
in slice 0). Checked on a scratch copy of `api/` with the pinned buf: `buf lint` exit 0, `buf format
--diff --exit-code` exit 0, `buf build` exit 0, `buf breaking --against` the worktree's `api/` exit 0.

| RPC | HTTP | Errors | Idempotency |
|---|---|---|---|
| GetSyncStatus | GET /v1/sync/status | INTERNAL | NO_SIDE_EFFECTS |
| WatchSyncStatus | (stream; current status first, latest-value) | — | — |
| BecomeHub | POST /v1/sync:becomeHub | FAILED_PRECONDITION (not off) | — |
| JoinWorker | POST /v1/sync:joinWorker | INVALID_ARGUMENT (not a link), PERMISSION_DENIED (code refused), UNAVAILABLE (unreachable / fingerprint), FAILED_PRECONDITION (not off) | — |
| CreatePairingLink | POST /v1/sync:createPairingLink | FAILED_PRECONDITION (off, hub not serving, device removed), UNAVAILABLE (joined worker unreachable) | — |
| ListSyncDevices | GET /v1/sync/devices | INVALID_ARGUMENT (token), FAILED_PRECONDITION (not hub) | NO_SIDE_EFFECTS |
| RevokeSyncDevice | POST /v1/sync/devices/{device_id}:revoke | INVALID_ARGUMENT, NOT_FOUND, FAILED_PRECONDITION (not hub / this Mac) | — |
| SetHubPort | POST /v1/sync/hub:setPort | INVALID_ARGUMENT, FAILED_PRECONDITION; a busy port is saved, OK + `hub.listen_error` | IDEMPOTENT |
| SetHubAddresses | POST /v1/sync/hub:setAddresses | INVALID_ARGUMENT, FAILED_PRECONDITION | IDEMPOTENT |
| StopHub / StartHub | POST /v1/sync/hub:stop / :start | FAILED_PRECONDITION (not hub); repeats are no-ops | IDEMPOTENT |
| ResetSync | POST /v1/sync:reset | INTERNAL; off is a no-op | IDEMPOTENT |
| WatchDiscoveredWorkers | (stream; opening message at once, full set on change, latest-value; browsing only while open) | — | — |

Key semantics: `HubStatus.port` is the configured port (`serving`/`listen_error` give the
listener); `HubStatus.manual_addresses` is exactly what `SetHubAddresses` replaces (computed
addresses come only with `CreatePairingLink`); `advertising`/`discovery_error` and the discovered
set's `discovery_error` surface a denied Local Network permission; `lan_address_found` drives "no
network address was found"; `last_error` is a short user-facing reason produced by `syncctl`
(never wrapped internal text); timestamps end in `_at` like the rest of the repo. Every page of
`ListSyncDevices` is built from `Hub.Devices` (a handful of rows) sorted this-Mac-first, then by
paired time and ID; the token is base64url of the last (paired_at, id), like `core/page.go`.

Conventions: no `client_id` (ADR 0011's client ids exist for undo histories; sync control has no
undo). The service lives in `dayplan.v1`, not `dayplan.<svc>.v1`: conventions' "second service"
rule is for network-served services (`dayplan.sync.v1`); a local UI API is served with the planner,
generates TS and shares its OpenAPI file. ADR 0036 records both, and the learn phase narrows
conventions.md. Secrets: `JoinWorkerRequest.link` and `CreatePairingLinkResponse.link` carry the
code and the key, both `debug_redact`; `synclink.MaxLen = 4096` is enforced by `Link.String()` so
a link never exceeds what `JoinWorker` accepts. Revoked/off/not-serving are FAILED_PRECONDITION
(the webview is never unauthenticated); the UI already knows which from the status.

Mounting: `main` builds an `http.ServeMux` with both Connect handlers and passes it to
`apphttp.Route` under the prefix `/dayplan.v1.` (both services' paths start with it). `apphttp`
itself is unchanged.

## Data model & migrations
- **Planner `0010_sync_hub.sql`**: `ALTER TABLE sync_pairing ADD COLUMN sync_key BLOB` (NULL or 32
  bytes, CHECK length), `ADD COLUMN paired_at_ms INTEGER NOT NULL DEFAULT 0`, `ADD COLUMN last_url
  TEXT NOT NULL DEFAULT ''`; `CREATE TABLE sync_hub (id INTEGER PRIMARY KEY CHECK (id = 1), port
  INTEGER NOT NULL CHECK (port BETWEEN 1024 AND 65535), addresses TEXT NOT NULL DEFAULT '[]',
  stopped INTEGER NOT NULL DEFAULT 0 CHECK (stopped IN (0,1))) STRICT`. Existing pairings get
  `paired_at_ms` 0 (UI shows nothing for "paired"; attention falls back to last error time).
- **Worker `0002_last_seen.sql`**: `ALTER TABLE devices ADD COLUMN last_seen_ms INTEGER NOT NULL
  DEFAULT 0`; `CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL) STRICT`; the worker
  ID is created by a Go seed step of migration 0002 (random UUID), frozen like the planner's
  seeds.
- **Hub data dir**: `<dir of dayplan.db>/hub/` (0700): `sync.db`, `cert.pem`, `key.pem`. Created by
  BecomeHub, deleted by ResetSync.
- **Crash consistency of BecomeHub**: worker opened + device registered, then `Store.BecomeHub`
  (one tx). A crash between leaves an orphan hub dir with role Off; `BecomeHub` removes an existing
  hub dir before opening (Off never owns a hub dir). Reset: `Store.ResetSync` first, then
  `RemoveHub` (a crash between leaves an orphan dir, removed by the next BecomeHub).
- **Claimed numbers:** ADR 0036, planner migration 0010, worker migration 0002, proto file
  `sync_control.proto` (new, no field-number collisions).

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Pair a device with a worker (URL try, pinned TLS, error kinds) | **Extract** | `syncclient.Pair(ctx, Pairings, PairRequest)` from `runPair`'s `pair()` + store call (`command.go:183-237,283-320`) | The CLI and the Join RPC need the same call; `runPair` becomes flag parsing + `Pair` |
| HTTP server setup for the worker | **Extract** | `syncworker.Worker.NewServer(log)` from `cmd/dayplan-sync/main.go:166-173` | Second host (`synchub`) would copy it; cmd migrates in the same slice |
| Pinned client, Bearer, URL check | Reuse | `syncclient.PinnedHTTPClient`, `Bearer`, `core.CheckWorkerURL` | as-is |
| Worker hosting, devices, codes, revoke | Reuse/extend | `syncworker` (`RegisterDevice`, `Devices`, `Revoke`, `CreatePairingCode`) + `ID`, `LastSeen` | built for hub mode (ADR 0034) |
| Storage ports satisfied by the store | Reuse pattern | ADR 0035 exception: `syncctl.Settings` like `syncclient.Pairings` | same shape |
| Latest-value status stream | Reuse pattern | ADR 0016 buffer-1 drain-then-send (as `WatchPendingCount`) | |
| Stream resync with backoff in the UI | Reuse pattern | `TaskStore #resync` | `SyncState` copies the shape (small; not extracted — different payloads) |
| Corner button + popover | Reuse | `Popover.svelte`, ThemeMenu/ShortcutHelp corner placement, App's exclusive `open` flags | |
| Clipboard | Reuse | `navigator.clipboard.writeText` as `ErrorPanel.svelte:37` | |
| Relative time ("5 min ago") | New | `relativeTime(then, now)` in `ui/src/lib/time.ts`, driven by `Minute` ticker | nothing exists |
| QR encoding | New (dependency) | `uqr@0.1.2` (MIT, zero deps, ESM) behind `ui/src/lib/qr.ts` | no QR code in repo; tiny |
| In-place confirm | New | `InlineConfirm.svelte` (button turns into "Revoke? Yes / Cancel", Esc cancels) | none exists (deletes use undo) — revoke/reset can't be undone |
| Pairing link codec, addresses | New | `internal/synclink` | shared by Mac, `cmd/dayplan-sync`, Android core; leaf so every depguard rule allows it |
| mDNS advertise/browse, host names | New | `internal/adapter/mdns` (darwin cgo `dns_sd` + SystemConfiguration; stub elsewhere) | nothing exists |
| Base64url / base32 code normalising | Reuse | `encoding/base64.RawURLEncoding`; worker's `normalizeCode` rule re-stated in `synclink` (Parse normalises; the worker re-normalises) | the worker's is unexported in a denied package |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| Domain imports nothing | untouched |
| Core never imports adapters/stores/api/Wails | core gains seam types and `ErrHub` only |
| Adapters talk to core.Planner only (ADR 0035 storage-port exception) | `syncctl.Settings` is the same exception; satisfied by `*sqlite.Store`, wired by main |
| Adapters don't import other adapters / the worker | **New exception (ADR 0036):** `syncctl` imports `syncclient` (it composes the client: `Pair`, `Status`, `Pairings`) and `synchub` (a host, never `syncworker` directly). `mdns` imports neither (own types; main adapts) |
| syncworker/hosts never import core/store/adapters/Wails/driver | `synchub` gets the same depguard block as `cmd/dayplan-sync`; it imports `syncworker` and `synclink` |
| Generated planner API imported only by connectapi, main, tests | adds `syncctl` (its handler), recorded in architecture.md |
| UI reaches the backend only through generated Connect clients | `ui/src/lib/api/sync.ts`; no Wails events for sync data (shell facts stay shell facts) |
| `apphttp.Route` is the only webview bridge | unchanged; a mux under `/dayplan.v1.` behind it |
| Wails only in package main | yes; `mdns` cgo uses `dns_sd.h`/SystemConfiguration, not Wails |
| Plain types at boundaries | `synclink.Link`, `syncctl.Status`, `core.HubConfig`; proto only in `syncctl`'s handler |
| cgo confined to package main (ADR 0027) | **Amended by ADR 0036:** cgo may also live in a darwin-only OS adapter, here `internal/adapter/mdns` (`mdns_darwin.go` with `//go:build darwin && cgo`, `mdns_other.go` stub). The purego vet check (`GOOS=linux CGO_ENABLED=0 go vet -tags purego ./...`) covers it; ADR 0027's status line and docs/architecture.md:38 are updated |
| Plist keys in both plists, guarded by plist-check | yes |
| Every new adapter gets its own depguard block | `syncctl`, `mdns`, plus `synchub`, `synclink` (leaf: stdlib only) |
| Tenets: in place, never wait, minimal | one corner entry, in-place panel, commands return status at once; QR renders locally; no modal |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 | syncctl.BecomeHub, synchub, store.BecomeHub, syncclient | acceptance (two stacks: Mac + peer replica) + e2e (panel flow) |
| AC-2 | syncctl.Start, synchub.Open, migration 0010 | acceptance (`Restart`) |
| AC-3 | main lifetime (ADR 0016), synchub | acceptance (hub keeps serving with no UI client); window-closed is a manual real-app check |
| AC-4 | syncctl.WatchStatus over CLI `RunCommand` | acceptance |
| AC-5 | syncctl.PairingLink, synclink, qr.ts, PairView | unit (synclink round trip), vitest (QR decodes to link, jsQR dev dep), e2e (copy) |
| AC-6 | synclink.Addresses, syncctl Network fake | unit + acceptance |
| AC-7 | PairView expiry | e2e (clock) |
| AC-8 | syncctl.PairingLink (joined), syncclient.CreatePairingCode | acceptance |
| AC-9 | synclink.Parse/String | unit |
| AC-10 | syncctl.Join, syncclient.Pair | acceptance (two Macs) + e2e (paste link) |
| AC-11 | syncctl.Join (setup), cmd/dayplan-sync setup link | acceptance (built binary, ADR 0010) |
| AC-12 | syncctl error mapping, JoinForm | acceptance (codes) + e2e (messages) |
| AC-13 | WatchDiscoveredWorkers, fake mDNS bus | acceptance + e2e |
| AC-14 | syncworker LastSeen, ListSyncDevices, DevicesList, `dayplan-sync devices` | acceptance (settable clock) + e2e |
| AC-15 | RevokeSyncDevice, InlineConfirm | acceptance + e2e |
| AC-16 | DevicesList empty state | e2e |
| AC-17 | SetHubPort, synchub.Start, store.SetHubConfig, discovery | acceptance |
| AC-18 | synchub listen error → HubStatus | acceptance + e2e |
| AC-19 | proto validation + synclink.CheckAddress, HubSettings | acceptance + e2e |
| AC-20 | StopHub/StartHub | acceptance |
| AC-21 | ResetSync, store.ResetSync, RemoveHub | acceptance + e2e (confirm) |
| AC-22..25 | syncctl attention rule, statusLine/relativeTime, SyncButton mark | unit (Go rule, TS helpers) + e2e (clock via `/__e2e/clock`) |
| AC-26 | synchub advertise + mdns.Responder | darwin-only integration test (`mdns_darwin_test.go`, skipped on Linux CI) + unit (TXT built) |
| AC-27, AC-28 | syncclient session order + Discoverer | acceptance (fake Discoverer, unreachable stored URLs) |
| AC-29 | plists + `make plist-check` | lint (CI) |
| AC-30 | main/syncctl.Start on Off, mdns calls only from Browse/Advertise | acceptance (fake mDNS records no calls; no listener) |
| AC-31 | cmd/dayplan-sync | acceptance (built binary) |

## Security considerations
- **Listening socket.** Only `synchub` listens, all interfaces, TLS 1.2+ with the worker's cert;
  every RPC but `Pair` needs a device token (unchanged worker rules). `SyncControlService` is never
  mounted on that listener — only on the Wails asset server, reachable only by the webview.
- **Sync key.** 32 bytes from `crypto/rand`; stored in `sync_pairing.sync_key` (DB `0600` via
  `MakePrivate` in `BecomeHub` and `Pair`); leaves the process only inside a `CreatePairingLink`
  response (`debug_redact`) and the rendered QR; never logged (slog attrs never include it, the
  link, codes or tokens). The UI drops the link when the view closes.
- **Pairing codes** via the existing worker rules (128 bits, 10 min, single use, ≤ 5).
- **mDNS TXT**: `v`, `id`, `fp` only. Discovery results are untrusted: a client uses a found
  address only through the pinned transport (fingerprint mismatch → `ErrFingerprint`, next URL),
  and `Discover` filters by TXT `fp` first.
- **Last seen** writes are throttled (≤ 1/min/device) so an authenticated device can't amplify
  writes; unauthenticated calls never write.
- **Manual addresses** are validated (`CheckAddress`) and only placed into links; nothing dials
  them on the Mac except the client of a joined Mac.
- **Hub dir** 0700, files 0600 (worker defaults).

## Alternatives considered
### Wails events (ShellBridge) instead of a Connect service — rejected
Sync status, devices and links are app data, not shell facts (ADR 0024 rule); events aren't
testable end to end in the e2e server and would bypass protovalidate.
### Pure-Go mDNS (zeroconf) — rejected
A second responder on UDP 5353 beside mDNSResponder, raw multicast sockets that macOS 15+ Local
Network privacy treats differently from `dns_sd`, and a new dependency. `dns_sd` is in libSystem
(no framework), honours `NSBonjourServices`, and Android browses with `NsdManager` anyway. Cost:
mDNS isn't exercised on Linux CI (fakes there; a darwin integration test locally).
### Orchestration in package main — rejected
Untestable without Wails, and the e2e server/harness would have to copy it.
### Sync control inside `syncclient` — rejected
`syncclient` is the gomobile-facing client Android reuses; hosting the worker, mDNS and a planner
API handler there would widen it with desktop-only concerns and lift its "no other adapters, no
planner API" rule.
### QR rendered in Go (`rsc.io/qr`) and sent as an image — rejected
More API surface (image bytes) for a presentation concern; the UI encoder is ~10 KB.
### Key in a separate table / Keychain — rejected (settled at spec)
`sync_pairing` is wiped on re-pair, which is exactly when the key must change.

## Risks & open points
- **macOS Local Network prompt timing.** The first `dns_sd` register/browse prompts; a denial
  leaves listening working but discovery silent. Manual real-app check (and status note) — not CI.
- **Firewall.** With the macOS Application Firewall on, an ad-hoc-signed app asks to accept
  incoming connections at first listen; re-signing on each `make install` may re-ask. Manual check.
- **`dns_sd` from Go.** Needs a goroutine running `DNSServiceProcessResult` on the service ref's
  socket; resolve + address lookup per found instance. Bounded by `DiscoveryTimeout`.
- **LAN IP list size.** Macs with many interfaces (VPNs, bridges) could overflow the QR; links cap
  at `MaxAddresses` (LAN first, Tailscale kept last but always included if present).
- Spec refinements made by this design (accepted at the gate or changed):
  1. CLI `dayplan sync pair`/`unpair` refuse on a hub Mac ("This Mac is the sync hub; reset sync in
     the app first").
  2. The last working URL is persisted (`sync_pairing.last_url`), so it survives restarts.
  3. Links carry IPv4 LAN addresses only (plus `.local`, manual, Tailscale); no IPv6.
  4. The hub registers itself with the Mac's computer name; the mDNS instance name is the same.

## Proposed ADRs
**ADR 0036 — Hub mode and sync control** (written in the build as `docs/adr/0036-hub-mode-and-sync-control.md`,
amending 0030's status line, 0027 (cgo may live in a darwin-only OS adapter, not only package
main), 0034 (worker ID, last seen, `NewServer`) and 0035 (`Pair` extracted,
discovery, CLI refuses on a hub)): `SyncControlService` as a local-only UI API in `dayplan.v1`
(no client_id), `syncctl` composing `syncclient` + `synchub` (adapter-imports-adapter exception),
`synchub` as a host package, `synclink` link format v1, `dns_sd` via cgo for mDNS, key and hub
config in the planner DB.
