## Reviewer: combined
## Scope checked
Full feature range 0a537bd..4bf79fa. Spec pass first, from spec.md and the code. Then design, settled, implementation-notes and checks.md. Code read: syncctl (controller, hub, settings, pairing, status, discovery, handler, ports), synchub, synclink, mdns (darwin and common), the syncclient changes (session, loop, pairing, discovery, client), the sqlite store and migration 0010, the syncworker last-seen and worker-ID changes, cmd/dayplan-sync, main.go and syncwiring.go, the plist and Makefile changes, and the UI sync.ts, sync.svelte.ts, PairView and JoinForm. I ran `git log` and `git diff` on the acceptance folder to check whether its tests were weakened: the only change is the settled AC-1 self-signed check. I grepped every logger call against the spec's Observability list and searched for the name-sanitising duplicates. To check the real mDNS `Discover` under the session's deadline, I copied `internal/adapter/mdns` (it imports only the standard library) into a scratch module at /private/tmp/claude-501/-Users-nacx-src-git-worktrees-dayplan-mac-hub-pairing/d35a653e-9fd8-4d1b-b917-3f893bb7489a/scratchpad/mdnscheck and ran it against the system responder. The repo was not modified. I left UX, UI, API and security to the specialists.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | syncctl/hub.go:74-117 (key, register, `BecomeHub` store, Start on `cfg.port`); store requeue syncstate.go:storePairing |
| AC-2 | met | hub.go:33-50 `Start` reopens the worker dir (same cert and devices) and the stored port; main.go `control.Start` |
| AC-3 | met | the hub lives in the app process (main.go), independent of the window (ADR 0016) |
| AC-4 | met | status.go:27-35 reads the store through `client.Status()` each poll (1 s), controller.go `DefaultStatusPoll` |
| AC-5 | met | pairing.go:94-160; PairView.svelte create/copy |
| AC-6 | partially met | synclink/addresses.go:33-70 gets the order right, but port-less manual addresses aren't given the hub's port (PRAC-2) |
| AC-7 | met | PairView.svelte `expired` and *New code* |
| AC-8 | met | pairing.go:132-142 (pairing URLs, worker code, stored key) |
| AC-9 | met | synclink/link.go Parse/check, wraps ErrInvalid |
| AC-10 | met | pairing.go:20-74; syncclient/pairing.go `Pair` stores the key |
| AC-11 | met | pairing.go:44-50 (setup link creates a new key); cmd/dayplan-sync `printSetupLink` |
| AC-12 | met | handler.go toConnectError (InvalidArgument, PermissionDenied, Unavailable); sync.ts joinError; JoinForm keeps `text` |
| AC-13 | met | discovery.go WatchWorkers (stream ctx has no deadline, so browsing works there) |
| AC-14 | met | settings.go:27-50; syncworker touch and Devices; dayplan-sync devices prints last seen |
| AC-15 | met | settings.go:54-71 and the worker's existing heartbeat re-auth |
| AC-16 | met (UI) | DevicesList (e2e) |
| AC-17 | partially met | listener, advertising and links move to the new port (settings.go:170-201), but a paired device can't find the moved hub through mDNS in the real app (PRAC-1) |
| AC-18 | met | synchub Start keeps listenErr; status.go listenReason; updateHubLocked retries |
| AC-19 | met | settings.go:96-133 plus the proto validation |
| AC-20 | met | synchub Stop/stopLocked; HubConfig.Stopped persisted |
| AC-21 | met | settings.go:205-242; store ResetSync |
| AC-22 | met | sync.ts statusLine |
| AC-23 | met | status.go Attention rule; sync.ts offline line |
| AC-24 | met | status.go failedTooLong; sync.ts shows "Not synced since <day>" with the reason on the meta line |
| AC-25 | met | status.go (Unauthorized gives the attention mark); sync.ts |
| AC-26 | met | synchub advertiseLocked TXT {v,id,fp}; stopped hub withdraws it |
| AC-27 | not met (real app) | session.go:150-158 calls `Discover` under a 3 s deadline; mdns_darwin.go Browse then returns nothing (PRAC-1). The acceptance test passes only because of the fake Bus |
| AC-28 | met (order) | session.go:122-163; the mDNS step is ineffective in the real app (PRAC-1) |
| AC-29 | met | Info.plist and Info.dev.plist; Makefile plist-check |
| AC-30 | met | controller Start returns while off; the client discovers only while paired; browsing only from WatchWorkers |
| AC-31 | met | cmd/dayplan-sync serve and setupCode `printSetupLink` |

