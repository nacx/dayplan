## Reviewer: security
## Scope checked
I read the full feature diff (66ebdd19..483fb8f) and focused on the trust boundaries: the pinned TLS client and bearer interceptor (`transport.go`), sessions and failover (`session.go`), the pair/status/unpair CLI (`command.go`, `synccmd.go`, `main.go`), how pairings are stored and the 0600 mode set (`internal/store/sqlite/syncstate.go`, `sqlitedb.MakePrivate`, migration 0009), how pulled records are decoded and validated (`pull.go`, `codec.go`), the worker limit changes (`syncworker/worker.go`, `records.go`, `sync.proto`), and go.mod/go.sum. I checked these against the spec's Security and privacy section and AC-24, `settled.md`, and the Security sections of the go and protobuf stack packs. Commands: grep for URL scheme handling, logging calls and secret fields, and `go mod why` on the new indirect modules. I did not run any tests.

## Findings
### SEC-1 [blocking] An `http://` worker URL turns off the certificate pin and sends the pairing code and device token in plaintext
- Where: /Users/nacx/src/git-worktrees/dayplan-sync-client/internal/adapter/syncclient/command.go:163-169 (`urlList.Set`), command.go:195-201 (runPair checks), /Users/nacx/src/git-worktrees/dayplan-sync-client/internal/store/sqlite/syncstate.go:105-122 (`validPairing`), /Users/nacx/src/git-worktrees/dayplan-sync-client/internal/adapter/syncclient/transport.go:48-75
- Rule: spec.md "Security & privacy considerations": "The pin applies to every stored URL, and a mismatch aborts before any request is sent, so codes and tokens never reach an impostor". Stack go.md Security: "TLS verification never disabled".
- Evidence: Nothing checks the URL scheme. `urlList.Set` only trims the value, and `validPairing` only rejects empty strings. The pin is enforced only in `tls.Config.VerifyConnection`, which runs only for `https`. With `--url http://host:port`, `http.Transport` connects over plain HTTP/1.1 and the pin never runs. `dayplan-sync` prints only a listen address, never a full URL (cmd/dayplan-sync/main.go:175), so the user types the scheme themselves, and `http://` is an easy slip.
  - Concrete scenario: an attacker on the same network intercepts traffic to the worker's address (ARP or DNS spoofing on shared Wi-Fi). The user runs `dayplan sync pair --url http://worker:8443 --fingerprint <right fp> --code <code>`. The attacker answers in plaintext and reads the single-use code from the Pair body. It then replays the code to the real worker over TLS and gets its own device token, which can read all plaintext values and write records into every replica.
  - If the attacker instead relays the Pair call, the URL is stored as given. Every later Push, Pull and Watch then sends `Authorization: Bearer <token>` in cleartext, the CLI prints "paired as …", and nothing warns the user.
- Fix: Require the `https` scheme and a non-empty host (via `url.Parse`), and reject userinfo, query and fragment. Do this both in `urlList.Set`/runPair, as a usage error, and in `validPairing`, as `core.ErrInvalid`, so the store never holds a URL the pin can't protect. Add a unit test that `--url http://…` fails with exit code 2 and stores nothing, and a store test that `Pair` refuses an http URL. Consider also setting `CheckRedirect` to return `http.ErrUseLastResponse` on the pinned client, so no redirect can lead a request off the pinned TLS path.

### SEC-2 [minor] go.mod gains two unrelated indirect modules
- Where: /Users/nacx/src/git-worktrees/dayplan-sync-client/go.mod (`git.sr.ht/~jackmordaunt/go-toast/v2 v2.0.3`, `golang.org/x/image v0.45.0`), plus the matching go.sum lines
- Rule: reviewer method, step 3 (new dependencies: needed, maintained, pinned)
- Evidence: `go mod why` traces both to existing Wails packages (`services/notifications` → go-toast/wintoast, `services/dock` → x/image/font). They are `go mod tidy` catch-up from an earlier feature, not something the sync client needs. Both are pinned and hashed in go.sum, so they are not a vulnerability. The only real dependency change, moving `buf.build/go/protovalidate` to a direct dependency, is justified by `checkPairRequest`.
- Fix: Optional. Either say in the commit or implementation notes that these lines are tidy catch-up, or put them in a separate commit so the feature's supply-chain diff only shows protovalidate.

## Checked and OK
- **Secrets at rest:** `Pair` calls `MakePrivate` (database, -wal, -shm) before the token is written. SQLite creates later -wal and -shm files with the database file's mode. New databases are created 0600.
- **Secrets in output:** the token is never printed or logged. Log lines carry the URL and device ID only. `Status` has no token field.
- **Bearer token:** sent on every streaming and unary call, but never on Pair (the pair client has no interceptor).
- **Pair failover:** moves to the next URL only when no request headers were written, and a fingerprint mismatch stops at once.
- **Untrusted pulled records:** a record sealed with a key or missing its stamp is skipped. Every other record passes `core.CheckRemoteWrite` before `ApplyRemote`. Skip logs name the register, never its value.
- **Read size:** `WithReadMaxBytes(16 MiB)` bounds the decoded size of Pull and Watch responses, gzip included.
- **Fingerprint:** normalized and length-checked on the CLI, then stored as lowercase hex.

## Learnings candidates
- A design that pins a certificate in `VerifyConnection` must also require the `https` scheme everywhere a URL is accepted or stored. An `http://` URL skips TLS, and the pin with it, without any error. (Stacks: go, any. Applies to: design, review.)
