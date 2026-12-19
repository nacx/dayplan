# Plan: Mac as sync hub, QR pairing and discovery
Branch: mac-hub-pairing · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-mac-hub-pairing

Green = `make check`, `make lint`, `make test` (unit + acceptance), and `make test-e2e` for slices
that touch the UI or the e2e server. A fresh worktree needs `make ui-build` once first. Linux purego
check for every slice touching Go: `GOOS=linux CGO_ENABLED=0 go vet -tags purego ./...`.
Acceptance tests live in `test/acceptance/mac-hub-pairing/` (README lists every AC and where it is
tested); e2e in `test/e2e/sync-panel.spec.ts`.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: everything the acceptance-test writer and later slices compile against; no behaviour.
- Files:
  - create `api/dayplan/v1/sync_control.proto` (copy of the design's linted `sync_control.proto`);
    `make gen` (Go, connect, planner OpenAPI, `ui/src/gen/dayplan/v1/sync_control_pb.ts`).
  - create `internal/synclink/{doc.go,link.go,addresses.go}`: `Link`, `Kind`, `Version`,
    `MaxAddresses`, `MaxLen`, `ErrInvalid`, `String`/`Parse`/`URLs`, `Addresses`, `IsTailscale`,
    `CheckAddress`, `InterfaceAddrs` — stubs returning `ErrInvalid`/zero.
  - modify `internal/core/syncstate.go`: `Pairing.Key`, `Pairing.PairedAt`, `SyncProgress.LastURL`,
    `HubConfig`, `DefaultHubPort`, `MaxHubAddresses`, `ErrHub`.
  - modify `internal/store/sqlite/syncstate.go`: `HubConfig`/`BecomeHub`/`SetHubConfig`/`ResetSync`
    returning `errors.ErrUnsupported`.
  - modify `internal/syncworker`: `Device.LastSeen`, `LastSeenResolution`, `ID()` (""),
    `NewServer` (stub building today's server — real in E2).
  - create `internal/synchub/{doc.go,hub.go}`: `Service`, `Advertiser`, `Device`, `ErrNotFound`,
    `Option`s, `Open`, `Hub` methods, `Remove`, `ServiceType` — stubs.
  - modify `internal/adapter/syncclient`: `PairRequest`, `Pair` (stub), `Client.CreatePairingCode`,
    `Client.Kick`, `Discoverer`, `WithDiscovery`, `DiscoveryTimeout`, `Status.PairedAtMs/HasKey`.
  - create `internal/adapter/mdns/{doc.go,mdns.go,mdns_other.go,mdns_darwin.go}`: `Responder`,
    `New`, `Service`, `Found`, `ErrUnsupported`; every method returns `ErrUnsupported` (darwin file
    has the same stubs and the build tag, no cgo yet).
  - create `internal/adapter/syncctl/{doc.go,ports.go,controller.go,handler.go}`: ports (`Settings`,
    `Client`, `Hub`, `OpenHub`, `RemoveHub`, `Browser`, `Network`, `Found`), `Role`, `Status`,
    `HubStatus`, `Device`, `AttentionAfter`, sentinels, `New`, every Controller method returning
    `ErrUnimplemented`; `NewHandler` whose RPCs return `CodeUnimplemented`.
  - modify `.golangci.yml`: depguard blocks for `synclink` (stdlib only), `synchub` (as
    `cmd/dayplan-sync` plus synclink), `syncctl` (deny syncworker, store, sqlitedb, driver, Wails,
    each adapter except syncclient), `mdns` (stdlib only).
  - modify `main.go`: build `mdns.New`, the `advertiser`/`browser`/`network`/`clientPort`
    adapters, the `OpenHub`/`RemoveHub` funcs over `<data>/hub`, `syncctl.New`; mount a mux with
    both handlers under `/dayplan.v1.` in `apphttp.Route`; `Start` on `ApplicationStarted`,
    `Close` in `OnShutdown`.
  - modify `test/acceptance/harness`: `Stack.SyncControl()` client; `harness.Mac(t, opts)` wiring a
    controller with a real hub dir, a free loopback port, a shared in-memory `MDNSBus` fake
    (Advertiser/Browser/Discoverer), a fake `Network`, and the settable clock.
  - modify `test/e2e/server/server.go`: same wiring per reset (free port, `MDNSBus`),
    `/__e2e/sync/peer` (pair a Go peer replica from a link), `/__e2e/sync/advertise` (fake worker
    on the bus) knobs; `server_test.go` for the knobs.
  - create `ui/src/lib/api/sync.ts` (`createSyncClient`).
  - create `test/acceptance/mac-hub-pairing/{README.md,doc.go}` (AC table, all "pending").
- Done when: `make check`, `make lint`, `make test` pass; purego vet passes.

## Slice E1 — Extract syncclient.Pair
- ACs: none (refactor)
- Goal: `syncclient.Pair(ctx, Pairings, PairRequest, opts...)` holds `runPair`'s URL try,
  pinned call, error mapping and store call; `runPair` becomes flag parsing + `Pair`.
- Existing call sites migrated: `command.go` `runPair`.
- Done when: existing syncclient unit + `test/acceptance/sync-client` green, no behaviour change.
- Depends on: 0

## Slice E2 — Extract Worker.NewServer
- ACs: none (refactor)
- Goal: `syncworker.(*Worker).NewServer(log)` builds the `http.Server` (handler, TLS config,
  timeouts, error log); `cmd/dayplan-sync` serve uses it.
- Existing call sites migrated: `cmd/dayplan-sync/main.go` serve.
- Done when: existing syncworker tests + `test/acceptance/sync-service` green.
- Depends on: 0

## Slice 1 — Pairing link codec and addresses
- ACs: AC-9, AC-6 (address order, pure part)
- Files: `internal/synclink/*` + `link_test.go`, `addresses_test.go` (table tests: round trip of
  pair and setup links, refusal of wrong scheme/kind/version/missing field/key on setup, trimming,
  MaxLen; address order LAN → .local → manual → Tailscale, loopback/link-local dropped, IPv6
  dropped, duplicates dropped, MaxAddresses cap keeping Tailscale; `CheckAddress` cases).
- Reuse: `base64.RawURLEncoding`; code normalisation rule mirrored from the worker.
- Acceptance tests to turn green: AC-9.
- Done when: green.
- Depends on: 0

## Slice 2 — mDNS adapter on macOS (riskiest)
- ACs: AC-26 (responder part)
- Goal: real `dns_sd` register/browse/resolve and SystemConfiguration names via cgo in
  `mdns_darwin.go` (`//go:build darwin && cgo`), a goroutine driving `DNSServiceProcessResult`,
  bounded by ctx/timeouts; `Discover` filters by TXT `fp`; names stripped of control characters and
  cut to 64 characters.
- Files: `internal/adapter/mdns/mdns_darwin.go`, `mdns_darwin_test.go` (register a service and
  browse it back; skipped when `testing.Short()` or no responder), `mdns_test.go` (TXT parsing,
  name sanitising).
- Done when: green locally (darwin) and purego vet on Linux; the darwin test passes locally.
- Depends on: 0

## Slice 3 — Worker: ID, last seen, setup link
- ACs: AC-14 (worker part, `dayplan-sync devices`), AC-31
- Files: `internal/syncworker/migrations/0002_last_seen.sql` + Go seed step (worker ID),
  `worker.go` (`ID`), `devices.go` (`LastSeen` scan, throttled `touch` ≤ 1/min/device, in-memory
  last-write map), `handler.go` (`requireToken` and Watch heartbeat touch), `cmd/dayplan-sync`
  (`--address` repeatable; setup link printed beside the setup code on start and by `setup-code`,
  via `synclink`; `devices` prints last seen), tests: `devices_test.go` (touch throttling, never on
  unauthenticated calls), `cmd` tests.
- Acceptance tests to turn green: AC-31; AC-14's `dayplan-sync devices` assertion.
- Done when: green.
- Depends on: 1, E2

## Slice 4 — Store: migration 0010 and hub state
- ACs: none directly (enables AC-1, AC-2, AC-21)
- Files: `internal/store/sqlite/migrations/0010_sync_hub.sql`, `syncstate.go` (key, paired_at,
  last_url columns; `HubConfig`, `BecomeHub`, `SetHubConfig(cfg, selfURLs)`, `ResetSync`; `Pair` and
  `Unpair` return `core.ErrHub` while a hub row exists; `SaveProgress` persists `LastURL`),
  `syncstate_test.go` (round trips, atomicity via the trigger technique, migration over a 0009 DB
  with `openAtVersion`), syncclient `message()` for `ErrHub` ("This Mac is the sync hub; reset sync
  in the app first.") + command test.
- Done when: green.
- Depends on: 0

## Slice 5 — Hub host
- ACs: AC-18 (host part), AC-26 (TXT built and withdrawn on stop)
- Files: `internal/synchub/hub.go` (+`hub_test.go`): `Open` worker in dir, `Start(port)` closes any
  previous listener then listens on all interfaces, serves `Worker.NewServer`, advertises
  `_dayplan-sync._tcp` with TXT `v`,`id`,`fp` through the port; `Stop` shuts down (streams end) and
  withdraws; `Running`/`Advertising` report state and last errors; device conversion and
  `ErrNotFound`; `Remove`. Tests with a fake Advertiser: listen error on a taken port, restart on a
  new port (old one refused), stop withdraws.
- Done when: green.
- Depends on: 3

## Slice 6 — Become the hub, status, lifetime
- ACs: AC-1, AC-2, AC-3, AC-4, AC-22, AC-23, AC-24, AC-25, AC-30
- Files: `internal/adapter/syncctl/controller.go` (`BecomeHub` with the orphan-dir rule, `Start`
  on launch unless stopped, `Close`, `Status` + attention rule + `last_error` wording,
  `WatchStatus` latest-value with a 1 s poll while watched), `handler.go` (GetSyncStatus,
  WatchSyncStatus, BecomeHub + proto mapping), main's `clientPort` `Kick`; syncclient `Kick` and
  `Status.PairedAtMs/HasKey`; unit tests with fakes (attention at 24 h ± 1 min, unauthorized,
  CLI pairing noticed, no Hub/Browser/Advertiser calls while Off).
- Acceptance tests to turn green: AC-1..4, AC-22..25 (Go status), AC-30.
- Done when: green.
- Depends on: 4, 5, E1

## Slice 7 — Pairing links and join
- ACs: AC-5 (Go part), AC-6, AC-8, AC-10, AC-11, AC-12 (codes)
- Files: syncctl `PairingLink` (hub: worker code + `synclink.Addresses` over `Network`; joined:
  `Client.CreatePairingCode` + pairing URLs; key when held; `lan_address_found`), `Join` (pair vs
  setup link, key stored or created, error mapping), handler RPCs CreatePairingLink/JoinWorker;
  syncclient `Client.CreatePairingCode` (session call with token) + `Pair` storing `Key`/`PairedAt`;
  tests.
- Acceptance tests to turn green: AC-6, AC-8, AC-10, AC-11, AC-12 (Go codes), AC-5's link content.
- Done when: green.
- Depends on: 1, 6

## Slice 8 — Devices and hub settings
- ACs: AC-14, AC-15, AC-17 (without mDNS rediscovery), AC-18, AC-19, AC-20, AC-21
- Files: syncctl `Devices` (this Mac first, then paired time/ID; page token like `core/page.go`),
  `Revoke` (this device refused), `SetPort` (save, restart unless stopped, selfURLs), `SetAddresses`
  (`CheckAddress`), `StopHub`/`StartHub`, `Reset` (store first, then `RemoveHub`); handler RPCs;
  tests.
- Acceptance tests to turn green: AC-14, AC-15, AC-18, AC-19, AC-20, AC-21; AC-17 except the
  rediscovery step (turns green in slice 9).
- Done when: green.
- Depends on: 7

## Slice 9 — Discovery in the client and the Join hint
- ACs: AC-13, AC-17 (rediscovery), AC-27, AC-28
- Files: syncclient `session.go` (order: LastURL → Discover matches → stored URLs; a URL that
  answers becomes LastURL, saved with progress), `loop.go` (rebuild the session when URLs change),
  `WithDiscovery`; syncctl `WatchWorkers` + handler `WatchDiscoveredWorkers` (opening message,
  browse every 5 s while watched, discovery_error); main wires `WithDiscovery(responder)`; tests
  with a recording fake Discoverer (never used for a mismatched fingerprint; bounded by
  `DiscoveryTimeout`).
- Acceptance tests to turn green: AC-13, AC-17, AC-27, AC-28.
- Done when: green.
- Depends on: 2, 8

## Slice 10 — Plist keys and the real-app wiring check
- ACs: AC-29
- Files: `build/darwin/Info.plist`, `Info.dev.plist` (`NSLocalNetworkUsageDescription`,
  `NSBonjourServices` = `_dayplan-sync._tcp`), `Makefile` `plist-check` asserts both.
- Done when: `make lint` green; `make install` and the installed app launches with sync Off (no
  listener: `lsof -iTCP -sTCP:LISTEN -a -p <pid>` empty).
- Depends on: 9

## Slice 11 — UI: sync button, status, off and hub
- ACs: AC-1 (UI), AC-22, AC-23, AC-24, AC-25 (UI)
- Files: `ui/src/lib/sync.ts` (+test: `statusLine`, attention), `ui/src/lib/time.ts`
  `relativeTime` (+test), `ui/src/lib/sync.svelte.ts` (`SyncState`: watch with resync backoff,
  commands applying the returned status) + test with a fake client, `components/SyncButton.svelte`
  (corner glyph, attention dot, aria) and `SyncPanel.svelte` main + off views (choice cards) +
  `.test.ts`; `App.svelte` wiring (exclusive open flag with ThemeMenu/ShortcutHelp);
  `tokens.css` if needed; e2e `sync-panel.spec.ts` (become hub, status lines via `/__e2e/clock`).
- Done when: green incl. `make test-e2e`.
- Depends on: 8

## Slice 12 — UI: pair view, QR and join
- ACs: AC-5, AC-7, AC-10, AC-12, AC-13 (UI)
- Files: `ui/package.json` add `uqr@0.1.2` (dev: `jsqr` for the decode test), `ui/src/lib/qr.ts`
  (+test decoding the rendered matrix back to the link), `PairView.svelte` (QR, countdown on the
  `Ticker`, expired state, Copy), `JoinForm.svelte` (textarea, in-place errors, found hint via
  WatchDiscoveredWorkers), e2e: pair view + copy, expiry with the clock, join via a second e2e
  server's link or the `/__e2e/sync/peer` knob, each error message.
- Done when: green incl. `make test-e2e`.
- Depends on: 11

## Slice 13 — UI: devices, hub settings, reset
- ACs: AC-14, AC-15, AC-16, AC-17, AC-18, AC-19, AC-20, AC-21 (UI)
- Files: `InlineConfirm.svelte` (+test: Esc cancels), `DevicesList.svelte`, `HubSettings.svelte`
  (port field, address chips, stop/start, reset), e2e for each flow (remove with confirm, empty
  state, port error and change, address limits, stop/start, reset back to Off).
- Done when: green incl. `make test-e2e`.
- Depends on: 12

## Slice 14 — Docs, ADR, final checks
- ACs: none (documentation)
- Files: `docs/adr/0036-hub-mode-and-sync-control.md`; status-line amendments in 0027, 0030, 0034,
  0035; `docs/architecture.md` (syncctl, synchub, synclink, mdns, cgo rule, API importers),
  `docs/design.md` (sync panel behaviour); acceptance README final.
- Manual real-app checks (recorded in the slice report): `make install`, make the Mac the hub, the
  Local Network prompt (allow and deny → discovery note), firewall prompt, `dns-sd -B
  _dayplan-sync._tcp` sees the hub, a second Mac/CLI joins with the copied link, window closed keeps
  serving (AC-3).
- Done when: `make check`, `make lint`, `make test`, `make test-e2e` green.
- Depends on: 13

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 | 6 (Go), 11 (UI) |
| AC-2 | 6 |
| AC-3 | 6 (+ manual check in 14) |
| AC-4 | 6 |
| AC-5 | 7 (link), 12 (QR, copy) |
| AC-6 | 1 (pure), 7 |
| AC-7 | 12 |
| AC-8 | 7 |
| AC-9 | 1 |
| AC-10 | 7 (Go), 12 (UI) |
| AC-11 | 7 |
| AC-12 | 7 (codes), 12 (messages) |
| AC-13 | 9 (Go), 12 (UI) |
| AC-14 | 3 (CLI), 8 (API), 13 (UI) |
| AC-15 | 8, 13 |
| AC-16 | 13 |
| AC-17 | 9 (Go), 13 (UI) |
| AC-18 | 8, 13 |
| AC-19 | 8, 13 |
| AC-20 | 8, 13 |
| AC-21 | 8, 13 |
| AC-22 | 6, 11 |
| AC-23 | 6, 11 |
| AC-24 | 6, 11 |
| AC-25 | 6, 11 |
| AC-26 | 2 + 5 (darwin test locally; TXT unit in CI) |
| AC-27 | 9 |
| AC-28 | 9 |
| AC-29 | 10 |
| AC-30 | 6 |
| AC-31 | 3 |
