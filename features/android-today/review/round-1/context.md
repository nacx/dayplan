# Review context: round 1 (lean mode)

Built once per round by `factory.py review-round` and shared by every reviewer. Start here: read
`diff.patch` instead of re-running `git diff`, and explore beyond these files only as far as a
finding needs.

- Worktree: `/Users/nacx/src/git-worktrees/dayplan-android-today`
- Diff range for this round: `79ee9b3c721c550d04d4849a0921ae93c4c72028..c330d0790564f978466ed2ced74b5031bb544f00`
- Full feature range: `79ee9b3c721c550d04d4849a0921ae93c4c72028..c330d0790564f978466ed2ced74b5031bb544f00`
- Diff: `/Users/nacx/src/dayplan/.factory/features/android-today/review/round-1/diff.patch` · 86 files, +8824 −537 (excluding generated) · large
- Checks: `/Users/nacx/src/dayplan/.factory/features/android-today/review/round-1/checks.md`
- Round 1 of at most 5

## Commits in range

- c330d07 docs(android-today): ADR 0039 on day views and the device time zone
- 8ac2ae5 feat(android-today): Today performance budgets on a benchmark build
- db5b57c feat(android-today): a debug-only sample day
- cfb7f8d feat(android-today): TalkBack reads each row as one item
- faa9ee4 fix(android-today): no client timeout on server streams
- ded4414 feat(android-today): the Today screen
- 3563121 test(android-today): acceptance tests
- aafc874 feat(android-today): the Today view model and local preferences
- 67b0276 feat(android-today): Today rows and labels
- 404e74b feat(android-today): live day views and a shared day watcher
- b6674f2 feat(android-today): the core's day view
- d72c093 feat(android-today): the bridge sets the device time zone
- 0d9c08f feat(android-today): contracts for the day view and the device time zone

## Changed files

