# dayplan build. `make help` lists the targets. macOS only for now (see adr/0001).

APP      := dayplan
BIN      := bin
UI       := ui
API      := api

# Pinned tools, run through `go run` so no global installs are needed.
WAILS    := go run github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
BUF      := go run github.com/bufbuild/buf/cmd/buf@v1.75.0
LINT     := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0

export CGO_ENABLED := 1
export MACOSX_DEPLOYMENT_TARGET := 13.0
export CGO_CFLAGS  := -mmacosx-version-min=13.0
export CGO_LDFLAGS := -mmacosx-version-min=13.0

PROD_FLAGS := -tags production -trimpath -buildvcs=false -ldflags="-w -s"
DEV_FLAGS  := -buildvcs=false -gcflags=all="-l"

.DEFAULT_GOAL := help

##@ Develop

.PHONY: dev
dev: ui-deps ## Run the app with hot reload (Go rebuilds, Vite HMR for the UI)
	$(WAILS) dev -config ./build/config.yml -port 9245

.PHONY: run
run: build ## Build and run the production app
	./$(BIN)/$(APP).app/Contents/MacOS/$(APP)

##@ Build

.PHONY: build
build: ui-build ## Build the production .app bundle into bin/
	go build $(PROD_FLAGS) -o $(BIN)/$(APP) .
	$(call bundle,$(APP).app,Info.plist)

.PHONY: gen
gen: ui-deps ## Regenerate API code (Go, TS, OpenAPI) from api/*.proto
	cd $(API) && $(BUF) generate

.PHONY: icons
icons: ## Regenerate macOS icons from build/appicon.png
	cd build && $(WAILS) generate icons -input appicon.png -macfilename darwin/icons.icns -iconcomposerinput appicon.icon -macassetdir darwin

##@ Verify

.PHONY: check
check: lint test gen-check ## Everything CI runs

.PHONY: test
test: test-unit test-acceptance ## Run unit and acceptance tests

.PHONY: test-unit
test-unit: ui-deps ## Run unit tests (Go packages and UI)
	go test -race ./internal/... .
	cd $(API) && go test ./...
	cd $(UI) && npm test

.PHONY: test-acceptance
test-acceptance: ## Run acceptance tests (real stack through the API, test/acceptance)
	go test -race ./test/acceptance/...

.PHONY: test-e2e
test-e2e: ## Run end-to-end tests (real UI and core, test/e2e)
	@echo "test/e2e is not set up yet: it arrives with the first UI feature (see test/e2e/README.md)" && exit 1

.PHONY: bench
bench: ## Run Go benchmarks (performance budgets, see docs/tenets.md)
	go test -run '^$$' -bench . -benchmem ./...

.PHONY: lint
lint: ui-deps ## Lint Go (incl. import boundaries), protos and UI
	$(LINT) run ./...
	cd $(API) && $(BUF) lint
	cd $(API) && $(BUF) format --diff --exit-code
	cd $(UI) && npm run check && npm run format:check

.PHONY: fmt
fmt: ui-deps ## Format Go, protos and UI
	$(LINT) fmt ./...
	cd $(API) && $(BUF) format -w
	cd $(UI) && npm run format

.PHONY: gen-check
gen-check: gen ## Fail if generated code is out of date
	@git diff --exit-code -- $(API) $(UI)/src/gen || (echo "generated code is stale: run 'make gen' and commit" && exit 1)

.PHONY: breaking
breaking: ## Fail on breaking API changes against main
	cd $(API) && $(BUF) breaking --against '../.git#branch=main,subdir=api'

##@ Housekeeping

.PHONY: clean
clean: ## Remove build output
	rm -rf $(BIN) $(UI)/dist

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_-]+:.*##/ {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2} /^##@/ {printf "\n\033[1m%s\033[0m\n", substr($$0, 5)}' $(MAKEFILE_LIST)

# --- internal targets (used by `make dev` through build/config.yml) ---

.PHONY: ui-deps ui-build ui-dev build-dev run-dev
ui-deps: $(UI)/node_modules/.package-lock.json
$(UI)/node_modules/.package-lock.json: $(UI)/package.json $(UI)/package-lock.json
	cd $(UI) && npm ci
	@touch $@

ui-build: ui-deps
	cd $(UI) && npm run build

ui-dev: ui-deps
	cd $(UI) && npm run dev

build-dev:
	@mkdir -p $(UI)/dist && touch $(UI)/dist/.keep
	go build $(DEV_FLAGS) -o $(BIN)/$(APP) .

run-dev:
	$(call bundle,$(APP).dev.app,Info.dev.plist)
	./$(BIN)/$(APP).dev.app/Contents/MacOS/$(APP)

# bundle(<name>.app, <plist>): wrap bin/$(APP) in an ad-hoc signed macOS app bundle.
define bundle
	rm -rf "$(BIN)/$(1)"
	mkdir -p "$(BIN)/$(1)/Contents/MacOS" "$(BIN)/$(1)/Contents/Resources"
	cp build/darwin/icons.icns build/darwin/Assets.car "$(BIN)/$(1)/Contents/Resources/"
	cp "$(BIN)/$(APP)" "$(BIN)/$(1)/Contents/MacOS/"
	cp "build/darwin/$(2)" "$(BIN)/$(1)/Contents/Info.plist"
	codesign --force --deep --sign - "$(BIN)/$(1)" 2>/dev/null
endef
