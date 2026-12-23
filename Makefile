# Copyright 2026 Ignasi Barrera
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# dayplan build. `make help` lists the targets. The desktop app is macOS only (docs/adr/0001); the
# Android app builds from the Android section (docs/adr/0028, 0038), which alone needs a JDK, the
# Android SDK and NDK r30.

APP      := dayplan
# The macOS bundle and display name. The binary, module and data dir stay lowercase.
APP_NAME := Dayplan
BIN      := bin
UI       := ui
API      := api
E2E      := test/e2e
# Extra Playwright arguments for test-e2e, e.g. E2E_ARGS=reorder.spec.ts.
E2E_ARGS ?=
# Parallel e2e workers, each with its own server (default: half the CPUs, at most 8). Set this,
# not Playwright's --workers, so the server starts one instance per worker.
E2E_WORKERS ?=
# Whether test-e2e also runs the frame-budget specs (@perf), alone on one worker. CI sets it to 0:
# its shared runners have no GPU and miss frames for reasons unrelated to the app.
E2E_PERF ?= 1
# The race detector for Go tests; `make test RACE=` runs them without it (about 3x faster).
RACE ?= -race
BUNDLE_ID   := dev.nacx.dayplan
INSTALL_DIR ?= $(HOME)/Applications
LSREGISTER  := /System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister

# Tools are pinned in tools/go.mod and run with `go tool` (ADR 0012): no global installs,
# and the binaries are cached after the first run. -modfile is absolute because some recipes cd.
ROOT     := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))
GO_TOOL  := go tool -modfile=$(ROOT)tools/go.mod
WAILS    := $(GO_TOOL) wails3
BUF      := $(GO_TOOL) buf
LINT     := $(GO_TOOL) golangci-lint
ADDLIC   := $(GO_TOOL) addlicense
GOMOBILE := $(GO_TOOL) gomobile
# gomobile finds gobind only on PATH (exec.LookPath), so it is built from the same pinned module
# into bin/tools, which the Android targets put first on PATH (docs/adr/0038).
GOBIND   := $(ROOT)bin/tools/gobind

LICENSE_HEADER := build/license-header.txt
# Generated, vendored or binary content that must not get license headers.
LICENSE_IGNORE := -ignore 'bin/**' -ignore 'ui/node_modules/**' -ignore 'ui/dist/**' \
                  -ignore 'ui/src/gen/**' -ignore 'api/gen/**' -ignore 'build/darwin/**' \
                  -ignore 'test/e2e/node_modules/**' -ignore 'test/e2e/test-results/**' \
                  -ignore 'test/e2e/playwright-report/**' -ignore 'android/app/gen/**' \
                  -ignore 'android/**/build/**' -ignore 'android/.gradle/**' -ignore 'android/.kotlin/**' \
                  -ignore 'android/app/libs/**' -ignore 'android/gradlew' -ignore 'android/gradlew.bat' \
                  -ignore 'android/gradle/wrapper/**' -ignore 'website/node_modules/**' \
                  -ignore 'website/build/**' -ignore 'website/.docusaurus/**'

export CGO_ENABLED := 1
ifeq ($(shell uname -s),Darwin)
export MACOSX_DEPLOYMENT_TARGET := 13.0
export CGO_CFLAGS  := -mmacosx-version-min=13.0
export CGO_LDFLAGS := -mmacosx-version-min=13.0
endif

PROD_FLAGS := -tags production -trimpath -buildvcs=false -ldflags="-w -s"
DEV_FLAGS  := -buildvcs=false -gcflags=all="-l"

.DEFAULT_GOAL := help

##@ Develop

.PHONY: dev
dev: ui-deps ## Run the app with hot reload (Go rebuilds, Vite HMR for the UI)
	$(WAILS) dev -config ./build/config.yml -port 9245

.PHONY: run
run: build ## Build and run the production app
	./$(BIN)/$(APP_NAME).app/Contents/MacOS/$(APP)

