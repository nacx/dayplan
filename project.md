# Project: dayplan

- Onboarded: 2026-12-01 at commit `4d1d5b8` (main, in sync with origin) · Last refresh: 2026-12-12 at commit `fc71b51` (main, in sync with origin; 44 commits since onboarding)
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

CI is `.github/workflows/ci.yml`: one job per check, shared setup in `.github/actions/setup/action.yml` (Go version from `tools/go.mod`, Node 24, npm caches). lint, test, e2e, check and breaking run on **`ubuntu-latest`**; lint/test/e2e set `GOFLAGS: -tags=purego`, which drops Wails' cgo GUI code so Linux needs no GTK/WebKit (`ci.yml:26-31`). `build` is the only **macOS** job and runs after `needs: [lint, check, test, e2e]` (`ci.yml:86-94`). `ci-checks` aggregates every job and is the required check (`ci.yml:96-117`). CI triggers on pushes to `main` and on PRs only, so the `factory` brain branch never runs CI. A change is green when `ci-checks` passes.

| Action | Command | Source |
|--------|---------|--------|
| lint (Go incl. depguard, buf lint/format, svelte-check, prettier, e2e specs typecheck + prettier, `plist-check`) | `make lint` | `ci.yml:40`, `Makefile:134-141` |
| unit test (Go `-race` `./internal/... .` + api module + vitest) | `make test-unit` | `Makefile:114` |
| acceptance test | `make test-acceptance` (`test/acceptance`) | `Makefile:120` |
| unit + acceptance | `make test` | `ci.yml:49`, `Makefile:111` |
| e2e | `make test-e2e`: ui-build, the e2e server's Go tests, then Playwright (WebKit, `@playwright/test` 1.65.1 pinned in its own npm package `test/e2e`). CI runs it as a **parallel Linux job** after `npx playwright install-deps webkit`, with `E2E_ARGS='--grep-invert @perf'`: frame-budget `@perf` specs run locally only | `ci.yml:51-63`, `Makefile:24,124` |
| codegen | `make gen` (buf from `api/` → `api/gen/dayplan/v1`, `api/gen/openapi`, `ui/src/gen`) | `Makefile:91` |
| format | `make format` | `Makefile:152` |
| license headers | `make license` (Apache 2.0 via addlicense + .svelte loop) | `Makefile:159` |
| **check** | `make check` = gen + license + format, then **fails on any uncommitted change** | `ci.yml:71`, `Makefile:102` <!-- confirmed --> |
| api breaking | `make breaking` (buf breaking vs `BREAKING_BASE ?= origin/main`, PRs only). A feature whose target is `mobile` runs `make breaking BREAKING_BASE=origin/mobile` <!-- confirmed: device-reminders learn 2026-12-19 (branch: device-reminders → mobile) --> | `ci.yml:84`, `Makefile:172-175` |
| build | `make build` → `bin/dayplan.app` (macOS job) | `ci.yml:94`, `Makefile:71` |
| plist check | `make plist-check`: `NSUserNotificationAlertStyle=alert` in both `build/darwin/Info.plist` and `Info.dev.plist` (part of lint) | `Makefile:143-150` |
| benchmarks (budgets) | `make bench` | `Makefile:130` |
| local | `make dev` / `make run` / `make install` / `make uninstall` (INSTALL_DIR, lsregister) / `make icons` | `Makefile:61-95,203` |

All Go tools are pinned in `tools/go.mod` (protoc plugins in `tools/protoc/go.mod`) and run with `go tool -modfile=...` via the Makefile `GO_TOOL` var and `api/buf.gen.yaml` — never `go run pkg@version` (ADR 0012). Nothing needs a global install except Go, Node and Xcode CLT. A fresh worktree has no `ui/dist`: run `make ui-build` once before `make lint`/`go build` (`main.go` embeds `ui/dist`).

## Repo map