### PRAC-1 [blocking] mDNS discovery in the sync client always finds nothing in the real app (AC-27, AC-17, AC-28)
- Where: internal/adapter/syncclient/session.go:150-158; internal/adapter/mdns/mdns_darwin.go:290-320 (Browse) and 343-349 (Discover)
- Rule: AC-27 (find a moved worker by fingerprint), AC-17 (a paired device that finds the hub through mDNS keeps syncing); bugs first.
- Evidence: `session.call` runs `Discover(dctx)` with `dctx = WithTimeout(ctx, DiscoveryTimeout)` (3 s). `Discover` calls `Browse(ctx, discoverTimeout=3s)`, which caps the browse at `time.Until(deadline)`. The C `dp_browse` sets `done` only on an error, so it always waits the full timeout and returns at the deadline. The resolve loop then sees `ctx.Err() != nil` and breaks before resolving any instance, so `found` is empty. I reproduced this on this Mac with a copy of the package (scratchpad mdnscheck/dl_test.go). After advertising a service with fingerprint fp, `Discover(context.Background(), fp)` returned `[https://127.0.0.1:47444]`, while three calls of `Discover(ctx with 3 s timeout, fp)` each returned `[] <nil>` after 3.00 s. Failure scenario: the hub moves to port 8443 (AC-17), or a joined device's LAN address changes (edge case: "paired devices rediscover via mDNS"). The device stays offline forever, and after 24 h it shows the failure notice. The acceptance tests (syncfake.Bus) and `mdns_darwin_test.go` (`Discover` with `context.Background()`) both miss this.
- Fix: give the resolves a share of the deadline. For example, Discover/Browse browses for only part of the remaining time and keeps the rest for resolving, or the browse stops early once it has seen instances, so that `Discover` called under the session's `DiscoveryTimeout` deadline returns the matching URLs within that bound. Add a darwin test that calls `Discover` with a ctx whose deadline is `syncclient.DiscoveryTimeout`, as `session.call` does. The test must fail against the current code.

### PRAC-2 [blocking] A manual address without a port reaches the joiner with the default 7443, not the hub's port
- Where: internal/synclink/addresses.go:49 (`rest = append(rest, manual...)`); internal/adapter/syncctl/pairing.go:53 (`l.URLs(core.DefaultHubPort)`); the same applies to cmd/dayplan-sync `--address` in `printSetupLink`.
- Rule: AC-17 ("new links carry it"); spec Hub settings (manual addresses such as a MagicDNS name; the port is editable).
- Evidence: a hub on port 8443 with the manual address `studio.tailnet.ts.net` (no port) produces a link with `a=studio.tailnet.ts.net`. The joiner's `Link.URLs(7443)` turns it into `https://studio.tailnet.ts.net:7443`, so joining or syncing over Tailscale or DNS fails with "Couldn't reach the worker". The same happens with `dayplan-sync --listen :9000 --address host`: the setup link names port 7443.
- Fix: when building a hub or setup link, give port-less host addresses the hub's port (`host` becomes `host:<port>`, with IPv6 in brackets), and leave explicit `host:port` and https URLs as given. Cover a port-less manual address on a non-default port in AC-6/AC-17 tests or synclink unit tests.

### SPEC-1 [major] Observability lines missing: discovery "worker found by mDNS" and the revoked device's name
- Where: internal/adapter/syncclient/session.go:150-158 (no log); internal/adapter/syncctl/settings.go:69
- Rule: spec § Observability ("discovery: worker found by mDNS for a pinned fingerprint (address), at Info once per change"; "device revoked (device ID, name)"); learning "Observability lines are traced like ACs".
- Evidence: grep for logger calls finds no log when an mDNS-found URL answers. `Revoke` logs only `id`.
- Fix: log at Info, once per change of address, when a URL found by discovery answers (the address only; never the token). Add the device name to the revoke log (look it up before revoking).

### CONS-1 [major] The device-name sanitiser is duplicated between syncctl and syncclient
- Where: internal/adapter/syncctl/hub.go:121-139 `deviceName`; internal/adapter/syncclient/command.go:258-276 `deviceName`; also mdns.go:123 `sanitizeName`, which is acceptable because mdns imports only the standard library.
- Rule: checklist §2 (two or more near-copies, not extracted by the design).
- Evidence: both strip control characters, trim, cap at `maxDeviceName` runes and fall back to a default ("This Mac" or "localhost"). syncctl already imports syncclient.
- Fix: export one helper from syncclient, for example `DeviceName(name, fallback string) string`, and use it in both places.

### PRAC-3 [minor] Synchronous mDNS C calls ignore ctx cancellation and hold locks
- Where: mdns_darwin.go Browse/resolve; synchub Start → advertiseLocked (under `h.mu`, and `c.mu` from updateHubLocked)
- Evidence: one Browse can run for the browse timeout plus up to 2 s per instance (DP_MAX 32) after ctx ends. Advertise can block `Running` and `Advertising` (status polls) for up to 3 s while registering.
- Fix (optional): bound the total resolve time by the deadline, and advertise outside `h.mu`.

### PRAC-4 [minor] `SetHubConfig` clears `last_url`, but an in-flight pass's SaveProgress can write the old URL back
- Where: store SetHubConfig and SaveProgress (`last_url = ?`)
- Evidence: after a port change the next session first tries the old 127.0.0.1 port, then falls through to the new URL. It costs one failed attempt and syncing still works.
- Fix (optional): ignore a `LastURL` that is neither in the pairing URLs nor discovered.

### PRAC-5 [minor] A hub that failed to open at launch shows a bare "Offline"
- Where: syncctl/hub.go Start (error only logged); status.go hubStatus returns no ListenError when `c.hub == nil`
- Evidence: a corrupt or locked hub directory gives the status "Offline" with no reason and no attention mark.
- Fix (optional): keep the open error and show it as the hub's error.

## Learnings candidates
- An adapter that wraps a synchronous OS call is tested under the deadline its real caller passes, not with `context.Background()`. A browse that always waits its full timeout and then checks `ctx.Err()` returns nothing when the caller's deadline equals that timeout (mac-hub-pairing PRAC-1).
- An address carried in a link or QR code without a port is resolved against the issuer's port when the link is built, never left to the reader's default (mac-hub-pairing PRAC-2).
