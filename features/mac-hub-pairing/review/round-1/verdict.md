# Round 1 verdict: FIX
Two confirmed bugs block this round. In the real app, the sync client's mDNS discovery always finds nothing (PRAC-1), so AC-27 is not met and AC-17 is only partly met. A manual or `--address` address with no port reaches joiners with port 7443 instead of the hub's port (PRAC-2). Two major items are cheap to fix in the same round: two log lines the spec requires are missing (SPEC-1), and the device-name sanitiser is duplicated (CONS-1). The specialists raised no blocking finding. I checked their two major findings against the code and deferred both with reasons. All checks are green.

## Fix brief
### FX-1 (from PRAC-1) mDNS `Discover` returns nothing under the sync client's deadline
- **Where:** `internal/adapter/mdns/mdns_darwin.go` (`Browse`, `Discover`) and `internal/adapter/syncclient/session.go:150-158`.
- **Problem:**
  - `session.call` passes a context that ends after `DiscoveryTimeout` (3 s).
  - `Browse` caps its browse at the time left. `dp_browse` always waits out its whole timeout, because `done` is set only on an error.
  - So the browse ends at the deadline, and the resolve loop stops on `ctx.Err()` before resolving any instance.
  - I reproduced this against the system responder: `Discover(context.Background(), fp)` returned the URL, while three calls with a 3 s timeout each returned `[]` after 3.00 s.
  - In the real app, a joined device whose hub moved (port change, new LAN address) never finds it again. The acceptance tests pass only because `syncfake.Bus` stands in for mDNS, and `mdns_darwin_test.go` calls `Discover` with no deadline.
- **Expected outcome:**
  - `Discover`, called under a context that ends after `syncclient.DiscoveryTimeout` (as `session.call` calls it), returns the URLs whose fingerprint matches, within that time. For example, browse for part of the time and keep the rest for resolving.
  - A darwin test calls `Discover` with that kind of context and fails against the current code.
  - Optional (SEC-1, minor): limit how many discovered URLs one pass tries, and put a total time limit on the discovered phase.

### FX-2 (from PRAC-2) A port-less manual or setup address must carry the issuer's port
- **Where:**
  - `internal/synclink/addresses.go` `Addresses` (manual addresses are added as given).
  - `cmd/dayplan-sync` `printSetupLink` (`--address`).
  - The joiner fills in a missing port with `l.URLs(core.DefaultHubPort)` (`internal/adapter/syncctl/pairing.go:53`).
- **Problem:**
  - A hub on port 8443 with the manual address `studio.tailnet.ts.net` produces `a=studio.tailnet.ts.net`. The joiner then dials `:7443` and gets "Couldn't reach the worker".
  - The same happens with `dayplan-sync --listen :9000 --address host`.
- **Expected outcome:**
  - Hub and setup links give a bare host the hub's or listen port (`host:<port>`, IPv6 in brackets).
  - Addresses that already name a port, and https URLs, are left unchanged.
  - Unit tests (synclink) and an acceptance or unit test cover a port-less manual address on a non-default port.

### FX-3 (from SPEC-1) Log lines the spec's Observability section requires
- **Where:** `internal/adapter/syncclient/session.go` (the discovered-URL path) and `internal/adapter/syncctl/settings.go:69`.
- **Problem:**
  - Nothing logs "worker found by mDNS for a pinned fingerprint (address)".
  - The "device revoked" line has the ID but no name.
- **Expected outcome:**
  - An Info line with the address is logged once per change when a URL found by discovery answers. It never includes the token.
  - The revoke log carries the device ID and name.

### FX-4 (from CONS-1) One device-name sanitiser
- **Where:** `internal/adapter/syncctl/hub.go:121-139` and `internal/adapter/syncclient/command.go:258-276`.
- **Problem:** Two near-copies strip control characters, trim, cap the length and fall back to a default name. syncctl already imports syncclient.
- **Expected outcome:** One exported helper in syncclient, with the fallback as a parameter, used by both places. The mdns `sanitizeName` copy stays, because that package imports only the standard library.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| UX-1 | major | Hub port applies on Enter only | Verified: there is no Apply button and no apply on blur. This is what the approved design chose (design.md:283, "Enter applies; error below"). A visible Apply is worthwhile polish for the busy-port recovery path, but it changes a settled design choice. It goes in the final report. |
| UI-1 | major | `.btn`, `.hint`/`.err` and `.sep` styles repeated across the sync panel components | Verified, but scoped `all: unset` button styling is the codebase's pattern (22 components, no shared button primitive). Extracting one is a cross-cutting UI refactor. Learnings candidate for abstractions.md. |
| SEC-1 | minor | LAN hosts can fill or slow mDNS discovery | Delay only: the certificate pin prevents takeover. The optional cap is offered in FX-1. |
| SEC-2 | minor | The deleted key can remain in free SQLite pages or the WAL | No impact while values are plaintext. Belongs with the Keychain move in feature 17. |
| API-1 | minor | Proto comment cites ADR 0036 | Polish; needs regeneration. |
| API-2 | minor | Page token stops working if its device is revoked mid-listing | Needs more than 50 devices plus a revoke during the listing. |
| API-3 | minor | Undocumented FAILED_PRECONDITION cause; the hub creates a code before the empty-address check | Verified (`pairing.go:123` vs `:137`). Low impact. |
| UX-2, UI-3 | minor | Devices list: no loading state, no retry on error | Polish. The list doesn't gate other controls. |
| UX-3 | minor | A failed Copy is silent | Polish. |
| UX-4 | minor | "hub" vs "worker" wording; the join hint doesn't mention the setup link | Polish. |
| UX-5 | minor | Focus is lost after New code and after a confirmed Reset or Remove | Accessibility polish. |
| UI-2 | minor | `#fff` on the primary button | Polish: use `var(--surface)`. |
| PRAC-3 | minor | Synchronous mDNS calls ignore cancellation and hold locks | Bounded in time. Optional. |
| PRAC-4 | minor | An in-flight pass can write back the old `last_url` | Costs one failed attempt. |
| PRAC-5 | minor | A hub that fails to open at launch shows a bare "Offline" | Rare. |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Learnings candidates
- **Test OS-call adapters under the caller's deadline.** An adapter that wraps a synchronous OS call is tested under the deadline its real caller passes. A browse that always waits its whole timeout, then checks `ctx.Err()`, returns nothing when the caller's deadline equals that timeout (PRAC-1).
- **Links fill in the issuer's port.** An address carried in a link or QR code without a port gets the issuer's port when the link is built. It is never left to the reader's default (PRAC-2).
- **Cap and time-box public-key discovery.** Discovery keyed on a public value, such as an mDNS TXT fingerprint, is untrusted input. Limit how many candidates it adds to the try list and put a time limit on them as a whole (SEC-1).
- **Catalogue the panel's shared styles.** abstractions.md has no shared popover button or form-control style. Add one, together with the sync panel components (UI-1).