| status | file | lines |
|---|---|---|
| M | `Makefile` | +2 −2 |
| M | `android/README.md` | +13 −0 |
| M | `android/app/build.gradle.kts` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DayCounts.java` | +419 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DayCountsOrBuilder.java` | +43 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DayTask.java` | +879 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DayTaskOrBuilder.java` | +92 −0 |
| M | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/PlannerServiceClient.kt` | +20 −0 |
| M | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/PlannerServiceClientInterface.kt` | +11 −0 |
| M | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/Task.java` | +20 −20 |
| M | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/TaskOrBuilder.java` | +4 −4 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchDayRequest.java` | +174 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchDayRequestOrBuilder.java` | +12 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchDayResponse.java` | +1233 −0 |
| A | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/WatchDayResponseOrBuilder.java` | +127 −0 |
| M | `android/app/src/androidTest/java/dev/nacx/dayplan/CorePerfTest.kt` | +3 −2 |
| M | `android/app/src/androidTest/java/dev/nacx/dayplan/ShellTest.kt` | +5 −59 |
| M | `android/app/src/androidTest/java/dev/nacx/dayplan/TestSupport.kt` | +96 −2 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/today/SeedTest.kt` | +142 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayA11yTest.kt` | +143 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayPerfTest.kt` | +174 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayScreenTest.kt` | +62 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodaySupport.kt` | +253 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayTest.kt` | +527 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayThemeTest.kt` | +109 −0 |
| A | `android/app/src/debug/AndroidManifest.xml` | +25 −0 |
| A | `android/app/src/debug/java/dev/nacx/dayplan/debug/Seed.kt` | +134 −0 |
| A | `android/app/src/debug/java/dev/nacx/dayplan/debug/SeedReceiver.kt` | +58 −0 |
| M | `android/app/src/main/java/dev/nacx/dayplan/DayplanApp.kt` | +7 −0 |
| M | `android/app/src/main/java/dev/nacx/dayplan/core/CoreHolder.kt` | +22 −10 |
| M | `android/app/src/main/java/dev/nacx/dayplan/core/GoCore.kt` | +6 −3 |
| A | `android/app/src/main/java/dev/nacx/dayplan/prefs/LocalPrefs.kt` | +26 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/prefs/SharedLocalPrefs.kt` | +56 −0 |
| M | `android/app/src/main/java/dev/nacx/dayplan/shell/MainActivity.kt` | +9 −10 |
| D | `android/app/src/main/java/dev/nacx/dayplan/shell/ShellScreen.kt` | +0 −101 |
| D | `android/app/src/main/java/dev/nacx/dayplan/shell/ShellViewModel.kt` | +0 −97 |
| A | `android/app/src/main/java/dev/nacx/dayplan/today/Glyphs.kt` | +63 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/today/Labels.kt` | +87 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/today/TodayRows.kt` | +114 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt` | +429 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/today/TodayUiState.kt` | +69 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/today/TodayViewModel.kt` | +222 −0 |
| M | `android/app/src/main/java/dev/nacx/dayplan/ui/theme/Color.kt` | +40 −0 |
| M | `android/app/src/main/java/dev/nacx/dayplan/ui/theme/Theme.kt` | +14 −1 |
| M | `android/app/src/main/res/values/strings.xml` | +39 −4 |
| M | `android/app/src/test/java/dev/nacx/dayplan/core/CoreHolderTest.kt` | +14 −4 |
| D | `android/app/src/test/java/dev/nacx/dayplan/shell/ShellViewModelTest.kt` | +0 −152 |
| A | `android/app/src/test/java/dev/nacx/dayplan/today/FakePrefs.kt` | +30 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/today/LabelsTest.kt` | +84 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/today/TodayAcceptanceTest.kt` | +376 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/today/TodayRowsTest.kt` | +126 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/today/TodayViewModelTest.kt` | +127 −0 |
| M | `android/scripts/check-apk.sh` | +7 −0 |
| M | `api/dayplan/v1/planner.proto` | +61 −2 |
| M | `api/gen/dayplan/v1/dayplanv1connect/planner.connect.go` | +42 −0 |
| M | `api/gen/dayplan/v1/planner.pb.go` | +557 −244 (generated) |
| M | `api/gen/openapi/dayplan.v1.openapi.yaml` | +106 −2 |
| M | `docs/adr/0011-api-pagination-and-intent-rpcs.md` | +3 −1 |
| M | `docs/adr/0014-optimistic-overlay-client-ids.md` | +3 −1 |
| M | `docs/adr/0028-android-shell.md` | +2 −1 |
| M | `docs/adr/0038-android-composition-and-build.md` | +2 −1 |
| A | `docs/adr/0039-android-day-views-and-zone.md` | +65 −0 |
| M | `docs/architecture.md` | +2 −1 |
| M | `internal/adapter/connectapi/convert.go` | +42 −0 |
| M | `internal/adapter/connectapi/server.go` | +19 −0 |
| M | `internal/core/core.go` | +4 −0 |
| A | `internal/core/dayview.go` | +198 −0 |
| A | `internal/core/dayview_test.go` | +442 −0 |
| M | `internal/core/pending.go` | +33 −15 |
| M | `internal/core/planner.go` | +7 −1 |
| M | `mobile/bridge/bridge.go` | +7 −3 |
| M | `mobile/bridge/bridge_test.go` | +2 −2 |
| M | `mobile/bridge/wiring_test.go` | +2 −2 |
| A | `mobile/bridge/zone.go` | +53 −0 |
| A | `mobile/bridge/zone_test.go` | +44 −0 |
| A | `mobile/bridge/zonetest/zone_test.go` | +52 −0 |
| M | `test/acceptance/android-skeleton/bridge_test.go` | +2 −2 |
| M | `test/acceptance/android-skeleton/helpers_test.go` | +1 −1 |
| M | `test/acceptance/android-skeleton/sync_test.go` | +2 −2 |
| A | `test/acceptance/android-today/README.md` | +58 −0 |
| A | `test/acceptance/android-today/day_test.go` | +246 −0 |
| A | `test/acceptance/android-today/doc.go` | +20 −0 |
| A | `test/acceptance/android-today/helpers_test.go` | +119 −0 |
| A | `test/acceptance/android-today/live_test.go` | +191 −0 |
| M | `test/acceptance/harness/helpers.go` | +28 −0 |
| M | `ui/src/gen/dayplan/v1/planner_pb.ts` | +207 −29 |

## Related code (references a changed file's name; not in the diff)

- `docs/adr/0012-go-tool-modules.md` (mentions `Makefile`)
- `.github/workflows/ci.yml` (mentions `build`)
- `.gitignore` (mentions `build`)
- `CONTRIBUTING.md` (mentions `build`)
- `README.md` (mentions `build`)
- `android/.gitignore` (mentions `build`)
- `android/app/gen/build/buf/validate/AnyRules.java` (mentions `build`)
- `android/app/gen/build/buf/validate/AnyRulesOrBuilder.java` (mentions `build`)
- `android/app/gen/build/buf/validate/BoolRules.java` (mentions `build`)
- `android/app/gen/build/buf/validate/BoolRulesOrBuilder.java` (mentions `build`)
- `android/app/src/test/java/dev/nacx/dayplan/core/BridgeHttpClientTest.kt` (mentions `PlannerServiceClient`)
- `test/acceptance/apply-remote/helpers_test.go` (mentions `PlannerServiceClient`)
- `test/acceptance/apply-remote/normalize_test.go` (mentions `PlannerServiceClient`)
- `test/acceptance/blocker-reason/errors_test.go` (mentions `PlannerServiceClient`)
- `test/acceptance/blocker-reason/helpers_test.go` (mentions `PlannerServiceClient`)
- `test/acceptance/blocker-reason/lifetime_test.go` (mentions `PlannerServiceClient`)
- `android/app/src/main/java/dev/nacx/dayplan/core/CoreState.kt` (mentions `PlannerServiceClientInterface`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/AddTaskResponse.java` (mentions `Task`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/AddTaskResponseOrBuilder.java` (mentions `Task`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ClearReminderResponse.java` (mentions `Task`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/ClearReminderResponseOrBuilder.java` (mentions `Task`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/CompleteTaskRequest.java` (mentions `Task`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/CompleteTaskRequestOrBuilder.java` (mentions `Task`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/CompleteTaskResponse.java` (mentions `Task`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/CompleteTaskResponseOrBuilder.java` (mentions `Task`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DeleteTaskRequest.java` (mentions `Task`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DeleteTaskRequestOrBuilder.java` (mentions `Task`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/DeleteTaskResponse.java` (mentions `TaskOrBuilder`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/GetSnapshotResponse.java` (mentions `TaskOrBuilder`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/LinkTasksResponse.java` (mentions `TaskOrBuilder`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/MoveTaskResponse.java` (mentions `TaskOrBuilder`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/NestTaskResponse.java` (mentions `TaskOrBuilder`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/RedoResponse.java` (mentions `TaskOrBuilder`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/SetPhaseResponse.java` (mentions `TaskOrBuilder`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StartTaskResponse.java` (mentions `TaskOrBuilder`)
- `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/StopTaskResponse.java` (mentions `TaskOrBuilder`)
- `test/acceptance/harness/history.go` (mentions `Seed`)
- `android/app/src/main/AndroidManifest.xml` (mentions `DayplanApp`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/OneCoreTest.kt` (mentions `CoreHolder`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/ThemeTest.kt` (mentions `MainActivity`)

## Brain

- `/Users/nacx/src/dayplan/.factory/project.md`
- `/Users/nacx/src/dayplan/.factory/architecture.md`
- `/Users/nacx/src/dayplan/.factory/conventions.md`
- `/Users/nacx/src/dayplan/.factory/abstractions.md`
- `/Users/nacx/src/dayplan/.factory/learnings.md`
- `/Users/nacx/src/dayplan/.factory/decisions/`

## Learnings that apply to review

## A composition root's Close gates every entry point; real launches catch what tests don't 
- `Close` on a composition root (the bridge) gates and waits for **every** exported entry point, lifecycle methods with their own contexts included (`SyncOnce`, `StartSync`), not only the transport; work that outlives a request derives from one root context `Close` cancels. A UI feature on Android is launched on the AVD (installed APK, light and dark) before its slice is done: unit tests with fakes didn't catch connect-kotlin's main-thread reflection, StrictMode did. `test/acceptance/mac-hub-pairing` `TestAC28_AddressOrder` can fail under a full parallel `make test`; re-run it alone before treating it as a regression.
- Why: android-skeleton design critique ARCH-4 (SyncOnce/StartSync outside the gate); slice 5's first real launch died on a StrictMode DiskReadViolation; slice 0's `make test` saw the AC28 flake (3/3 alone).
- Applies to: design, build, review
- Source: features/android-skeleton (2026-12-20)
## Fakes model the real environment; each OS adapter meets the real thing once 
- An acceptance or e2e fake must model what every real machine has (a Bonjour host name, a real responder's timing), and each OS-facing adapter gets at least one test against the real dependency, called exactly as its real caller calls it (same deadline, same options). Links and QR codes carry the issuer's port for any address without one, never leaving it to the reader's default.
- Why: mac-hub-pairing r1 blocking PRAC-1 — the fake mDNS bus hid that `Discover` returned nothing under the sync client's 3 s deadline (the darwin test called it with `context.Background()`); the e2e network had no host name and exposed an addressless link failing INVALID_ARGUMENT; r1 blocking PRAC-2 — a port-less manual address reached joiners as 7443.
- Applies to: design, build, review
- Source: features/mac-hub-pairing (2026-12-19)
## Clamp ACs reach the clamp; mutation notes name each guard 
- An AC that tests a page-size clamp names a page sequence that actually reaches it (with 1200 records, page 500 then 5000 never hits the 1000 clamp: pull 5000 from 0). A mutation check recorded in `checks.md` or the notes names each guard removed separately ("fails without cap A; fails without cap B"), so a redundant guard isn't recorded as tested.
- Why: sync-service AC-6 was amended at build after the test writer found the clamp unreachable; round 2 TEST-1 found the Pair wire cap untested on its own although the notes said "fails without either cap".
- Applies to: spec, build, review
- Source: features/sync-service (2026-12-19)
## Vitest fake cores: catch up before a later event; order races with deferreds 
- The fake cores in `ui/src/lib/stores/tasks.test.ts` never stream this client's own commands, while the store's revision advances only on stream events: a test that pushes a later event (sync or another client) first pushes a catch-up event (the core's state at its revision), or the revision jump discards confirmed answers. To test a race between an answer and an event, compute the answer before the event and deliver it after (deferreds in the handler), use `setCollapsed` (never in the undo mirror, same serial queue) as a marker that the queue drained, and check the test fails with the fix disabled.
- Why: device-undo's first AC-12 tests passed for the wrong reason (discarded answers), and the in-flight redo test passed without its fix until the ordering and marker were added; it then also showed the design's guard couldn't work.
- Applies to: build, review
- Source: features/device-undo (2026-12-19)
## Observability lines are traced like ACs; contracts checked in a scratch worktree 
- Every log line a spec's Observability section lists (start/stop, first error, **recovery**, **stopped**) is traced to a logger call in build and review, like an AC: no acceptance test exercises them. When build slices land while the test writer works, "compile and fail against the contracts" is checked in a scratch `git worktree add --detach <contracts-sha>` with the test folder copied in, and the branch-head run shows which ACs are already green.
- Why: sync-client r1 SPEC-2 (major): "sync recovered" and "sync stopped" were missing; the test writer's run overlapped slices 1–5a.
- Applies to: spec, build, review
- Source: features/sync-client (2026-12-19)
## Replicated merge rules are deterministic, closed, and never defeat a command's own write 
- A clamp or bound in a replicated merge is a pure function of the write (every replica decides alike) or applies only to the local clock; clamping a stored stamp to the receiver's own `now` diverges replicas. One validity predicate covers received **and** issued values, with a round-trip test (the value issued above the highest accepted one passes the peers' check, or the write is refused). Then list every path that writes registers the user didn't target (override flushes, generation, follow-up writes): a refusal or a normalization reaches each of them. Normalization overrides must never make a command's accepted write ineffective (a greedy-by-stamp rule judges the newest write last).
- Why: apply-remote's spec found sync-store's `HLC.Receive` clamp diverging replicas; design critique ARCH-1 found an override out-ranking the user's own nesting; review took 3 rounds on the stamp bound (r1 int64 wrap, r2 the bound itself, r3 the flush reaching a frozen register).
- Applies to: spec, design, review
- Source: features/apply-remote (2026-12-19)
## A revive lists every check that treats brought-back rows specially 
- When a design brings a soft-deleted row back under the same ID, list every invariant check that treats "brought back" rows specially (`checkCycles` re-checks a revived task's stored links, `checkTree`, reminders kept for deleted tasks) and decide for each whether the revive may fail the command or resurrect hidden state. Links and reminders kept for undo come back with the row.
- Why: occurrence-ids revived a deleted successor; review r1 PRAC-1 found its stored Blocks links (added by another client) can close a cycle and fail the completion, which the spec said always succeeds. Deferred to feature 3.
- Applies to: design, review
- Source: features/occurrence-ids (2026-12-19)
## "Nothing recorded" asserts first prove the fixture was recorded; store rollback via a trigger 
- An assertion that something stays empty (a no-op write records nothing, a rejected write leaves no trace) first asserts the fixture's own changes *were* recorded; otherwise it passes against a stub that records nothing. To prove a store transaction rolls back everything it wrote, fail its **last** statement with a test-only SQLite `BEFORE UPDATE … RAISE(ABORT)` trigger (check the statement is a real UPDATE: `INSERT OR REPLACE` doesn't fire UPDATE triggers), then assert rows and in-memory state are unchanged.
- Why: sync-store's AC-4 and AC-18 acceptance tests passed against the slice-0 stub until the test writer added the guard; review r1 TEST-1 found the store failure test only failed before anything was recorded.
- Applies to: build, review
- Source: features/sync-store (2026-12-19)
## gomobile with pinned tools; foreign callbacks into Kotlin channels need a cancellable delivery 
- `gomobile bind` finds `gobind` only on `PATH` (`exec.LookPath`), never through `go tool`: with tools pinned in a tool module, build gobind into a repo-local bin and prepend it to `PATH`; unset macOS `CGO_CFLAGS`/`CGO_LDFLAGS`/`MACOSX_DEPLOYMENT_TARGET` exports for the NDK; `gomobile bind` also needs `golang.org/x/mobile` in the bound module (a `tools`-tagged blank import of `x/mobile/bind` keeps it through tidy).
- A blocking foreign callback (gomobile, JNI) that hands stream data to a Kotlin channel with `runBlocking { send }` runs each delivery under a per-stream `Job` cancelled when the consumer closes, and swallows the `CancellationException` before the callback returns: `Channel.close` (connect-kotlin's `receiveClose`) doesn't abort a suspended send, so the producer blocks forever and the native side's shutdown waits on it. Test with a consumer that stops reading with 2+ messages pending.
- Android: "retry by reopening the app" doesn't re-run `Application.onCreate` (cached process): a once-per-process resource whose open can fail needs an idempotent reopen-from-failed hook on activity creation. connect-kotlin's javalite codec loads kotlin-reflect on the calling thread on first use (~66 ms of disk reads): never call generated clients on the main thread; debug StrictMode `penaltyDeath` catches it.
- Why: dayplan android-skeleton design ARCH-1/ARCH-2, review r1 PRAC-1 (major, reproduced on the JVM), slice 5's first launch.
- Stacks: go, kotlin (android)
- Applies to: design, build, review
- Source: dayplan/features/android-skeleton (2026-12-20)
## Test an OS-call adapter under its caller's deadline; untrusted discovery is capped and stops on a match 
- An adapter wrapping a synchronous OS call (an mDNS browse, a resolve) is tested under the deadline its real caller passes, not `context.Background()`: a browse that always waits its full timeout and then checks `ctx.Err()` returns nothing when the caller's deadline equals that timeout. Budget the deadline (browse for part, resolve with the rest).
- Discovery keyed on a public value (a fingerprint in an mDNS TXT record) is untrusted input: cap and time-box the candidates it adds to a connection try list as a whole, keep the pin/auth check on every candidate, and an early stop waits for the first *matching* answer, not any answer (one unrelated or spoofed advert otherwise cuts the search short).
- Why: dayplan mac-hub-pairing review r1 blocking PRAC-1 (the client's rediscovery found nothing in the real app; a fake bus hid it) and SEC-1; r2 SEC-1/PRAC-1 (early stop on a non-matching batch, deferred).
- Stacks: go, any
- Applies to: design, build, review
- Source: dayplan/features/mac-hub-pairing (2026-12-19)
## A client mirror allowed to diverge must say what the user sees next
- When a spec lets an optimistic client mirror drop (or keep) more than the authority, it states what the user sees on the next action: a mirror that dropped more doesn't predict "nothing", it predicts the next older step, so the user sees a wrong-step flash and the stacks stay misaligned until a new step clears redo. Decide it at spec time (accept, send the authority's dropped refs, or resync on a mismatched answer).
- Why: dayplan device-undo review r1 PRAC-1 (deferred): sync events list every visibly changed task, the core drops by stored entity kind, so the UI mirror over-drops on reminder/link changes.
- Stacks: any
- Applies to: spec, design, review
- Source: dayplan/features/device-undo (2026-12-19)
## Cap unauthenticated Connect procedures on the decoded size, not only the wire 
- An `http.MaxBytesReader` in front of a Connect/gRPC handler bounds only the compressed body: connect-go accepts gzip by default and limits the decoded size only by `WithReadMaxBytes`, so a 4 KiB gzip body inflates to MiB before it is refused. Serve the unauthenticated procedure from a second handler (same implementation) built with its own `WithReadMaxBytes`, routed by its exact path in the auth wrapper; keep the wire cap too (connect streams an over-limit gzip body to the end to report its size, so the wire cap bounds CPU); list RESOURCE_EXHAUSTED in its documented errors; test plain and gzip bodies on both sides of the cap, each test failing with its own cap removed.
- Why: dayplan sync-service review r1 TEST-1/SEC-1/API-1 (Pair, the only unauthenticated RPC); fixed and confirmed in r2.
- Stacks: go, protobuf
- Applies to: design, build, review
- Source: dayplan/features/sync-service (2026-12-19)
## Validate untrusted logical-clock stamps at the boundary, and refuse issuing at the limit
- Check a received hybrid-logical-clock stamp's wall time and counter, not only its replica: a "+1 above the stored stamp" carry into a wider field overflows at that field's limit, and a MaxInt sentinel can tie a planted value. No finite bound is closed under +1, so share one validity rule between received and issued stamps and refuse a local write whose stamp would break it, rather than issue one peers reject (which silently splits the register).
- Why: dayplan apply-remote review r1 (int64 wrap from a planted `MaxInt64` stamp), r2 (a stamp exactly at the new bound), r3 (bulk writes reaching the frozen register).
- Stacks: any
- Applies to: design, review
- Source: dayplan/features/apply-remote (2026-12-19)
## Azure custom roles: no condition on a built-in role, and one role name per scope 
- An ABAC delegation condition narrows only the roleAssignments actions; every other action of a built-in role stays unconditioned (Role Based Access Control Administrator also carries `*/read` and `Microsoft.Support/*`). Grant a custom role holding exactly the conditioned actions. Custom role display names are unique per Entra tenant, so a fixed-name role assignable at one subscription breaks the customer's second subscription: name custom roles per scope (or manage AssignableScopes tenant-wide) and say which in the design.
- Why: patch-service azure-aks-discovery r1 SEC-1 (install tier was Reader-wide), r2 PRAC-1 (second subscription's setup collided).
- Stacks: azure, terraform, any
- Applies to: design, review
- Source: patch-service/features/azure-aks-discovery (2026-12-15)
## Hand-written adapters to third-party APIs: every documented status, faithful fakes 
- Handle every documented success code (an upsert of an existing object may answer 204 with no body, whatever `Prefer` asks) and model "already exists" in the fake, not only "created". A probe that turns "no useful answer" into "not found" must whitelist the statuses that mean absence (404, a challenge naming nothing); throttling and outages are ours, or they become INVALID_ARGUMENT that clients never retry.
- Why: patch-service azure-aks-discovery r1 PRAC-1 (Graph upsert 204 would fail every second connect), API-1 (ARM 429/5xx reported as "subscription not found").
- Stacks: any
- Applies to: design, build, review
- Source: patch-service/features/azure-aks-discovery (2026-12-15)
## Review customer-run setup against every multi-account case; copied constructs inherit defects 
- Scripts and Terraform the customer runs are never exercised by fakes: walk them through each multi-account case the spec lists (second account, same tenant/org, reconnect), not only the first connect. A fix that adds a second instance of an existing construct copies its latent defects, so re-check the original's assumptions in the same pass.
- Why: patch-service azure-aks-discovery r2 PRAC-1 (the discovery role's fixed name had been wrong since round 1; the new install role copied it).
- Stacks: any
- Applies to: design, review
- Source: patch-service/features/azure-aks-discovery (2026-12-15)

## Risk triggers

- api: API contract files: api/dayplan/v1/planner.proto, api/gen/openapi/dayplan.v1.openapi.yaml
- security: dependency changes: android/app/build.gradle.kts; added code uses filepath.join
- ux: added code prints output, defines flags or returns user-facing errors
