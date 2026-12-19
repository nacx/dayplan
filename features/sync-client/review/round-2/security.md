## Reviewer: security (SEC)
## Scope checked
I reviewed round-2 diff 483fb8f..3313bbc (FX-1 https-only enforcement, FX-2 log lines, FX-3 and PRAC-1 changes) against the round-1 verdict and settled.md. I read `/Users/nacx/src/git-worktrees/dayplan-sync-client/internal/adapter/syncclient/transport.go` and the diff, and grepped for every place an HTTP client is built (`command.go:314` for Pair, `session.go:84` for the loop). Both use `PinnedHTTPClient`, and nothing uses `http.DefaultClient` or a bare `http.Client`. I took the green test results from checks.md and ran nothing.

## Findings
None. The SEC-1 / FX-1 fix holds at all three points:
- **Flag parser:** `urlList.Set` calls `core.CheckWorkerURL` while the flags are parsed, so a bad URL is a usage error before anything is dialled. `TestPairRefusesNonHTTPSURLs` checks that a listener gets no connection.
- **Store:** `validPairing` in `internal/store/sqlite/syncstate.go` applies the same check to every stored URL, so a mixed list with one `http://` entry is refused.
- **Transport:** the `httpsOnly` wrapper refuses any request whose scheme isn't `https` before it reaches `http.Transport`. That covers redirects too, because `http.Client` sends each redirect hop through the same RoundTripper. An https redirect to another host goes through the same TLS config, so the pin still applies, and Go drops `Authorization` when a redirect changes host.

`CheckWorkerURL` refuses:
- user info, so no credentials end up in stored URLs or in the new "sync recovered" / "sync stopped" log lines that print the worker URL;
- query, `?` and fragment;
- opaque URLs (`home:7443` parses as scheme `home`, so it's refused);
- an empty host.

An upper-case `HTTPS://` is accepted safely, because `url.Parse` lowercases the scheme before the transport checks it. Neither new log line includes a token, code or value.

The PRAC-1 change (a failed progress read no longer saves zero progress) has no security effect. If the read fails during an UNAUTHENTICATED event, the loop still parks and stops sending requests; only the stored "not authorized" flag isn't written that time.

## Learnings candidates
- Confirm the round-1 candidate: a certificate-pinning client enforces `https` at the flag parser, the stored-config validator and a RoundTripper wrapper. The wrapper covers redirects as well, because every hop goes through the client's RoundTripper. The fix in this feature is a reference implementation (`/Users/nacx/src/git-worktrees/dayplan-sync-client/internal/adapter/syncclient/transport.go`, `/Users/nacx/src/git-worktrees/dayplan-sync-client/internal/core/syncstate.go` `CheckWorkerURL`).