##@ Build

.PHONY: build
build: ui-build ## Build the production .app bundle into bin/
	go build $(PROD_FLAGS) -o $(BIN)/$(APP) .
	$(call bundle,$(APP_NAME).app,Info.plist)

.PHONY: build-sync
build-sync: ## Build the standalone sync worker into bin/dayplan-sync
	go build $(PROD_FLAGS) -o $(BIN)/dayplan-sync ./cmd/dayplan-sync

.PHONY: install
install: build ## Build and install Dayplan.app into INSTALL_DIR (default ~/Applications)
	@$(call quit_app)
	mkdir -p "$(INSTALL_DIR)"
	rm -rf "$(INSTALL_DIR)/$(APP_NAME).app"
	ditto "$(BIN)/$(APP_NAME).app" "$(INSTALL_DIR)/$(APP_NAME).app"
	@# Re-register so Finder and the Dock pick up a changed icon or Info.plist.
	$(LSREGISTER) -f "$(INSTALL_DIR)/$(APP_NAME).app"

.PHONY: uninstall
uninstall: ## Remove Dayplan.app from INSTALL_DIR (keeps your data)
	@$(call quit_app)
	-$(LSREGISTER) -u "$(INSTALL_DIR)/$(APP_NAME).app" 2>/dev/null
	rm -rf "$(INSTALL_DIR)/$(APP_NAME).app"

.PHONY: gen
gen: ui-deps ## Regenerate API code (Go, TS, OpenAPI, Android Kotlin/Java) from api/*.proto
	cd $(API) && $(BUF) generate
	cd $(API) && $(BUF) generate --template ../android/buf.gen.yaml

.PHONY: icons
icons: ## Regenerate build/darwin/icons.icns from build/appicon.png
	@# Only the .icns: a Liquid Glass Assets.car needs actool from full Xcode.
	cd build && $(WAILS) generate icons -input appicon.png -macfilename darwin/icons.icns -windowsfilename "$$TMPDIR/dayplan-icon.ico"

##@ Android

ANDROID     := android
AAR         := $(ANDROID)/app/libs/dayplan-core.aar
APK         := $(ANDROID)/app/build/outputs/apk/debug/app-debug.apk
GRADLE      := cd $(ANDROID) && ./gradlew --console=plain
# Instrumented tests annotated @Perf run only through android-perf (on the dayplan-spike AVD).
PERF_ANNOTATION := dev.nacx.dayplan.Perf

.PHONY: android-env
android-env:
	@missing=""; \
	for v in JAVA_HOME ANDROID_HOME ANDROID_NDK_HOME; do \
		eval "val=\$$$$v"; if [ -z "$$val" ] || [ ! -d "$$val" ]; then missing="$$missing $$v"; fi; \
	done; \
	if [ -n "$$missing" ]; then \
		echo "android: set$$missing (see android/README.md), e.g."; \
		echo '  export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"'; \
		echo '  export ANDROID_HOME=~/Library/Android/sdk ANDROID_NDK_HOME=$$ANDROID_HOME/ndk/30.0.16248370'; \
		exit 1; \
	fi

$(GOBIND): $(ROOT)tools/go.mod $(ROOT)tools/go.sum
	go build -modfile=$(ROOT)tools/go.mod -o $(ROOT)bin/tools/ golang.org/x/mobile/cmd/gobind

.PHONY: android-aar
android-aar: android-env $(GOBIND) ## Build the Go core as an Android library (gomobile bind, arm64)
	@# The macOS CGO flags exported above would reach the NDK's clang: drop them for the bind.
	@# libs/ holds only ignored output, so a fresh clone doesn't have it.
	mkdir -p $(dir $(AAR))
	PATH="$(ROOT)bin/tools:$$PATH" env -u CGO_CFLAGS -u CGO_LDFLAGS -u MACOSX_DEPLOYMENT_TARGET \
		$(GOMOBILE) bind -target=android/arm64 -androidapi 26 -trimpath -ldflags "-s -w" \
		-javapkg dev.nacx.dayplan -o $(AAR) ./mobile/bridge

