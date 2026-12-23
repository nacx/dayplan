# Review context: round 1 (lean mode)

Built once per round by `factory.py review-round` and shared by every reviewer. Start here: read
`diff.patch` instead of re-running `git diff`, and explore beyond these files only as far as a
finding needs.

- Worktree: `/Users/nacx/src/git-worktrees/dayplan-unified-filters`
- Diff range for this round: `b35c95cb04398db30536a4dc15e47f29a62ff72a..170908e2110b50803a18a709802da1029786507d`
- Full feature range: `b35c95cb04398db30536a4dc15e47f29a62ff72a..170908e2110b50803a18a709802da1029786507d`
- Diff: `/Users/nacx/src/dayplan/.factory/features/unified-filters/review/round-1/diff.patch` · 59 files, +4914 −671 (excluding generated) · large
- Checks: `/Users/nacx/src/dayplan/.factory/features/unified-filters/review/round-1/checks.md`
- Round 1 of at most 5

## Commits in range

- 170908e2 Merge origin/main into unified-filters
- 7978d972 docs(unified-filters): ADR 0047, design and user docs for the filters
- 75c1a765 feat(unified-filters): Android filter button, summary chips and sheet
- 6d150e11 feat(unified-filters): Android leaving rows, added tasks, reveal
- 1ad2c33d feat(unified-filters): Android filter rule, rows and view-model filters
- d7095769 feat(unified-filters): mac leaving rows, no inherit on add, reveal
- 37b0b567 test(unified-filters): acceptance tests for AC-1..AC-25
- ec324c41 feat(unified-filters): mac filter strip, status filter and Done
- 889968f7 feat(unified-filters): mac filter rule, TaskFilters and multi-select priority
- 3acff88f refactor(unified-filters): extract StatusCheck
- bb379298 feat(unified-filters): contracts

## Changed files

