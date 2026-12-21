# Review context: round 1 (lean mode)

Built once per round by `factory.py review-round` and shared by every reviewer. Start here: read
`diff.patch` instead of re-running `git diff`, and explore beyond these files only as far as a
finding needs.

- Worktree: `/Users/nacx/src/git-worktrees/dayplan-android-editing`
- Diff range for this round: `7b52c38bdc83b32c789a15dbcabe51ae68c9b007..a179776278ede888611318a3b59a89ad5b0cde01`
- Full feature range: `7b52c38bdc83b32c789a15dbcabe51ae68c9b007..a179776278ede888611318a3b59a89ad5b0cde01`
- Diff: `/Users/nacx/src/dayplan/.factory/features/android-editing/review/round-1/diff.patch` · 56 files, +4963 −161 (excluding generated) · large
- Checks: `/Users/nacx/src/dayplan/.factory/features/android-editing/review/round-1/checks.md`
- Round 1 of at most 5

## Commits in range

- a179776 docs(android-editing): the phone's Today editing and targeted undo
- b49b9ac perf(android-editing): the list fills the screen; a tap rebuilds one row
- eb51e54 test(android-editing): wait out the closing sheet; Undo by its click action
- 98c1740 fix(android-editing): keep the entry bar on the keyboard; sheet in the app's colors
- 388d1eb test(android-editing): back out of the sheet past the keyboard; scroll Today rows into view
- 88acff8 feat(android-editing): priority in a subtask's sheet too
- a70b8f8 test(android-editing): acceptance tests for AC-1..AC-23
- 1cc6cbf feat(android-editing): TalkBack for notices and adds
- 183ce99 feat(android-editing): delete with Undo, and the entry bar
- 33597ea feat(android-editing): action sheet for status, note and priority
- fe0b125 feat(android-editing): status check tap, grace period and failure notice
- 05c096a feat(android-editing): pending overlay, predictions and the serial writer
- b01bab6 feat(android-editing): targeted undo in the core
- dbab49c feat(android-editing): contracts
- 477ba36 fix(android): expect the Dayplan label in the APK check

## Changed files