- `api/`: API contract module (protos in `api/dayplan/v1`, buf config; generated code under `api/gen/`: `dayplan/v1`, `dayplan/v1/dayplanv1connect`, `openapi`)
- `internal/domain/`: pure domain (Task, Day, Priority, Phase, ranks; `link.go` Link/Pair/Blocked/Reaches; `reminder.go` Reminder/Snooze; `recurrence.go` Rule/Series/Cadence; `LastDay`)
- `internal/core/`: the headless application (`Planner`, `Store`, `Clock`, `Service`)
- `internal/store/sqlite/`: `core.Store` on SQLite, with embedded migrations
- `internal/adapter/connectapi/`: `core.Planner` served as the Connect API
- `internal/adapter/apphttp/`: webview HTTP routing, debug timing, UI error reports (`/__dayplan/report`), `WebviewSemantics`
- `internal/adapter/dockbadge/`, `internal/adapter/notify/`: OS integration loops behind ports (Dock badge; reminders → notifications)
- `internal/testutil/`: test clocks (leaf, test-only)
- `main.go` (+ `bundle_darwin.go`/`bundle_other.go`): composition root plus the Wails window and the Wails port impls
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
  - Phone gestures (drag, swipe, paging) also get **play buttons** that run each gesture on every option at once with synthetic pointer events and a visible finger dot: the user reviews on a laptop, without touch. <!-- confirmed: android-gestures learn 2026-12-21 -->
  - Options must differ in a meaningful way (layout, affordance, density, glyph treatment), not just colors; each states its trade-offs against `docs/tenets.md`.
  - When the user likes an option but wants more of it (other glyphs, styles), add its variants to the **same** prototype (a new tab, or a picker bar on the combined prototype that swaps them live) rather than a new file; record the pick in `settled.md`. <!-- confirmed: android-polish learn 2026-12-22 (branch: android-polish → mobile) -->
  - When the user picks a **mix** of options (header from one, list from another, tweaks), build **one combined prototype** from that mix and their tweaks, publish it, and get it approved (iterate on it if they ask) **before** the design gate; record the mix and the combined prototype's link in `design.md` → Visual design. <!-- confirmed: android-calendar learn 2026-12-22 (branch: android-calendar → mobile) -->

## Repo conventions for factory output <!-- confirmed -->

- **Decisions:** real architectural decisions become **committed ADRs in `docs/adr/NNNN-short-title.md`**, continuing the sequence. Before writing one, check the highest number on `main` **and on every in-flight sibling branch** (`git ls-tree <branch> docs/adr/`), including **local unpushed branches and worktrees** (`git branch`, `git worktree list`): parallel features collide (dependencies took 0017, already used by drag-reorder, and renumbered to 0018 in review; calendar-views found 0019 on the local-only subtasks branch and took 0020). <!-- confirmed: dependencies learn 2026-12-02; calendar-views learn 2026-12-02 --> `BRAIN/decisions/` is **not** used.
  - **Amendments** <!-- confirmed: markdown-notes learn 2026-12-05 -->: an ADR that amends an earlier one adds "amended by [NNNN](…): <what changed>" to the earlier ADR's status line in the same change (as 0001 → 0023, 0007/0013/0017 → 0020).
  - **Claimed numbers** <!-- confirmed: markdown-notes learn 2026-12-05 -->: in-flight designs claim numbers independently (scheduling and subtasks both aim at 0022). Before taking a number, also grep every in-flight feature's design.md/plan.md for claimed `docs/adr/00NN` names, and record the claim in the design so later features see it. The same applies to migration numbers and proto field numbers; on a collision the later merger renumbers, never below a number already merged (`migrate` skips versions ≤ `user_version`). <!-- confirmed: reminders learn 2026-12-06 -->
- **Tests:** acceptance tests go **per feature** in `test/acceptance/<feature-slug>/` (e.g. `test/acceptance/today-list/`), wired by the shared importable harness `test/acceptance/harness` (`harness.NewClient(t)`, `harness.Now`). Each feature folder has a `README.md` listing every acceptance criterion of the feature (ID, short name, Given/When/Then description, and where it is tested: acceptance or e2e). Each acceptance test function carries a one-line comment naming the AC it covers, e.g. `// AC-4: completing a carried-over task keeps its day and creation time.` <!-- confirmed: user, today-list plan gate 2026-12-01 --> E2E tests go in `test/e2e`; unit tests sit next to the code.
- **Privacy:** the brain lives on a local orphan `factory` branch (worktree at `.factory/`), shared through the custom ref `refs/factory/brain` on origin (not a branch: invisible on GitHub, no CI, not fetched by clones), excluded from the main checkout through `.git/info/exclude`. Never commit factory files to a code branch, never add them to the repo `.gitignore`. <!-- confirmed: user 2026-12-12 -->

## Factory settings

- review.max_rounds: 10
- review.extra_skills: []