.PHONY: android-apk
android-apk: android-aar ## Assemble the debug APK
	$(GRADLE) :app:assembleDebug

# The sideload release, signed with your own key (android/README.md, Release (sideload)).
.PHONY: android-release
android-release: android-env ## Build the signed release APK (dev.nacx.dayplan) for sideloading
	$(ANDROID)/scripts/release-apk.sh --check
	$(MAKE) --no-print-directory android-aar
	$(ANDROID)/scripts/release-apk.sh

.PHONY: android-install
android-install: android-release ## Build the release APK and install it on the connected phone (adb)
	$(ANDROID)/scripts/install-apk.sh $(ANDROID)/app/build/outputs/apk/release/app-release.apk

.PHONY: android-test
android-test: android-check ## Run the bridge's Go tests, the Android unit tests and the APK checks
	go test $(RACE) ./mobile/...

.PHONY: android-check
android-check: android-apk ## Run the Android unit tests and the APK checks (not the Go tests: test-unit runs them)
	$(GRADLE) :app:testDebugUnitTest
	@if [ -x $(ANDROID)/scripts/check-apk.sh ]; then $(ANDROID)/scripts/check-apk.sh $(APK); fi

.PHONY: android-test-device
android-test-device: android-aar ## Run the instrumented tests on a running emulator or device (not @Perf; the sync ones need make android-peer)
	$(GRADLE) :app:connectedDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.notAnnotation=$(PERF_ANNOTATION)

.PHONY: android-peer
android-peer: ## Run the host test peer the instrumented sync tests pair with (worker on :7543, control on :7544, away from a hub on 7443; Ctrl-C stops)
	go build -o bin/androidpeer ./test/androidpeer
	bin/androidpeer

.PHONY: android-perf
android-perf: android-aar ## Check the core's and the Today screen's budgets on the dayplan-spike AVD (@Perf tests, benchmark build)
	$(GRADLE) :app:connectedBenchmarkAndroidTest -Pdayplan.testBuildType=benchmark -Pandroid.testInstrumentationRunnerArguments.annotation=$(PERF_ANNOTATION)

##@ Docs

WEBSITE := website

.PHONY: docs-serve
docs-serve: docs-deps ## Preview the documentation site with live reload (website/)
	cd $(WEBSITE) && npm run start

.PHONY: docs-build
docs-build: docs-deps ## Build the documentation site into website/build
	cd $(WEBSITE) && npm run typecheck && npm run build

.PHONY: docs-screenshots-mac
docs-screenshots-mac: ## Retake the docs' Mac screenshots from the real app with made-up tasks (SCENES="week month" for some)
	website/screenshots/mac.sh $(SCENES)

.PHONY: docs-screenshots-android
docs-screenshots-android: ## Retake the docs' Android screenshots on a running emulator (needs make android-apk)
	website/screenshots/android.sh $(SCENES)

.PHONY: docs-deps
docs-deps: $(WEBSITE)/node_modules/.package-lock.json
$(WEBSITE)/node_modules/.package-lock.json: $(WEBSITE)/package.json $(WEBSITE)/package-lock.json
	cd $(WEBSITE) && npm ci
	@touch $@

##@ Verify

.PHONY: check
check: gen license format ## Regenerate, add license headers and format; fail if anything is left uncommitted
	@if [ -n "$$(git status --porcelain)" ]; then \
		echo "make check: the tree has uncommitted changes (from generation, license headers, formatting, or local edits):"; \
		git status --short; \
		exit 1; \
	fi
	@echo "make check: clean"

.PHONY: test
test: test-unit test-acceptance ## Run unit and acceptance tests