| status | file | lines |
|---|---|---|
| A | `android/app/src/androidTest/java/dev/nacx/dayplan/today/FiltersTest.kt` | +396 −0 |
| M | `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayA11yTest.kt` | +9 −6 |
| M | `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodaySupport.kt` | +31 −9 |
| M | `android/app/src/main/java/dev/nacx/dayplan/shell/MainActivity.kt` | +3 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/today/FilterSheet.kt` | +233 −0 |
| A | `android/app/src/main/java/dev/nacx/dayplan/today/Filters.kt` | +84 −0 |
| M | `android/app/src/main/java/dev/nacx/dayplan/today/Glyphs.kt` | +3 −0 |
| M | `android/app/src/main/java/dev/nacx/dayplan/today/TodayRows.kt` | +40 −17 |
| M | `android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt` | +59 −25 |
| M | `android/app/src/main/java/dev/nacx/dayplan/today/TodayUiState.kt` | +21 −1 |
| M | `android/app/src/main/java/dev/nacx/dayplan/today/TodayViewModel.kt` | +173 −16 |
| M | `android/app/src/main/java/dev/nacx/dayplan/today/WeekAgenda.kt` | +11 −1 |
| M | `android/app/src/main/res/values/strings.xml` | +10 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt` | +906 −0 |
| A | `android/app/src/test/java/dev/nacx/dayplan/today/FiltersTest.kt` | +110 −0 |
| M | `android/app/src/test/java/dev/nacx/dayplan/today/TodayViewModelTest.kt` | +16 −0 |
| M | `docs/adr/0028-android-shell.md` | +1 −1 |
| M | `docs/adr/0039-android-day-views-and-zone.md` | +1 −1 |
| A | `docs/adr/0047-unified-task-filters.md` | +68 −0 |
| M | `docs/architecture.md` | +11 −3 |
| M | `docs/design.md` | +25 −10 |
| A | `test/acceptance/unified-filters/README.md` | +59 −0 |
| M | `test/e2e/calendar.ts` | +5 −2 |
| M | `test/e2e/list-inline-add.spec.ts` | +7 −5 |
| M | `test/e2e/priority-filter.spec.ts` | +63 −53 |
| M | `test/e2e/priority-marker.spec.ts` | +6 −4 |
| A | `test/e2e/unified-filters.spec.ts` | +797 −0 |
| A | `test/fixtures/filters.json` | +346 −0 |
| M | `ui/src/App.svelte` | +31 −25 |
| M | `ui/src/lib/actions.test.ts` | +22 −48 |
| M | `ui/src/lib/actions.ts` | +14 −9 |
| M | `ui/src/lib/components/CalendarGrid.svelte` | +71 −27 |
| A | `ui/src/lib/components/FilterStrip.svelte` | +104 −0 |
| A | `ui/src/lib/components/FilterStrip.test.ts` | +53 −0 |
| M | `ui/src/lib/components/PriorityCounter.svelte` | +30 −35 |
| M | `ui/src/lib/components/PriorityCounter.test.ts` | +18 −15 |
| A | `ui/src/lib/components/StatusCheck.svelte` | +98 −0 |
| A | `ui/src/lib/components/StatusCheck.test.ts` | +38 −0 |
| A | `ui/src/lib/components/StatusCounter.svelte` | +104 −0 |
| A | `ui/src/lib/components/StatusCounter.test.ts` | +81 −0 |
| M | `ui/src/lib/components/StatusMenu.svelte` | +2 −49 |
| M | `ui/src/lib/components/TaskList.svelte` | +96 −37 |
| M | `ui/src/lib/components/TaskRow.svelte` | +2 −1 |
| A | `ui/src/lib/filter-rules.test.ts` | +168 −0 |
| A | `ui/src/lib/filter-rules.ts` | +92 −0 |
| D | `ui/src/lib/priority-filter.svelte.ts` | +0 −64 |
| D | `ui/src/lib/priority-filter.test.ts` | +0 −119 |
| M | `ui/src/lib/priority.test.ts` | +2 −54 |
| M | `ui/src/lib/priority.ts` | +1 −19 |
| M | `ui/src/lib/stores/tasks.svelte.ts` | +4 −2 |
| M | `ui/src/lib/stores/tasks.test.ts` | +11 −0 |
| A | `ui/src/lib/task-filters.svelte.ts` | +166 −0 |
| A | `ui/src/lib/task-filters.test.ts` | +163 −0 |
| M | `ui/src/lib/tree.test.ts` | +6 −0 |
| M | `ui/src/lib/tree.ts` | +5 −2 |
| M | `website/docs/android/overview.md` | +15 −1 |
| M | `website/docs/mac/filtering.md` | +20 −7 |
| M | `website/docs/mac/keyboard-shortcuts.md` | +1 −1 |
| M | `website/docs/mac/status-and-priority.md` | +2 −2 |

## Related code (references a changed file's name; not in the diff)

