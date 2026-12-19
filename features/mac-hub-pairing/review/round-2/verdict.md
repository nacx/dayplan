# Round 2 verdict: DONE
All four round-1 fix items are resolved, and no blocking or major finding remains. I checked each fix in the code:
- **FX-1:** `Discover` now returns within the client's 3 s deadline: it browses for at most half the remaining time, stops early, and bounds each resolve step by `end`. The new darwin test calls it under that deadline. `checks.md` reports that it passes against the real responder and fails on 4bf79fa; I did not run it myself.
- **FX-2:** `withPort` gives a bare manual address the hub's port. `cmd/dayplan-sync` `printSetupLink` goes through `synclink.Addresses`, so `--address host` gets the listen port too. Unit and acceptance tests cover a non-default port.
- **FX-3:** The "worker found" Info line logs the address once per change, never the token. The revoke log carries the device ID and name.
- **FX-4:** There is now one `syncclient.DeviceName` helper, used by all three callers.

AC-6, AC-17, AC-27 and AC-28 are now met, as is every other AC on the full feature range. All checks are green.

The security reviewer raised one minor finding and no blocking or major one. It is the same issue as my PRAC-1, so I merged them. I deferred it: it only delays rediscovery, the certificate pin still prevents takeover, and the client falls back to the pairing's own URLs.

## Fix brief
(none)

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| SEC-1 (= PRAC-1) | minor | Discover's early stop can end the browse on a non-matching instance (another dayplan worker, or a planted advert) before the pinned hub answers | Verified in code: `dp_browse_cb` (`internal/adapter/mdns/mdns_darwin.go:122`) sets `done` on the first batch with any instance, and the fingerprint is only checked later in `matching`. The impact is delay only. The pin blocks takeover and token disclosure, and the call falls through to the pairing's URLs. Once the responder has cached both records, a later pass usually gets both in one batch and finds the hub. The fix is to stop early only on a match, with a darwin test that advertises a non-matching instance first. It goes in the final report. |
| PRAC-2 | minor | "Once per change" for the found-worker log is tracked per session | `SyncOnce` builds a new session per call, so the CLI path logs on every pass that discovers. The loop doesn't log again after failing back to the same discovered URL. Both are within the spec's intent. |
| (round 1) UX-1, UI-1, SEC-2, API-1…3, UX-2…5, UI-2, UI-3, PRAC-3…5 | major/minor | carried from round 1 | Reasons as in round-1 `verdict.md`. |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Learnings candidates
- **Early stops in discovery wait for a match.** A "stop at the first answer" shortcut in a discovery browse that filters on an untrusted public value (an mDNS TXT fingerprint) must stop on the first matching answer, not on any answer. Otherwise one unrelated or spoofed advert cuts the search short (mac-hub-pairing r2 SEC-1/PRAC-1).
- **Test OS-call adapters under the caller's deadline.** Carried from round 1, now confirmed by FX-1's test: an adapter that wraps a synchronous OS call is tested under the deadline its real caller passes.
- **Links fill in the issuer's port.** Carried from round 1 (FX-2): an address carried in a link without a port gets the issuer's port when the link is built.
