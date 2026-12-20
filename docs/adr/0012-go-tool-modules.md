# 12. Pin Go tools in tool modules and run them with `go tool`

**Status:** accepted (2026-12-01); amended by [0038](0038-android-composition-and-build.md):
`golang.org/x/mobile` is in the app's `go.mod` as the AAR's bind runtime, kept by a `tools`-tagged
import

**Context.** Dev tools (Wails, buf, golangci-lint, addlicense, protoc plugins) were pinned inline
as `go run pkg@version`. That re-resolves the module and relinks the binary on every invocation,
which is slow, and the versions are scattered across the Makefile and `api/buf.gen.yaml`. Go 1.24
added the `tool` directive: tools are recorded in a `go.mod`, verified by `go.sum`, and
`go tool` caches the built binaries.

**Decision.**
- Never use `go run pkg@version` for tools. Add the tool with `go get -tool pkg@version` to a tools
  module and invoke it with `go tool -modfile=<module>/go.mod <name>`.
- `tools/go.mod` holds the dev tools. The Makefile defines `GO_TOOL := go tool -modfile=$(ROOT)tools/go.mod`
  (absolute, because recipes `cd`) and one variable per tool (`WAILS`, `BUF`, `LINT`, `ADDLIC`).
- `tools/protoc/go.mod` holds the protoc plugins, called from `api/buf.gen.yaml` as
  `["go", "tool", "-modfile=../tools/protoc/go.mod", "<plugin>"]`. It is a separate module because
  buf pulls a newer `google.golang.org/protobuf` than the runtime in `api/go.mod`; the generator must
  match the runtime.
- Tool modules are kept out of the app's `go.mod` so tool dependencies never leak into the app's
  dependency graph.
- To bump a tool: `cd tools && go get -tool pkg@version` (or `tools/protoc`), then `make check`.

**Consequences.** Faster runs after the first build, versions in one reviewable place, and
`go.sum` verification for tools. CI caches all `go.sum` files and takes the Go version from
`tools/go.mod`, the highest `go` directive across modules. Non-Go tools (protoc-gen-es, Prettier,
ESLint) stay pinned in `ui/package.json`.
