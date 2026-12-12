# Project: dayplan

- Onboarded: 2026-12-01 at commit `4d1d5b8` (main, in sync with origin) · Last refresh: —
- Purpose: macOS day planner. Tasks are organised per day in one list and edited in place. A headless Go core is exposed through a Protobuf/Connect API, with a Svelte UI in a Wails window.
- Origin: a greenfield scaffold built from an explicit design. The repo docs are the confirmed source of rules, ahead of anything inferred from code: `docs/tenets.md`, `docs/architecture.md`, `docs/design.md` and `docs/adr/`. <!-- confirmed -->

## Stacks & layout

| Stack | Root(s) | Notes |
|-------|---------|-------|
| Go | `./` (`go.mod`, module `github.com/nacx/dayplan`) | app, core, store, adapter; `replace github.com/nacx/dayplan/api => ./api` |
| Go (API module) | `api/` (`api/go.mod`, `github.com/nacx/dayplan/api`) | protos, buf config, generated Go and OpenAPI in `api/gen`; importable on its own <!-- confirmed --> |
| Protobuf | `api/dayplan/v1/*.proto`, `api/buf.yaml`, `api/buf.gen.yaml` | buf v2, protovalidate, googleapis |
| TypeScript / Svelte 5 | `ui/` (`package.json`, `tsconfig.json`, Vite) | generated TS in `ui/src/gen` |
| Desktop shell | Wails v3.1 (`main.go`, `build/config.yml`, `build/darwin/`) | **macOS only** for now <!-- confirmed --> |

## Toolchain (what CI runs = definition of green)

CI is `.github/workflows/ci.yml` on `macos-latest`. A change is green when every row up to and including build passes.

| Action | Command | Source |
|--------|---------|--------|
| lint (Go incl. depguard, buf lint/format, svelte-check, prettier) | `make lint` | `ci.yml:42`, `Makefile:102` |
| unit test (Go `-race` + api module + vitest) | `make test-unit` | `Makefile:84` |
| acceptance test | `make test-acceptance` (`test/acceptance`) | `Makefile:90` |
| unit + acceptance | `make test` | `ci.yml:44`, `Makefile:81` |
| e2e | `make test-e2e`: ui-build, the e2e server's Go tests, then Playwright (WebKit, `@playwright/test` 1.65.1 pinned in its own npm package `test/e2e`). CI runs it after `make test` | `Makefile`, `test/e2e/README.md` |
| codegen | `make gen` (buf from `api/` → `api/gen/dayplan/v1`, `api/gen/openapi`, `ui/src/gen`) | `Makefile:62` |
| format | `make format` | `Makefile:109` |
| license headers | `make license` (Apache 2.0 via addlicense + .svelte loop) | `Makefile:115` |
| **check** | `make check` = gen + license + format, then **fails on any uncommitted change** | `ci.yml:46`, `Makefile:72` <!-- confirmed --> |
| api breaking | `make breaking` (buf breaking vs `main`, PRs only) | `ci.yml:49`, `Makefile:126` |
| build | `make build` → `bin/dayplan.app` | `ci.yml:51`, `Makefile:57` |
| benchmarks (budgets) | `make bench` | `Makefile:98` |

All Go tools are pinned in `tools/go.mod` (protoc plugins in `tools/protoc/go.mod`) and run with `go tool -modfile=...` via the Makefile `GO_TOOL` var and `api/buf.gen.yaml` — never `go run pkg@version` (ADR 0012). Nothing needs a global install except Go, Node and Xcode CLT. A fresh worktree has no `ui/dist`: run `make ui-build` once before `make lint`/`go build` (`main.go` embeds `ui/dist`).

## Repo map

- `api/`: API contract module (protos, buf config, generated Go, `openapi/`)
- `internal/domain/`: pure domain (Task, Day, Priority, Phase, ranks)
- `internal/core/`: the headless application (`Planner`, `Store`, `Clock`, `Service`)
- `internal/store/sqlite/`: `core.Store` on SQLite, with embedded migrations
- `internal/adapter/connectapi/`: `core.Planner` served as the Connect API
- `main.go`: composition root plus the Wails window
- `ui/`: Svelte UI (`src/lib/api`, `src/lib/stores`, `src/lib/components`, `src/styles/tokens.css`)
- `test/acceptance/`: black-box API tests; `test/e2e/`: end-to-end tests
- `docs/`: tenets, architecture, design; `docs/adr/`: ADRs (committed)
- `build/`: Wails config, macOS plist and icons, license header template

