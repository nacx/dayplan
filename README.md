<p align="center">
  <img src="build/appicon.png" alt="dayplan" width="128" height="128">
</p>

<h1 align="center">dayplan</h1>

<p align="center">
  A minimalist day planner for macOS. One list, everything edited in place, nothing to wait for.
</p>

<p align="center">
  <a href="https://github.com/nacx/dayplan/actions/workflows/ci.yml"><img src="https://github.com/nacx/dayplan/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-812878?labelColor=26235B&logo=apache&logoColor=white" alt="License: Apache 2.0"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white" alt="Go 1.27"></a>
  <img src="https://img.shields.io/badge/macOS-13%2B-000000?logo=apple&logoColor=white" alt="macOS 13+">
  <a href="https://v3.wails.io"><img src="https://img.shields.io/badge/Wails-v3-DF0000?logo=wails&logoColor=white" alt="Wails v3"></a>
  <a href="https://svelte.dev"><img src="https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white" alt="Svelte 5"></a>
  <a href="https://connectrpc.com"><img src="https://img.shields.io/badge/API-Connect%20%2B%20Protobuf-0E5DF5" alt="API: Connect + Protobuf"></a>
</p>

## Requirements

- Go (see `go.mod`) and Xcode command line tools
- Node.js 24+

All other tools (Wails, buf, golangci-lint, addlicense, protoc plugins) are pinned in `tools/` and run with `go tool` (see [ADR 0012](docs/adr/0012-go-tool-modules.md)).

## Usage

```sh
make dev        # run with hot reload
make build      # build bin/dayplan.app
make install    # build and install into ~/Applications (INSTALL_DIR=/Applications for all users)
make uninstall  # remove the installed app; your data stays
make lint       # lint Go (incl. import boundaries), protos and UI
make test       # unit and acceptance tests
make format     # format Go, protos and UI code
make license    # add license headers where missing
make check      # gen + license + format, then fail if anything is uncommitted
make help       # everything else
```

Data lives in `~/Library/Application Support/dayplan/dayplan.db` (override with `DAYPLAN_DB`).
`DAYPLAN_DEBUG=1` logs API calls with their duration.

## Layout

| Path | What |
|---|---|
| `api/` | The API contract: protos and buf config, with generated Go and OpenAPI in `api/gen`. Its own Go module |
| `internal/domain` | Pure domain |
| `internal/core` | The headless application (`core.Planner`) |
| `internal/store/sqlite` | Persistence |
| `internal/adapter/connectapi` | The core served as the Connect API |
| `main.go` | Composition root and Wails window |
| `ui/` | Svelte 5 + TypeScript UI |
| `build/` | macOS app metadata and icons |
| `tools/` | Pinned dev tools (`tools/go.mod`) and protoc plugins (`tools/protoc/go.mod`), run with `go tool` |
| `test/acceptance` | Black-box acceptance tests against the API |
| `test/e2e` | End-to-end tests driving the real app |
| `docs/` | [Tenets](docs/tenets.md), [architecture](docs/architecture.md), [design](docs/design.md), [ADRs](docs/adr/) |

## License

Apache License 2.0. See [LICENSE](LICENSE).
