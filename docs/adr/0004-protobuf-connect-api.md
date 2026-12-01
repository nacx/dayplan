# 4. Protobuf + Connect API, served in-process

**Status:** accepted (2026-12-01)

**Context.** The core needs a formal, versioned contract usable from TypeScript now and from
other platforms later, with an OpenAPI description for third parties.

**Decision.**
- Define the API in Protobuf (`api/dayplan/v1`), validated with protovalidate and annotated with
  `google.api.http`. `api/` is its own Go module (`github.com/nacx/dayplan/api`) holding the
  protos, buf config and generated Go and OpenAPI (under `api/gen`), so others can import the contract alone.
- Serve it with `connect-go` (Connect, gRPC and gRPC-Web on one handler); the UI uses
  `@connectrpc/connect` + `protobuf-es` with binary protobuf.
- In the desktop app the handler is mounted as Wails asset-server middleware: the UI calls the
  real API with same-origin `fetch`, in-process, with no TCP port and no Wails bindings.
- Changes reach clients through the server-streaming `WatchChanges`; clients watch, wait for the
  baseline message, then snapshot, so no change is missed.

**Spike results (2026-12-01, macOS, M-series).** Server streaming works through WKWebView's
custom-scheme handler: the UI received the `WatchChanges` baseline message before issuing
`GetSnapshot`. Core time for the first snapshot: 0.24 ms. In-process benchmarks of the full
Connect path with 10k tasks: `AddTask` ~0.23 ms, a ±6-week `GetSnapshot` ~3.7 ms. The webview's
IPC hop adds well under a millisecond, and the UI updates optimistically anyway. The planned
fallback (events over Wails runtime events) is not needed.

**Consequences.** Generated code is committed; CI checks it is fresh and that PRs make no
breaking changes. Serving a phone or web client later means mounting the same handler on an
HTTP server (plus auth), with no core changes.