.PHONY: test-unit
test-unit: ui-deps ui-dist ## Run unit tests (Go packages, the e2e server and the UI)
	go test $(RACE) ./internal/... ./cmd/... ./mobile/... ./$(E2E)/... .
	cd $(API) && go test ./...
	cd $(UI) && npm test

.PHONY: test-acceptance
test-acceptance: ## Run acceptance tests (real stack through the API, test/acceptance)
	go test $(RACE) ./test/acceptance/...

.PHONY: test-e2e
test-e2e: ui-build e2e-deps ## Run end-to-end tests (real UI and core in WebKit, test/e2e) in parallel, then the @perf specs alone
	cd $(E2E) && npx playwright install webkit
	cd $(E2E) && $(if $(E2E_WORKERS),E2E_WORKERS=$(E2E_WORKERS) )npx playwright test --grep-invert @perf $(E2E_ARGS)
ifneq ($(E2E_PERF),0)
	cd $(E2E) && E2E_WORKERS=1 npx playwright test --grep @perf --pass-with-no-tests $(E2E_ARGS)
endif

.PHONY: bench
bench: ## Run Go benchmarks (performance budgets, see docs/tenets.md)
	go test -run '^$$' -bench . -benchmem ./...

.PHONY: lint
lint: ui-deps ui-dist e2e-deps plist-check ## Lint Go (incl. import boundaries), protos, UI, e2e specs and plists
	$(LINT) run ./...
	cd $(API) && $(BUF) lint
	cd $(API) && $(BUF) format --diff --exit-code
	cd $(UI) && npm run check && npm run format:check
	cd $(E2E) && npm run check && npm run format:check

.PHONY: plist-check
# Reminders are alerts that stay on screen until dismissed: both bundles must ask for that style.
# Hub mode needs local network access and its Bonjour service type declared (ADR 0036).
plist-check:
	@for p in build/darwin/Info.plist build/darwin/Info.dev.plist; do \
		style=$$(awk '/<key>NSUserNotificationAlertStyle<\/key>/ { getline; gsub(/^[ \t]*<string>|<\/string>[ \t]*$$/, ""); print; exit }' "$$p"); \
		if [ "$$style" != alert ]; then \
			echo "$$p: NSUserNotificationAlertStyle is '$$style', want 'alert'"; exit 1; \
		fi; \
		why=$$(awk '/<key>NSLocalNetworkUsageDescription<\/key>/ { getline; gsub(/^[ \t]*<string>|<\/string>[ \t]*$$/, ""); print; exit }' "$$p"); \
		if [ -z "$$why" ]; then \
			echo "$$p: NSLocalNetworkUsageDescription is missing (ADR 0036)"; exit 1; \
		fi; \
		if ! awk '/<key>NSBonjourServices<\/key>/ { f = 1 } f && /<string>_dayplan-sync\._tcp<\/string>/ { ok = 1 } f && /<\/array>/ { exit } END { exit !ok }' "$$p"; then \
			echo "$$p: NSBonjourServices must list _dayplan-sync._tcp (ADR 0036)"; exit 1; \
		fi; \
	done

.PHONY: format
format: ui-deps e2e-deps ## Format Go, protos, UI and e2e code
	$(LINT) fmt ./...
	cd $(API) && $(BUF) format -w
	cd $(UI) && npm run format
	cd $(E2E) && npm run format

.PHONY: license
license: ## Add the Apache 2.0 license header to source files that lack it
	$(ADDLIC) -f $(LICENSE_HEADER) $(LICENSE_IGNORE) .
	@# addlicense does not know .svelte files: prepend the header as an HTML comment.
	@for f in $$(find $(UI)/src -name '*.svelte' -not -path '*/gen/*'); do \
		head -c 1000 "$$f" | grep -qi copyright && continue; \
		{ echo '<!--'; sed -e 's/^/  /' -e 's/^ *$$//' $(LICENSE_HEADER); echo '-->'; echo; cat "$$f"; } > "$$f.tmp"; \
		mv "$$f.tmp" "$$f"; \
		echo "$$f"; \
	done