## Quality bars

- Review dimensions that apply: architecture, consistency, practices, security, tests, spec, **ux**, **ui** (there is a UI), **api** (the protos). There is no infra beyond CI. <!-- confirmed -->
- Every feature is judged against `docs/tenets.md`. Proposals that add a modal, a loading state, extra clicks, page buttons or a layer leak are rejected. <!-- confirmed -->
- Testing expectations:
  - Unit tests sit next to the code, table-driven.
  - Acceptance tests cover **one test per acceptance criterion** in `test/acceptance`, using the generated client only.
  - **UI features ship e2e tests for their main in-place and keyboard flows** in `test/e2e`. <!-- confirmed -->
- Performance budgets (tenet 9) are guarded by Go benchmarks. A regression is a bug.
- Every source file carries the Apache 2.0 header (`make license`).
- **`make check` must pass (a clean tree) before any change is finished.** <!-- confirmed -->
- **Visual design options at the design gate.** When a feature (or any factory change) alters how the UI presents things (new or changed rows, glyphs, popovers, views, layout, colors, motion), the design phase must produce **3 distinct visual design options** as one **interactive HTML prototype** the user can open and try (real interactions: hover, keys, drag, light/dark, reduced motion where relevant), and the user picks or approves one **before** the design gate. Record the chosen option and why in `design.md`; the plan and build follow only the chosen option. Purely non-visual features skip this. <!-- confirmed: user 2026-12-05 -->
  - Build the prototype from the real design tokens (`ui/src/styles/tokens.css`) and existing glyph style (14×14 stroke, `currentColor`) so options are comparable with the app; keep it self-contained (one HTML file, no build step) under the feature folder (e.g. `FEATURE/design-options.html`) and publish it as a private Artifact for the user to view. It's a factory artifact: never commit it.
  - Options must differ in a meaningful way (layout, affordance, density, glyph treatment), not just colors; each states its trade-offs against `docs/tenets.md`.

## Repo conventions for factory output <!-- confirmed -->

- **Decisions:** real architectural decisions become **committed ADRs in `docs/adr/NNNN-short-title.md`**, continuing the sequence. Before writing one, check the highest number on `main` **and on every in-flight sibling branch** (`git ls-tree <branch> docs/adr/`), including **local unpushed branches and worktrees** (`git branch`, `git worktree list`): parallel features collide (dependencies took 0017, already used by drag-reorder, and renumbered to 0018 in review; calendar-views found 0019 on the local-only subtasks branch and took 0020). <!-- confirmed: dependencies learn 2026-12-02; calendar-views learn 2026-12-02 --> `BRAIN/decisions/` is **not** used.
  - **Amendments** <!-- confirmed: markdown-notes learn 2026-12-05 -->: an ADR that amends an earlier one adds "amended by [NNNN](…): <what changed>" to the earlier ADR's status line in the same change (as 0001 → 0023, 0007/0013/0017 → 0020).
  - **Claimed numbers** <!-- confirmed: markdown-notes learn 2026-12-05 -->: in-flight designs claim numbers independently (scheduling and subtasks both aim at 0022). Before taking a number, also grep every in-flight feature's design.md/plan.md for claimed `docs/adr/00NN` names, and record the claim in the design so later features see it. The same applies to migration numbers and proto field numbers; on a collision the later merger renumbers, never below a number already merged (`migrate` skips versions ≤ `user_version`). <!-- confirmed: reminders learn 2026-12-06 -->
- **Tests:** acceptance tests go **per feature** in `test/acceptance/<feature-slug>/` (e.g. `test/acceptance/today-list/`), wired by the shared importable harness `test/acceptance/harness` (`harness.NewClient(t)`, `harness.Now`). Each feature folder has a `README.md` listing every acceptance criterion of the feature (ID, short name, Given/When/Then description, and where it is tested: acceptance or e2e). Each acceptance test function carries a one-line comment naming the AC it covers, e.g. `// AC-4: completing a carried-over task keeps its day and creation time.` <!-- confirmed: user, today-list plan gate 2026-12-01 --> E2E tests go in `test/e2e`; unit tests sit next to the code.
- **Privacy:** factory artifacts stay private through `.git/info/exclude`. Never commit them, never add them to `.gitignore`.

## Factory settings

- review.max_rounds: 10
- review.extra_skills: []