- `test/acceptance/android-today/README.md` (mentions `TodayA11yTest`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/today/DetailsSupport.kt` (mentions `TodaySupport`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/today/EditingSupport.kt` (mentions `TodaySupport`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/today/GesturesSupport.kt` (mentions `TodaySupport`)
- `test/acceptance/android-editing/README.md` (mentions `TodaySupport`)
- `test/acceptance/android-ui-tweaks/README.md` (mentions `TodaySupport`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/OneCoreTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/ThemeTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/remind/AccessDetailsTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/remind/AccessTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/remind/AlarmsTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/BackgroundTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/DetailsSyncTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/EditSyncTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/PairingTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/ReminderSyncTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/ScanTest.kt` (mentions `MainActivity`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/sync/SyncEntryTest.kt` (mentions `MainActivity`)
- `android/app/src/main/java/dev/nacx/dayplan/sync/SyncEntry.kt` (mentions `Glyphs`)
- `android/app/src/main/java/dev/nacx/dayplan/sync/SyncScreen.kt` (mentions `Glyphs`)
- `android/app/src/main/java/dev/nacx/dayplan/today/EntryBar.kt` (mentions `Glyphs`)
- `android/app/src/main/java/dev/nacx/dayplan/today/LinksCard.kt` (mentions `Glyphs`)
- `android/app/src/main/java/dev/nacx/dayplan/today/MonthGrid.kt` (mentions `Glyphs`)
- `android/app/src/main/java/dev/nacx/dayplan/today/ReminderNoteCard.kt` (mentions `Glyphs`)
- `android/app/src/main/java/dev/nacx/dayplan/today/SearchOverlay.kt` (mentions `Glyphs`)
- `android/app/src/main/java/dev/nacx/dayplan/today/SubtasksCard.kt` (mentions `Glyphs`)
- `android/app/src/main/java/dev/nacx/dayplan/today/Swipe.kt` (mentions `Glyphs`)
- `android/app/src/main/java/dev/nacx/dayplan/today/TaskControls.kt` (mentions `Glyphs`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/ShellTest.kt` (mentions `TodayScreen`)
- `android/app/src/androidTest/java/dev/nacx/dayplan/today/TodayScreenTest.kt` (mentions `TodayScreen`)
- `android/app/src/test/java/dev/nacx/dayplan/today/CalendarAcceptanceTest.kt` (mentions `TodayUiState`)
- `android/app/src/test/java/dev/nacx/dayplan/today/EditingAcceptanceTest.kt` (mentions `TodayUiState`)
- `android/app/src/test/java/dev/nacx/dayplan/today/GesturesAcceptanceTest.kt` (mentions `TodayUiState`)
- `android/app/src/test/java/dev/nacx/dayplan/today/ReminderNoteTest.kt` (mentions `TodayUiState`)
- `android/app/src/test/java/dev/nacx/dayplan/today/SearchAcceptanceTest.kt` (mentions `TodayUiState`)
- `android/app/src/test/java/dev/nacx/dayplan/today/TodayAcceptanceTest.kt` (mentions `TodayUiState`)
- `android/app/src/main/java/dev/nacx/dayplan/today/DropTarget.kt` (mentions `WeekAgenda`)
- `android/app/gen/build/buf/validate/Ignore.java` (mentions `strings`)
- `android/app/gen/build/buf/validate/Rule.java` (mentions `strings`)
- `android/app/gen/build/buf/validate/RuleOrBuilder.java` (mentions `strings`)

## Brain

- `/Users/nacx/src/dayplan/.factory/project.md`
- `/Users/nacx/src/dayplan/.factory/architecture.md`
- `/Users/nacx/src/dayplan/.factory/conventions.md`
- `/Users/nacx/src/dayplan/.factory/abstractions.md`
- `/Users/nacx/src/dayplan/.factory/learnings.md`
- `/Users/nacx/src/dayplan/.factory/decisions/`

## Learnings that apply to review

## Bridge watchers drain after the call; don't clear an effect's key inside it; trace each listed log event 
- **Build:** a watcher around a bridge call (`withdrawDuring` around `SyncNow`) keeps draining after the call returns, counting quiet from the call's end: the bridge delivers stream messages asynchronously. Clearing a `LaunchedEffect`'s key inside it cancels the effect mid-work: call the "done" callback in `finally` after the suspending work.
- **Design:** a bounded consumer of a stream that consumes on send (`WatchReminders`) never stops on another stream's signal alone (the next instant arrives first): margin plus quiet drain. Feature packages meet only through `core/` seams; a value written to storage is never computed by a Kotlin mirror.
- **Review/build:** the Observability list is traced to lines whose text names each event; a generic downstream line doesn't count.
- Why: android-alarms design critique ARCH-1/ARCH-2/ARCH-3 (r1) and r2 ARCH-1/ARCH-2; ReminderSyncTest ac9 (sync-job withdraw missed the change); RevealTest (reveal never scrolled); review r1 SPEC-1 (boot re-arm had no own line).
- Applies to: design, build, review
- Source: features/android-alarms (2026-12-21)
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

- ui: frontend UI files: ui/src/App.svelte, ui/src/lib/components/CalendarGrid.svelte, ui/src/lib/components/FilterStrip.svelte, ui/src/lib/components/PriorityCounter.svelte …
- ux: a user-facing surface (CLI or UI): ui/src/App.svelte, ui/src/lib/components/CalendarGrid.svelte, ui/src/lib/components/FilterStrip.svelte, ui/src/lib/components/PriorityCounter.svelte …