.PHONY: breaking
# Compare against the remote-tracking main: a CI pull-request checkout has origin/main but no
# local main branch. Override to compare against something else, e.g. BREAKING_BASE=main.
BREAKING_BASE ?= origin/main

breaking: ## Fail on breaking API changes against origin/main
	cd $(API) && $(BUF) breaking --against '../.git#ref=$(BREAKING_BASE),subdir=api'

##@ Housekeeping

.PHONY: clean
clean: ## Remove build output
	rm -rf $(BIN) $(UI)/dist $(E2E)/test-results $(E2E)/playwright-report
	rm -rf $(WEBSITE)/build $(WEBSITE)/.docusaurus
	rm -rf $(ANDROID)/app/libs/*.aar $(ANDROID)/app/libs/*.jar $(ANDROID)/build $(ANDROID)/app/build

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_-]+:.*##/ {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2} /^##@/ {printf "\n\033[1m%s\033[0m\n", substr($$0, 5)}' $(MAKEFILE_LIST)

# --- internal targets (used by `make dev` through build/config.yml) ---

.PHONY: ui-deps ui-dist ui-build ui-dev build-dev run-dev e2e-deps

# main.go embeds ui/dist, which only exists after a UI build. Lint and tests only need the
# package to compile, so give the embed a placeholder instead of building the whole UI.
# A real build (vite) empties ui/dist and replaces it.
ui-dist: $(UI)/dist
$(UI)/dist:
	mkdir -p $@ && touch $@/.placeholder

ui-deps: $(UI)/node_modules/.package-lock.json
$(UI)/node_modules/.package-lock.json: $(UI)/package.json $(UI)/package-lock.json
	cd $(UI) && npm ci
	@touch $@

e2e-deps: $(E2E)/node_modules/.package-lock.json
$(E2E)/node_modules/.package-lock.json: $(E2E)/package.json $(E2E)/package-lock.json
	cd $(E2E) && npm ci
	@touch $@

ui-build: ui-deps
	cd $(UI) && npm run build

ui-dev: ui-deps
	cd $(UI) && npm run dev

build-dev:
	@mkdir -p $(UI)/dist && touch $(UI)/dist/.keep
	go build $(DEV_FLAGS) -o $(BIN)/$(APP) .

run-dev:
	$(call bundle,$(APP_NAME).dev.app,Info.dev.plist)
	./$(BIN)/$(APP_NAME).dev.app/Contents/MacOS/$(APP)

# quit_app: ask a running installed dayplan to quit gracefully (it owns the SQLite db), then wait.
define quit_app
	osascript -e 'if application id "$(BUNDLE_ID)" is running then tell application id "$(BUNDLE_ID)" to quit' >/dev/null 2>&1 || true; \
	for i in 1 2 3 4 5 6 7 8 9 10; do pgrep -qif "$(INSTALL_DIR)/$(APP_NAME).app/" || break; sleep 0.5; done
endef

# bundle(<name>.app, <plist>): wrap bin/$(APP) in an ad-hoc signed macOS app bundle.
define bundle
	rm -rf "$(BIN)/$(1)"
	mkdir -p "$(BIN)/$(1)/Contents/MacOS" "$(BIN)/$(1)/Contents/Resources"
	cp build/darwin/icons.icns "$(BIN)/$(1)/Contents/Resources/"
	@# The About panel shows Credits.rtf under the copyright: the link to the docs site.
	cp build/darwin/Credits.rtf "$(BIN)/$(1)/Contents/Resources/"
	cp "$(BIN)/$(APP)" "$(BIN)/$(1)/Contents/MacOS/"
	cp "build/darwin/$(2)" "$(BIN)/$(1)/Contents/Info.plist"
	codesign --force --deep --sign - "$(BIN)/$(1)" 2>/dev/null
endef
