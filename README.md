# dayplan

A minimalist day planner for macOS. One list, everything edited in place, nothing to wait for.

## Requirements

- Go (see `go.mod`) and Xcode command line tools
- Node.js 24+

All other tools (Wails, buf, golangci-lint, protoc plugins) are pinned and run through `go run`.

## Usage

```sh
make dev     # run with hot reload
make build   # build bin/dayplan.app
make lint    # lint Go (incl. import boundaries), protos and UI
make test    # unit and acceptance tests
make format  # format Go, protos and UI code
make license # add license headers where missing
make check   # gen + license + format, then fail if anything is uncommitted
make help    # everything else
```

Data lives in `~/Library/Application Support/dayplan/dayplan.db` (override with `DAYPLAN_DB`).
`DAYPLAN_DEBUG=1` logs API calls with their duration.

## Layout

| Path | What |
|---|---|
| `api/` | The API contract: protos, buf config, generated Go and OpenAPI. Its own Go module |
| `internal/domain` | Pure domain |
| `internal/core` | The headless application (`core.Planner`) |
| `internal/store/sqlite` | Persistence |
| `internal/adapter/connectapi` | The core served as the Connect API |
| `main.go` | Composition root and Wails window |
| `ui/` | Svelte 5 + TypeScript UI |
| `build/` | macOS app metadata and icons |
| `test/acceptance` | Black-box acceptance tests against the API |
| `test/e2e` | End-to-end tests driving the real app |
| `docs/` | [Tenets](docs/tenets.md), [architecture](docs/architecture.md), [design](docs/design.md), [ADRs](docs/adr/) |

## License

Apache License 2.0. See [LICENSE](LICENSE).