| status | file | lines |
|---|---|---|
| M | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/PlannerServiceClient.kt` | +10 −7 |
| M | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/PlannerServiceClientInterface.kt` | +10 −7 |
| M | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UndoRequest.java` | +155 −1 |
| M | `android/app/gen/dev/nacx/dayplan/proto/dayplan/v1/UndoRequestOrBuilder.java` | +31 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/sync/EditSyncTest.kt` | +113 −0 |
| M | `android/app/src/androidTest/java/dev/nacx/dayplan/sync/Peer.kt` | +7 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingA11yTest.kt` | +243 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingPerfTest.kt` | +151 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingSupport.kt` | +204 −0 |
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingTest.kt` | +630 −0 |
| M | `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodaySupport.kt` | +8 −1 |
| M | `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayTest.kt` | +5 −0 |
| M | `android/app/src/main/AndroidManifest.xml` | +2 −1 |
| M | `android/app/src/main/java/dev/nacx/dayplan/core/CoreHolder.kt` | +3 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/core/EditWriter.kt` | +64 −0 |
| M | `android/app/src/main/java/dev/nacx/dayplan/shell/MainActivity.kt` | +34 −3 |
| A | `android/app/src/main/java/dev/nacx/dayplan/today/EntryBar.kt` | +103 −0 |
| M | `android/app/src/main/java/dev/nacx/dayplan/today/Glyphs.kt` | +9 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/today/Pending.kt` | +99 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/today/Predict.kt` | +152 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/today/TaskSheet.kt` | +268 −0 |
| M | `android/app/src/main/java/dev/nacx/dayplan/today/TodayRows.kt` | +46 −8 |
| M | `android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt` | +184 −21 |
| M | `android/app/src/main/java/dev/nacx/dayplan/today/TodayUiState.kt` | +18 −0 |
| M | `android/app/src/main/java/dev/nacx/dayplan/today/TodayViewModel.kt` | +307 −57 |
| M | `android/app/src/main/res/values/strings.xml` | +26 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/core/EditWriterTest.kt` | +85 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/today/EditingAcceptanceTest.kt` | +928 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/today/PendingTest.kt` | +48 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/today/PredictTest.kt` | +141 −0 |
| M | `android/app/src/test/java/dev/nacx/dayplan/today/TodayRowsTest.kt` | +29 −11 |
| M | `android/app/src/test/java/dev/nacx/dayplan/today/TodayViewModelTest.kt` | +37 −0 |
| M | `android/scripts/check-apk.sh` | +1 −1 |
| M | `api/dayplan/v1/planner.proto` | +18 −7 |
| M | `api/gen/dayplan/v1/dayplanv1connect/planner.connect.go` | +20 −14 |
| M | `api/gen/dayplan/v1/planner.pb.go` | +21 −3 (generated) |
| M | `api/gen/openapi/dayplan.v1.openapi.yaml` | +25 −7 |
| M | `docs/adr/0005-commands-and-undo.md` | +2 −1 |
| M | `docs/adr/0013-undo-steps.md` | +2 −1 |
| M | `docs/adr/0039-android-day-views-and-zone.md` | +3 −1 |
| A | `docs/adr/0041-android-editing-and-targeted-undo.md` | +66 −0 |
| M | `docs/architecture.md` | +4 −1 |
| M | `docs/design.md` | +23 −0 |
| M | `internal/adapter/connectapi/server.go` | +10 −1 |
| M | `internal/core/core.go` | +7 −0 |
| M | `internal/core/planner.go` | +24 −2 |
| M | `internal/core/planner_test.go` | +119 −0 |
| M | `internal/core/undo.go` | +3 −0 |
| A | `test/acceptance/android-editing/README.md` | +74 −0 |
| A | `test/acceptance/android-editing/doc.go` | +21 −0 |
| A | `test/acceptance/android-editing/helpers_test.go` | +177 −0 |
| A | `test/acceptance/android-editing/undo_test.go` | +150 −0 |
| M | `test/acceptance/harness/helpers.go` | +20 −0 |
| M | `test/androidpeer/main.go` | +17 −0 |
| M | `test/androidpeer/main_test.go` | +3 −0 |
| M | `ui/src/gen/dayplan/v1/planner_pb.ts` | +24 −8 |

## Related code (references a changed file's name; not in the diff)

