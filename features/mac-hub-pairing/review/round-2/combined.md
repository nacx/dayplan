## Reviewer: combined
## Scope checked
- **Round range** `4bf79fa..83af15e`: the full `diff.patch`, plus the code around it:
  - `session.call` in full
  - `mdns_darwin.go` (`dp_wait`, browse and resolve)
  - `synclink.splitHostPort` and `joinHostPort`
  - `cmd/dayplan-sync` `printSetupLink`, which now goes through `synclink.Addresses`
  - `synchub.Hub.Devices`
  - spec §Observability
- **AC table**: carried over from round 1's full-range table. I re-judged the ACs the fixes touch (AC-6, AC-17, AC-27, AC-28).
- **Earlier FX items**: checked each one, FX-1 to FX-4.
- **Checks**: `checks.md` is all green, including the new darwin test against the real responder. The test writer says it fails on 4bf79fa.
- **Specialists**: security runs this round. Session and discovery-trust items are left to it beyond the notes below.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1…AC-5, AC-7…AC-16, AC-18…AC-26, AC-29…AC-31 | met | unchanged since round 1 (see round-1 table) |
| AC-6 | met | `synclink/addresses.go` `withPort` gives a bare manual host the hub port; `TestManualAddressesGetTheHubsPort` (9443) and `TestAC6_HubLinkAddressesAndOrder` (`inLinks`) |
| AC-17 | met | Discover now returns within the client's 3 s deadline (`browse`: at most half the remaining time spent browsing, early stop, resolve bounded by `end`); `TestDiscoverUnderTheClientsDeadline` |
| AC-27 | met | same fix; session.go now caps discovered tries at `maxDiscovered` and skips URLs already tried |
| AC-28 | met | session.go call order unchanged: last URL, then discovered, then pairing URLs |

### Earlier fix items
- **FX-1: resolved.**
  - `mdns_darwin.go`: the browse uses at most half of the remaining deadline, then stops at the end of the first batch with results (`early`). Each resolve step is capped by `step(end)`.
  - The darwin test calls Discover three times under a 3 s deadline.
  - The optional SEC-1 cap is done (`maxDiscovered = 4`, and repeated URLs are deduplicated in `matching`).
- **FX-2: resolved.**
  - `Addresses` puts each manual address through `withPort`. `printSetupLink` (cmd/dayplan-sync/main.go:289) calls `synclink.Addresses`, so `--address host` picks up the listen port.
  - An address that already has a port, an https URL, or a malformed value stays as given. A bracketed IPv6 address gets the port.
- **FX-3: resolved.**
  - `session.foundAt` logs "sync worker found on the local network" with the URL, never the token, once per change, and has a unit test.
  - `Revoke` logs both `id` and `name`. The name is looked up from `hub.Devices` before the revoke, and is empty if that read fails.
- **FX-4: resolved.**
  - `syncclient.DeviceName(name, fallback)` is now used by `deviceName`, `becomeHub` and `join`.
  - The syncctl copy and its test are gone, and the test moved to `TestDeviceNameFallback`, which also covers invalid UTF-8.

### PRAC-1 [minor] The early browse stop can miss the pinned hub when other dayplan workers are on the LAN
- **Where:** `internal/adapter/mdns/mdns_darwin.go` `dp_browse_cb` (`if (b->early && !(flags & kDNSServiceFlagsMoreComing)) b->done = 1;`) and `Discover`.
- **Rule:** A stop condition should be the one the caller is waiting for.
- **Evidence:**
  - `early` stops at the end of the first batch that holds any instance, before the Go side filters by fingerprint.
  - Example: the responder's cache is cold and two dayplan workers are on the LAN, say a second hub. Their answers arrive in separate batches. If the other worker answers first, Discover returns `[]` for this pass.
  - It recovers on its own: the next pass hits the warmed cache, which arrives as one MoreComing batch. Delay only.
- **Fix (optional):** Keep browsing after an early batch when no instance matches. Alternatively, accept the delay and note it in the `browse` comment.

### PRAC-2 [minor] "Once per change" is tracked per session
- **Where:** `internal/adapter/syncclient/session.go` `foundAt`.
- **Evidence:**
  - `SyncOnce` builds a new session on every call, so the CLI path logs on every pass that discovers.
  - In the loop, failing over to a pairing URL and then back to the same discovered URL doesn't log again.
  - Both stay within the spec's intent. Noted only.
- **Fix:** none needed.

No blocking or major findings: the round-1 fixes are correct, they are tested, and they add no regressions I could find. The only thing I could not run myself is the real-responder path, so I relied on `checks.md`.

## Learnings candidates
- **An early stop in an OS browse waits for the answer the caller wants.** When a discovery browse stops early, it stops on a match, not on any first result. "First batch with anything" can return a neighbour's instance and miss the target when several are present (PRAC-1).
