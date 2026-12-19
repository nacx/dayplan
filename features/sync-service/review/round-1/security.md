## Reviewer: security
## Scope checked
I reviewed the diff 8c3d9c4..ebeaf11 against the spec's security section, settled.md, ADR 0034 and the Security section of stacks/go.md. I read every security-relevant file in full: `internal/syncworker/{handler,devices,tls,worker,records}.go`, `migrations/0001_init.sql`, `internal/sqlitedb/sqlitedb.go`, `cmd/dayplan-sync/main.go`, and the validation rules in `api/dayplan/sync/v1/sync.proto`. I also read connect-go v1.21.1 in the module cache (`compression.go`, `handler.go`, `option.go`) to confirm how it limits reads and handles compression. I ran no code.

Trust boundaries covered:
- **Network to worker, unauthenticated:** `Pair`, plus any path without a token.
- **Network to worker, authenticated:** Push, Pull, Watch and CreatePairingCode.
- **Operator CLI to data directory.**
- **Files at rest:** sync.db, cert.pem and key.pem.

## Findings
### SEC-1 [minor] The 4 KiB cap on `Pair` limits the compressed body only, so an unauthenticated caller can make the worker decompress and parse about 4 MiB per request
- Where: `/Users/nacx/src/git-worktrees/dayplan-sync-service/internal/syncworker/handler.go:46-50` and `:76-80`
- Rule: spec, "Security & privacy considerations" ("Request limits bound memory per call"). settled.md [design] says "Pair body > 4 KiB refused". The comment at `handler.go:53-54` says "an unauthenticated caller can't make the worker read more than this". The `stacks/go.md` Security section asks for "size limits on input".
- Evidence:
  - `requireToken` wraps the `Pair` body in `http.MaxBytesReader(rw, r.Body, maxPairBytes)`. That counts bytes on the wire.
  - The Connect handler is built with one handler-wide `connect.WithReadMaxBytes(MaxReadBytes)` (8 MiB).
  - connect-go turns on gzip for every handler by default (`handler.go:383`, `withGzip()`). It limits decompressed output only to `readMaxBytes` (`compression.go:89-107`).
  - So a caller with no token can send a `Pair` request of at most 4 KiB with `Connect-Content-Encoding: gzip` (or the gRPC `grpc-encoding: gzip`). Gzip expands up to about 1000:1, so the body inflates to roughly 4 MiB. Two more full passes over it follow: proto unmarshal copies the string field, and the validate interceptor checks `max_len` and runs the `\p{Cc}` pattern. Only then is the request refused.
  - That is about 1000x the memory and CPU the spec and comment promise per unauthenticated request. It is not an auth bypass, but `Pair` is the one endpoint open to the whole network.
- Fix: give `Pair` its own Connect handler built with `connect.WithReadMaxBytes(maxPairBytes)`, so the limit also applies after decompression. For example, mount a second `syncv1connect.NewSyncServiceHandler` and route the `SyncServicePairProcedure` path to it in `requireToken`. Alternatively, refuse a compressed `Pair` body in `requireToken`. Either way, add a unit test that sends a gzip `Pair` which inflates past 4 KiB and expects RESOURCE_EXHAUSTED.

I found no other issues. What I checked and found sound:
- **Tokens:** 256-bit tokens from crypto/rand, stored as SHA-256 and looked up by hash, so there is no timing oracle on the plaintext. Shape is checked before the lookup.
- **Codes:** 128-bit codes. Use is single, with consume-and-insert done in one transaction: `w.mu` plus `BEGIN IMMEDIATE`, so a CLI in another process is also serialised. Every refusal returns the same PERMISSION_DENIED message. The setup code is refused once any device exists, checked inside the same transaction.
- **Auth before body:** the token check runs before the body is read. A path that is not exactly `Pair` fails closed to UNAUTHENTICATED.
- **Revocation:** it is re-checked on every request and at each Watch heartbeat.
- **SQL:** every statement is parameterised.
- **Files:** they are 0600; temp files are written through `os.CreateTemp` and then renamed. The DB file is pre-created 0600, and SQLite gives -wal/-shm the same mode.
- **TLS:** minimum version 1.2. The P-256 cert has a 128-bit random serial.
- **Secrets on the server:** `ReadHeaderTimeout` is set. Neither tokens nor codes are logged; the setup code goes to stdout only. Internal errors are logged server-side and reach the client as a generic INTERNAL.
- **Dependencies:** no new ones beyond those already pinned (connect, validate, uuid, modernc sqlite).

## Learnings candidates
- A per-route size cap that sits in front of a Connect/gRPC handler (for example `http.MaxBytesReader`) bounds only the compressed body: connect-go enables gzip by default and limits decompressed size only by its own `WithReadMaxBytes`. A tighter limit for unauthenticated procedures needs its own handler built with that option, or compressed bodies refused. (Stacks: go, protobuf; applies to design and review.)