- `android/app/src/androidTest/java/dev/nacx/dayplan/CorePerfTest.kt` (mentions `PlannerServiceClient`)
- `android/app/src/test/java/dev/nacx/dayplan/core/BridgeHttpClientTest.kt` (mentions `PlannerServiceClient`)
- `test/acceptance/android-skeleton/helpers_test.go` (mentions `PlannerServiceClient`)
- `test/acceptance/android-skeleton/sync_test.go` (mentions `PlannerServiceClient`)
- `test/acceptance/apply-remote/helpers_test.go` (mentions `PlannerServiceClient`)
- `test/acceptance/apply-remote/normalize_test.go` (mentions `PlannerServiceClient`)
- `test/acceptance/blocker-reason/errors_test.go` (mentions `PlannerServiceClient`)
- `test/acceptance/blocker-reason/helpers_test.go` (mentions `PlannerServiceClient`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/TestSupport.kt` (mentions `PlannerServiceClientInterface`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayPerfTest.kt` (mentions `PlannerServiceClientInterface`)
- `android/app/src/main/java/dev/nacx/dayplan/core/CoreState.kt` (mentions `PlannerServiceClientInterface`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/BackgroundTest.kt` (mentions `Peer`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/PairingTest.kt` (mentions `Peer`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/PeerTest.kt` (mentions `Peer`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/ScanTest.kt` (mentions `Peer`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/TriggersTest.kt` (mentions `Peer`)
- `test/acceptance/android-today/README.md` (mentions `TodaySupport`)
- `android/README.md` (mentions `CoreHolder`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/OneCoreTest.kt` (mentions `CoreHolder`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/ShellTest.kt` (mentions `CoreHolder`)
- `android/app/src/main/java/dev/nacx/dayplan/DayplanApp.kt` (mentions `CoreHolder`)
- `android/app/src/main/java/dev/nacx/dayplan/sync/SyncDriver.kt` (mentions `CoreHolder`)
- `android/app/src/main/java/dev/nacx/dayplan/sync/SyncViewModel.kt` (mentions `CoreHolder`)
- `android/app/src/test/java/dev/nacx/dayplan/core/CoreHolderTest.kt` (mentions `CoreHolder`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/ThemeTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/SyncEntryTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayA11yTest.kt` (mentions `MainActivity`)
- `android/app/src/main/java/dev/nacx/dayplan/sync/SyncEntry.kt` (mentions `Glyphs`)
- `android/app/src/main/java/dev/nacx/dayplan/sync/SyncScreen.kt` (mentions `Glyphs`)
- `docs/adr/0014-optimistic-overlay-client-ids.md` (mentions `Pending`)
- `docs/adr/0016-pending-count-and-background-lifetime.md` (mentions `Pending`)
- `internal/adapter/syncclient/client.go` (mentions `Pending`)
- `internal/adapter/syncclient/client_test.go` (mentions `Pending`)
- `internal/adapter/syncctl/controller.go` (mentions `Pending`)
- `internal/adapter/syncctl/handler.go` (mentions `Pending`)
- `internal/adapter/syncctl/hub_test.go` (mentions `Pending`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayScreenTest.kt` (mentions `TodayScreen`)
- `android/app/src/test/java/dev/nacx/dayplan/today/TodayAcceptanceTest.kt` (mentions `TodayUiState`)
- `android/app/gen/build/buf/validate/Ignore.java` (mentions `strings`)
- `android/app/gen/build/buf/validate/Rule.java` (mentions `strings`)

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
- When the test writer and the lean implementer share one worktree, both commit by explicit pathspec only (never `git add -A`, never `make license`/`format` over the other's uncommitted files without checking `git status`), and the implementer **runs** every test the writer has added before its slice is done (compiling isn't enough). 
- Why (android-today): the implementer's `make license` touched the writer's in-progress file, a header pattern copied from a slice-0 file broke compilation, and two non-void JUnit tests surfaced only when run.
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
- Go on Android: `time.Local` is always UTC (`zoneinfo_android.go` ignores `TZ` and the system property) and `LoadLocation` only searches `/system` and `/data` tzdata: a composition root that needs local days sets `time.Local` once from the device's zone **before** the store loads its times, and embeds `time/tzdata`. 
- connect-kotlin's default `ProtocolClientConfig.timeoutOracle` times out every call after 10 s, **server streams included**: a watch stream is silently cut and reopened every 10 s; give streams no timeout. 
- Compose: a `mergeDescendants` row's `contentDescription` is all TalkBack speaks (its texts are skipped), so it carries the title; test the node's own description, not merged description + text. A `stateIn(WhileSubscribed)` loading marker emitted on every (re)start flashes on each return from the background and drops scroll: emit it only before the first value, hoist `LazyListState`. Frame budgets run on a non-debuggable build with real-time input, never the Compose test clock. JUnit4 rejects `@Test fun x() = runBlocking { … }` that isn't Unit: write `runBlocking<Unit>`. 
- Why: dayplan android-skeleton design ARCH-1/ARCH-2, review r1 PRAC-1 (major, reproduced on the JVM), slice 5's first launch; android-today design investigation (UTC "today"), build logcat (DEADLINE_EXCEEDED every 10 s), review r1 SPEC-1 (blocking) and PRAC-1 (major), slice 9 (100 % "janky" under the test clock).
- Stacks: go, kotlin (android)
- Applies to: design, build, review
- Source: dayplan/features/android-skeleton (2026-12-20), dayplan/features/android-today (2026-12-20)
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
- security: added code uses chmod
- ux: added code prints output, defines flags or returns user-facing errors
