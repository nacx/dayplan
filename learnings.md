# Learnings (project)

Promoted from feature learnings inboxes. Newest first. Each entry: the rule, why, and the source feature.

<!-- format:
## <short rule>
- Why: <what went wrong / right>
- Applies to: <phase(s): spec|design|plan|build|review>
- Source: features/<slug> (<YYYY-MM-DD>)
-->

## Leave diffs settle before render; scopes, not resets; one choke point <!-- confirmed: unified-filters learn 2026-12-24 -->
- **Design/build:** a grace derived by diffing state (rows that stop matching a filter, by any route) settles before the DOM update: mac in the view's `$effect.pre`, declared above the rows, with a pending baseline in the predicate so the first render keeps the row's node; Android as `onEach` before `stateIn` (a `viewModelScope` collector pins the `WhileSubscribed` WatchDay stream forever; an in-combine write feeds back into its own inputs). The baseline is keyed by a scope holding every input whose change isn't a "leave" (mode, day/period, the selection), never an imperative reset racing a conflated flow; keep no baseline while the filter is off. A centralised diff still needs each view's own `onhide` (moving the selection only if the row still doesn't show). "Forget on navigation" lives in the one place a scope change is seen, not in each route (Android sets `shownDay` from ~6 routes; two missed it).
- Why: unified-filters design critique r1 ARCH-1/2/3, r2 ARCH-1/2/3/7; review r1 PRAC-1/PRAC-2.
- Applies to: design, build, review
- Source: features/unified-filters (2026-12-24)

## Kotlin presentation rules read the predicted DayTask; specs name the phone's undo <!-- confirmed: unified-filters learn 2026-12-24 -->
- **Spec/design:** a Kotlin filter or count over a view runs on the predicted `DayTask`s (with `blocked_by_prerequisite`), never on `RowUi` (already show-completed-filtered, lazily cached, missing collapsed subtasks); new `rows()` parameters are appended after the existing ones (positional callers, tests). The phone has no undo for a status or priority change (only for delete): a spec's "undo" on Android says it means setting the value back. A rule written in TS and Kotlin is pinned by one shared fixture (`filters.json`, like `drops.json`).
- Why: unified-filters design critique r1 ARCH-4/ARCH-8; the test writer flagged AC-10's Android undo.
- Applies to: spec, design
- Source: features/unified-filters (2026-12-24)

## Review hygiene: ranges after a merge, failing regression tests, every occurrence <!-- confirmed: unified-filters learn 2026-12-24 -->
- **Review:** after merging the target into the branch, the review range starts at the new merge base (set `state.md` `base` to it), or the round reviews the merged branch too (114 files instead of 59). A regression test for a fix is checked to fail with the fix removed (a later call reset the same state, so the new test passed either way). A wording fix in comments greps every occurrence, not only the cited ones.
- Why: unified-filters review r1 restart; r2 TEST-1 and CONS-1.
- Applies to: review, build
- Source: features/unified-filters (2026-12-24)

## Bridge watchers drain after the call; don't clear an effect's key inside it; trace each listed log event <!-- confirmed: android-alarms learn 2026-12-21 (branch: android-alarms → mobile) -->
- **Build:** a watcher around a bridge call (`withdrawDuring` around `SyncNow`) keeps draining after the call returns, counting quiet from the call's end: the bridge delivers stream messages asynchronously. Clearing a `LaunchedEffect`'s key inside it cancels the effect mid-work: call the "done" callback in `finally` after the suspending work.
- **Design:** a bounded consumer of a stream that consumes on send (`WatchReminders`) never stops on another stream's signal alone (the next instant arrives first): margin plus quiet drain. Feature packages meet only through `core/` seams; a value written to storage is never computed by a Kotlin mirror.
- **Review/build:** the Observability list is traced to lines whose text names each event; a generic downstream line doesn't count.
- Why: android-alarms design critique ARCH-1/ARCH-2/ARCH-3 (r1) and r2 ARCH-1/ARCH-2; ReminderSyncTest ac9 (sync-job withdraw missed the change); RevealTest (reveal never scrolled); review r1 SPEC-1 (boot re-arm had no own line).
- Applies to: design, build, review
- Source: features/android-alarms (2026-12-21)

## A composition root's Close gates every entry point; real launches catch what tests don't <!-- confirmed: android-skeleton learn 2026-12-20 (branch: android-skeleton → mobile) -->
- `Close` on a composition root (the bridge) gates and waits for **every** exported entry point, lifecycle methods with their own contexts included (`SyncOnce`, `StartSync`), not only the transport; work that outlives a request derives from one root context `Close` cancels. A UI feature on Android is launched on the AVD (installed APK, light and dark) before its slice is done: unit tests with fakes didn't catch connect-kotlin's main-thread reflection, StrictMode did. `test/acceptance/mac-hub-pairing` `TestAC28_AddressOrder` can fail under a full parallel `make test`; re-run it alone before treating it as a regression.
- Why: android-skeleton design critique ARCH-4 (SyncOnce/StartSync outside the gate); slice 5's first real launch died on a StrictMode DiskReadViolation; slice 0's `make test` saw the AC28 flake (3/3 alone).
- Applies to: design, build, review
- Source: features/android-skeleton (2026-12-20)

## Fakes model the real environment; each OS adapter meets the real thing once <!-- confirmed: mac-hub-pairing learn 2026-12-19 (branch: mac-hub-pairing → mobile) -->
- An acceptance or e2e fake must model what every real machine has (a Bonjour host name, a real responder's timing), and each OS-facing adapter gets at least one test against the real dependency, called exactly as its real caller calls it (same deadline, same options). Links and QR codes carry the issuer's port for any address without one, never leaving it to the reader's default.
- Why: mac-hub-pairing r1 blocking PRAC-1 — the fake mDNS bus hid that `Discover` returned nothing under the sync client's 3 s deadline (the darwin test called it with `context.Background()`); the e2e network had no host name and exposed an addressless link failing INVALID_ARGUMENT; r1 blocking PRAC-2 — a port-less manual address reached joiners as 7443.
- Applies to: design, build, review
- Source: features/mac-hub-pairing (2026-12-19)

## Undo ACs use what a step really holds, and stay valid after a merge <!-- confirmed: device-undo learn 2026-12-19 (branch: device-undo → mobile) -->
- An AC that names undo steps uses the step contents from the code: `Nest` holds only the nested task, a completion cascade holds the parent and its subtasks, a link step holds only the pair, a reminder step only the reminder. An AC that undoes a kept step after a remote merge checks that the undo is still valid in the merged state: steps hold whole values, so the old parent/day is re-applied and command validation can refuse it; of two conflicting nestings the **newer** is the one ignored (apply-remote AC-19).
- Why: device-undo's AC-4 assumed a nest step held the parent too, and AC-7's nesting scenario neither normalized the task nor undid cleanly (FAILED_PRECONDITION); both were amended at build after the test writer and slice 1 hit them.
- Applies to: spec, design
- Source: features/device-undo (2026-12-19)

## Clamp ACs reach the clamp; mutation notes name each guard <!-- confirmed: sync-service learn 2026-12-19 (branch: sync-service → mobile) -->
- An AC that tests a page-size clamp names a page sequence that actually reaches it (with 1200 records, page 500 then 5000 never hits the 1000 clamp: pull 5000 from 0). A mutation check recorded in `checks.md` or the notes names each guard removed separately ("fails without cap A; fails without cap B"), so a redundant guard isn't recorded as tested.
- Why: sync-service AC-6 was amended at build after the test writer found the clamp unreachable; round 2 TEST-1 found the Pair wire cap untested on its own although the notes said "fails without either cap".
- Applies to: spec, build, review
- Source: features/sync-service (2026-12-19)

## Vitest fake cores: catch up before a later event; order races with deferreds <!-- confirmed: device-undo learn 2026-12-19 (branch: device-undo → mobile) -->
- The fake cores in `ui/src/lib/stores/tasks.test.ts` never stream this client's own commands, while the store's revision advances only on stream events: a test that pushes a later event (sync or another client) first pushes a catch-up event (the core's state at its revision), or the revision jump discards confirmed answers. To test a race between an answer and an event, compute the answer before the event and deliver it after (deferreds in the handler), use `setCollapsed` (never in the undo mirror, same serial queue) as a marker that the queue drained, and check the test fails with the fix disabled.
- Why: device-undo's first AC-12 tests passed for the wrong reason (discarded answers), and the in-flight redo test passed without its fix until the ordering and marker were added; it then also showed the design's guard couldn't work.
- Applies to: build, review
- Source: features/device-undo (2026-12-19)

## A stream message queued behind a pass is stale; one loop, one backoff <!-- confirmed: sync-client learn 2026-12-19 (branch: sync-client → mobile) -->
- A message from a stream (Watch heads) read after a synchronous pass finished may predate it: never derive a destructive action (a cursor reset) from it; use the synchronous call's own answer (Push's head). A loop that runs passes and keeps a stream uses **one** backoff: a dropped stream schedules a pass, and the stream reopens only after a pass succeeds.
- Why: sync-client AC-12 counted skipped records twice (a stale head reset the cursor) and AC-19 saw shrinking retry gaps (pass and Watch backoffs interleaved), both after the slices were "green" on unit tests.
- Applies to: design, build
- Source: features/sync-client (2026-12-19)

## Observability lines are traced like ACs; contracts checked in a scratch worktree <!-- confirmed: sync-client learn 2026-12-19 (branch: sync-client → mobile) -->
- Every log line a spec's Observability section lists (start/stop, first error, **recovery**, **stopped**) is traced to a logger call in build and review, like an AC: no acceptance test exercises them. When build slices land while the test writer works, "compile and fail against the contracts" is checked in a scratch `git worktree add --detach <contracts-sha>` with the test folder copied in, and the branch-head run shows which ACs are already green.
- Why: sync-client r1 SPEC-2 (major): "sync recovered" and "sync stopped" were missing; the test writer's run overlapped slices 1–5a.
- When the test writer and the lean implementer share one worktree, both commit by explicit pathspec only (never `git add -A`, never `make license`/`format` over the other's uncommitted files without checking `git status`), and the implementer **runs** every test the writer has added before its slice is done (compiling isn't enough). <!-- confirmed: android-today learn 2026-12-20 (branch: android-today → mobile) -->
- Why (android-today): the implementer's `make license` touched the writer's in-progress file, a header pattern copied from a slice-0 file broke compilation, and two non-void JUnit tests surfaced only when run.
- Applies to: spec, build, review
- Source: features/sync-client (2026-12-19)

## Replicated merge rules are deterministic, closed, and never defeat a command's own write <!-- confirmed: apply-remote learn 2026-12-19 (branch: apply-remote → mobile) -->
- A clamp or bound in a replicated merge is a pure function of the write (every replica decides alike) or applies only to the local clock; clamping a stored stamp to the receiver's own `now` diverges replicas. One validity predicate covers received **and** issued values, with a round-trip test (the value issued above the highest accepted one passes the peers' check, or the write is refused). Then list every path that writes registers the user didn't target (override flushes, generation, follow-up writes): a refusal or a normalization reaches each of them. Normalization overrides must never make a command's accepted write ineffective (a greedy-by-stamp rule judges the newest write last).
- Why: apply-remote's spec found sync-store's `HLC.Receive` clamp diverging replicas; design critique ARCH-1 found an override out-ranking the user's own nesting; review took 3 rounds on the stamp bound (r1 int64 wrap, r2 the bound itself, r3 the flush reaching a frozen register).
- Applies to: spec, design, review
- Source: features/apply-remote (2026-12-19)

## Sync specs: link registers are pairs; test budgets name -race <!-- confirmed: apply-remote learn 2026-12-19 (branch: apply-remote → mobile) -->
- A link's register is its unordered pair (direction in the value), so a two-task "A blocks B / B blocks A" conflict converges on the newer link and never forms a cycle: cycle ACs need three or more tasks, on one device too (a pair holds one link: linking B→A when A→B exists replaces it; android-details AC-12 was amended at build). A property-test budget ("N histories in ~10 s") says whether it assumes the race detector: `make test` runs `-race`, about 20× slower here (12 histories fit, not hundreds).
- Why: apply-remote AC-21's two-task case was untestable and amended at build; AC-27's "a few hundred" became 12 (review r1 TEST-1, deferred).
- Applies to: spec, plan
- Source: features/apply-remote (2026-12-19)


## A revive lists every check that treats brought-back rows specially <!-- confirmed: occurrence-ids learn 2026-12-19 -->
- When a design brings a soft-deleted row back under the same ID, list every invariant check that treats "brought back" rows specially (`checkCycles` re-checks a revived task's stored links, `checkTree`, reminders kept for deleted tasks) and decide for each whether the revive may fail the command or resurrect hidden state. Links and reminders kept for undo come back with the row.
- Why: occurrence-ids revived a deleted successor; review r1 PRAC-1 found its stored Blocks links (added by another client) can close a cycle and fail the completion, which the spec said always succeeds. Deferred to feature 3.
- Applies to: design, review
- Source: features/occurrence-ids (2026-12-19)

## "Nothing recorded" asserts first prove the fixture was recorded; store rollback via a trigger <!-- confirmed: sync-store learn 2026-12-19 -->
- An assertion that something stays empty (a no-op write records nothing, a rejected write leaves no trace) first asserts the fixture's own changes *were* recorded; otherwise it passes against a stub that records nothing. To prove a store transaction rolls back everything it wrote, fail its **last** statement with a test-only SQLite `BEFORE UPDATE … RAISE(ABORT)` trigger (check the statement is a real UPDATE: `INSERT OR REPLACE` doesn't fire UPDATE triggers), then assert rows and in-memory state are unchanged.
- Why: sync-store's AC-4 and AC-18 acceptance tests passed against the slice-0 stub until the test writer added the guard; review r1 TEST-1 found the store failure test only failed before anything was recorded.
- Applies to: build, review
- Source: features/sync-store (2026-12-19)

## A build deviation from a mechanism an ADR states updates the ADR in the same slice <!-- confirmed: sync-store learn 2026-12-19 -->
- When a slice deviates from the design in a way that changes what a committed ADR (or the design text it came from) says happens, the same slice rewrites those ADR sentences, not only `docs/architecture.md` and `implementation-notes.md`.
- Why: sync-store slice 3 replaced the in-memory mutation fold with before/after reads; architecture.md and the notes were updated, ADR 0032 wasn't, and review r1 raised it (ARCH-1).
- Applies to: build, review
- Source: features/sync-store (2026-12-19)

## Negative tests reach the mechanism; e2e locators and clicks measure what settles <!-- confirmed: list-inline-add learn 2026-12-15 -->
- When something can be hidden for two separate reasons (a prop that turns it off, a measured fit), each reason gets its own negative test. A test that relies on a layout condition ("the area is shorter than the hint") measures and asserts it first, and a mutation run (remove the mechanism, the test must fail) shows it reaches it.
- e2e pitfalls for the test writer: Playwright `filter({ has })` is queried inside each match, so its inner locator is rooted at the page, never at the outer scope (it never matches otherwise); a click point is measured after `settled(page)` when a day change slides the page in; in the week, a click on an unfocused column focuses and widens it, so pixel-alignment checks focus the column first.
- Why: list-inline-add's only major review finding was a "too short" case covered only through the "+N more" prop (r1 TEST-1); the build fixed three acceptance-test bugs (a scope-rooted `has`, a click measured mid-slide, the week column widening on click).
- Applies to: design, build, review
- Source: features/list-inline-add (2026-12-15)

## A scratch checkout for e2e comparisons gets its own npm ci <!-- confirmed: shortcut-help learn 2026-12-12 -->
- To compare e2e runs against an earlier commit (or main) in a scratch `git worktree`, run `make test-e2e` there with its own dependencies; never symlink `ui/node_modules` or `test/e2e/node_modules` from the feature worktree. `make test-e2e` runs `npm ci`, which follows the link and empties the real worktree's folders (restore with `make ui-deps e2e-deps`). Remove the scratch worktree with `git worktree remove --force` when done.
- Why: shortcut-help's test writer emptied the feature worktree's node_modules this way; the build's later base comparison (main vs feature, perf and layout specs) used a plain scratch worktree and worked.
- Applies to: build, review
- Source: features/shortcut-help (2026-12-12)

## A rule change greps every test layer and every doc of the rule <!-- confirmed: blocker-reason learn 2026-12-06 -->
- When a design changes an existing rule (a transition such as "reopen goes to To do") or appends an enum value, its "tests that change on purpose" list comes from a grep of **every** layer for the old rule: earlier features' `test/acceptance/` assertions, unit tests of every key path through it (cycle, toggleDone, store and subtask helpers), and `test/e2e` paths (click-click-click, `x` after start), plus "outside the enum" literals (`Phase(N)`/`Priority(N)`). It lists the Go `core.Planner` port doc comments beside the proto doc rewrites. Unit-test helpers that "predict as the store does" call the `phase.ts` mirrors instead of hand-copying rules.
- Why: blocker-reason's design listed only its own e2e/unit changes; slice 1 stopped on a deviation for 3 acceptance tests of task-statuses/today-list, slice 3 hit 2 e2e specs and a unit cycle test, slice 0 hit `Phase(7)`, and review r1 found the Planner port docs stale (ARCH-1).
- Applies to: design, plan
- Source: features/blocker-reason (2026-12-06)

## One e2e trigger per view call site, and required callback props <!-- confirmed: priority-filter learn 2026-12-06 -->
- When the views wire a behaviour at separate call sites (TaskList `add`/`submitBelow`, CalendarGrid `add`/`submitLine`, a CommandBar callback passed by each view), the e2e map covers at least one trigger per view's call site, not one trigger overall. A callback prop that every caller must pass for a spec'd behaviour is required (`onclear: () => void`), never `cb?.()`, which turns a missing wiring into a silent no-op.
- Why: priority-filter's only major review findings in both rounds were this gap: the grid add paths in r1 (AC-12) and the grid's bar Esc in r2 (AC-13).
- Applies to: design, build, review
- Source: features/priority-filter (2026-12-06)

## A grace that keeps matches starts only for rows that matched <!-- confirmed: priority-filter learn 2026-12-06 -->
- When a filter can show a row as tree "context" (a parent kept only for its matching subtasks), a grace period that keeps a changed row visible as a match starts only for rows shown as a match before the change. Otherwise the grace promotes a context parent to a full match, and its non-matching subtasks flash in. Each grace's `onhide` decides visibility by recomputing the rows with only its own `keep` minus the id (or an explicit predicate), never from the rendered rows: `onhide` runs while the id is still in `leaving`, and two graces can hold the same id.
- Why: caught as blocking in priority-filter design r2 (ARCH-1), and an `onhide` that read the rendered rows was a design r1 finding (ARCH-3).
- Applies to: design, build
- Source: features/priority-filter (2026-12-06)

## Design prototypes are checked at app scale before the user sees them <!-- confirmed: link-ui learn 2026-12-06 -->
- Screenshot the prototype headless (Chrome is installed) at app scale and compare glyph sizes with the app before publishing. Resets use zero specificity (`:where(.row) :where(button) { all: unset }`) so the prototype's cascade behaves like Svelte's scoped CSS.
- Why: link-ui's v1 prototype had a reset that beat `.glyph`, so the icons rendered at SVG default size and the user couldn't review it.
- Applies to: design
- Source: features/link-ui (2026-12-06)

## Verify what a design leans on: named tests and in-flight branches <!-- confirmed: link-ui learn 2026-12-06 -->
- When a design or note says an existing test guards behaviour being moved or removed, grep for that test first. Before taking a "Do NOT imitate" duty or adding a cross-view recipe, check the in-flight branches the brain names (`branch: …`) and reuse or reconcile with their version.
- Why: link-ui removed a row guard on the strength of a notes-glyph blank-title test that didn't exist (r1 TEST-1); reminders had already done the same duty in another spelling, and task-statuses solved the trigger-toggle race differently (r1 ARCH-1/2).
- Applies to: design, review
- Source: features/link-ui (2026-12-06)

## ACs about "while a popover is open" name triggers a user can perform <!-- confirmed: link-ui learn 2026-12-06 -->
- While a popover is open its filter has the focus and keeps j/k/arrows, and no view moves the selection when another client deletes the selected task. ACs for what happens while a popover is open name real triggers (its task goes away, the period changes, a press elsewhere), not "the selection moves".
- Why: link-ui AC-15 was untestable as designed (j/→) and its first test assumed a reselect the app never does; it was rewritten mid-build.
- Applies to: spec
- Source: features/link-ui (2026-12-06)

## A core gate on structure lists every TS mirror and guards every UI entry point <!-- confirmed: recurring-tasks learn 2026-12-06 -->
- A core rule that rejects a structural change (nest, move, set) lists every TS mirror of that gate (`mayNest`, `canDrop`, `cascade`, the store's `#expected`) in the design's reuse and compliance rows, and the same slice guards every UI entry point (Tab, drag make-child, store prediction), even when the Go rule lives in a new function (`checkSeries` beside `checkParent`).
- A guard meant only for a row coming back (undo of a stop, redo of a first set) keys on "id seen before", not "not active now", or brand-new rows take the slow path too.
- Why: recurring-tasks r1 ARCH-1/PRAC-1 (major): the UI still offered Tab and drag-under on a repeating task, which the core then rejected; r3 ARCH-1/PRAC-1: `checkMembers` scanned on every first SetRecurrence because it keyed on "not active".
- Applies to: design, plan
- Source: features/recurring-tasks (2026-12-06)

## Designs say what a popover does with every key, and name tokens for small text <!-- confirmed: task-statuses learn 2026-12-06 -->
- A design for a popover whose focus isn't on a text field states that every key except Esc stops at the popover (see conventions "Popover keys"), not just the keys it handles. A design that asks for small or muted text names an existing token (`--text-2xs`, `--text-xs`; added by recurring-tasks), or adds one: conventions forbid raw font-size literals.
- Why: task-statuses' design listed only the menu's keys, so `x`/⌘⌫ reached the task behind it (r1's only blocking finding); its "muted mono" number had no token, so the build fell back to `--text-sm`.
- Applies to: design
- Source: features/task-statuses (2026-12-06)

## @perf e2e specs flake under load: re-run before calling a regression <!-- confirmed: task-statuses learn 2026-12-06 -->
- The frame-budget specs (`reorder-perf`, `swipe-perf`) can fail in a full `make test-e2e` on a busy machine (several worktrees building at once) and pass alone. Re-run the failing spec alone, and on the previous slice's UI if it still fails, before treating it as a regression; report the rerun in the slice report and checks. Compare `reorder-perf` against main before treating it as a regression: main itself fails it about 2 runs in 3 at load average 5–8 (parallel worktree sessions). <!-- confirmed: recurring-tasks learn 2026-12-06 -->
- Why: task-statuses slices 3, 5 and r1 each saw one or more perf failures (33 ms vs 32.3 ms) that reproduced on the pre-slice UI and passed alone; recurring-tasks' full toolchain (2026-12-06) saw the same spec fail on main ca09ddf.
- Applies to: build, review
- Source: features/task-statuses (2026-12-06)

## Numbers across parallel work: check what siblings plan, not only what they committed <!-- confirmed: reminders learn 2026-12-06 -->
- Migrations, ADRs and proto field numbers: besides the highest number on main and every branch/worktree, grep sibling features' `plan.md`/`design.md` for numbers they intend to take. On a collision the later merger renumbers, never below a number already merged: `migrate` skips any version ≤ `user_version`, so a gap or duplicate silently skips a migration on databases that ran the higher one. Designs adding a `Task` field say "next free field number at build time" (see project.md, conventions API).
- Why: reminders took migration 0004 while recurring-tasks and scheduling both planned `0004_*` in design text only; at the main merge `Task.remind_at = 16` collided with subtasks' `collapsed = 16`.
- Applies to: design, plan, build
- Source: features/reminders (2026-12-06)

## Reuse analysis checks the twin mechanism in the other language <!-- confirmed: reminders learn 2026-12-06 -->
- When a design extracts a helper in one language to avoid a second copy, it checks whether the same mechanism has a twin in the other language that needs the same extraction.
- Why: reminders extracted Go `waitFor` for the day watcher and the scheduler, but copied TS `Today` into `Minute`; review r1 ARCH-1/CONS-2 (major) made it `Ticker` with `Today`/`Minute` instances.
- Applies to: design, review
- Source: features/reminders (2026-12-06)

## Build discipline: lint last, sync before the docs slice <!-- confirmed: reminders learn 2026-12-06 -->
- Run `make lint` after the last edit, right before committing, not only `make test` (svelte-check type errors in test files fail only lint). Sync the branch with main before the docs slice, or record the expected doc conflicts (ADR status lines, `docs/architecture.md` paragraphs, design.md key tables) and the intended combined text in implementation-notes for the merger.
- Long make targets (`make test`, `make build`, `make test-e2e`, ~3 min or more): write output to a scratch log and wait for the background job's notification, or run in the foreground with a long timeout; never re-run a job that is still going, nor report "waiting" after it has ended. <!-- confirmed: recurring-tasks learn 2026-12-06 -->
- Why: reminders slice 8 committed a svelte-check error (`view.step(3)` vs `-1 | 1`) and left `make lint` red; the docs slice, written behind main, conflicted with main's own doc changes at the merge.
- Applies to: build
- Source: features/reminders (2026-12-06)

## Specs pin error codes, both homes of an affordance, and durations <!-- confirmed: subtasks learn 2026-12-06 -->
- State error codes with the code split (NOT_FOUND only for the resource acted on; a referenced task that's missing is FAILED_PRECONDITION). When an affordance can live in two places (the new-task line below a row vs the command bar when Enter was on the last row), say what happens in each. Reduced-motion substitutes get a duration ("one frame" can't be seen).
- Why: subtasks AC-4 was amended at the design gate; Tab in the bar was decided mid-build (slice 9); the nudge's reduced-motion ring was stretched to 220 ms.
- Applies to: spec
- Source: features/subtasks (2026-12-06)

## Designs name every ADR they refine and say how cascade rules compose <!-- confirmed: subtasks learn 2026-12-06 -->
- A proposed ADR names every ADR whose stated rules it changes (subtasks refined 0017's "rewrites one row", not only 0013). Cascade rules that can trigger each other say how they compose (a "caused by" guard: a parent reopened by its subtask doesn't reopen its other flagged subtasks). Sketches of changed functions start from the current signature. Drag mockups separate the static native drag image from the live in-list indicators (a DOM ghost label can't be built on a native drag).
- Why: the design critique caught the missing 0017 refinement; slice 3 had to invent the cascade guard; slice 10 met a `-1 | 1` vs `"up" | "down"` mismatch; slice 11 dropped the mockup's live target label.
- Applies to: design
- Source: features/subtasks (2026-12-06)

## Measure DOM-heavy renders inside the app, under load, with element counts <!-- confirmed: markdown-notes learn 2026-12-05 -->
- Perf research for a renderer measures attach + style + layout of the real node count inside the app under typical machine load, not only parse + DOM in isolation. Report the element count. `content-visibility: auto` on top-level blocks is the standard fix, but it adds layout and paint containment: check absolutely positioned children outside the box (clipped) and margins that used to collapse through it.
- Why: markdown-notes' pre-design "35 ms at 100k" became 54–58 ms in the app (8.8k elements; style ~18 ms + layout ~24 ms, nearly all intrinsic), so AC-20 failed until slice 5 added `content-visibility` (35–38 ms) and had to fix clipped task ticks.
- Applies to: design, build
- Source: features/markdown-notes (2026-12-05)

## Tune gesture and motion feel with the user on real hardware, in the prototype <!-- confirmed: swipe-navigation learn 2026-12-05 -->
- When a feature's feel depends on input timing (gesture thresholds, pauses, momentum), the design prototype exposes those values as live controls, and the user tunes them on their real device before the design gate. The tuned values become settled decisions and named constants.
- Adding motion to an existing interaction path (keys and buttons sliding like a swipe) is a design-level change: the design lists every existing e2e helper whose locators can match the brief duplicate DOM, and scopes them to the live page.
- Why: swipe-navigation prototype v2's re-arm heuristic passed every synthetic simulation, yet moved several pages per swipe on the user's trackpad. A 30 ms pause, tuned live in v3, was right. AC-17's slide would have broken the calendar specs' bare `[data-day]` locators.
- Applies to: design
- Source: features/swipe-navigation (2026-12-05)

## Size layouts and perf budgets from measurements, not guesses <!-- confirmed: calendar-views learn 2026-12-02 -->
- Designs derive window and layout sizes from components measured in the real app (window screencapture, pixel pitch ÷ backing scale); the common MacBook visible area is ~1728×994 pt. Perf budgets "with N tasks" account for carry-over: unfinished earlier tasks all land in today's list/cell, so the hot path is the worst single list (~500 rows of 1,000), not the cell count. Size the fallback against that. Budget the **step** path as well as the mount path: a mounted view stepping onto the worst list has to be capped too. `Reveal` capped only mounts, which hid a 57–64 ms ← onto a busy today on main until swipe-navigation's perf spec. <!-- swipe-navigation 2026-12-05 -->
- Why: calendar-views' month estimate (820–940 pt) was ~110 pt short per grid and forced a mid-slice deviation; AC-6's designed fallback (virtualise month cells) targeted the wrong view.
- Applies to: design, plan
- Source: features/calendar-views (2026-12-02)

## Spec precision: fixed clock, rollout lines, mid-build ACs <!-- confirmed: calendar-views learn 2026-12-02 -->
- ACs about the current week account for the fixed e2e NOW (Tuesday 2026-12-01, so Monday's unfinished tasks carry into Tuesday). Rollout and observability bullets are requirements too: the spec reviewer traces them like ACs. An AC added mid-build gets its acceptance README row and `// AC-n:` comments in the same slice.
- Why: calendar-views AC-14 wasn't testable as written; the footer-hints rollout line was missed until review; AC-28 had no README row in r1.
- Applies to: spec, build, review
- Source: features/calendar-views (2026-12-02)

## Plan derived-on-read state by the RPCs that read it <!-- confirmed: dependencies learn 2026-12-02 -->
- When derived state (e.g. relations/blocked) is split across slices, check which ACs read it through which RPCs: if an AC reads it via Undo/Redo, the mapping must land in that slice. Expect protovalidate rules in the contracts slice to turn pure INVALID_ARGUMENT ACs green early, and give contract stubs `_` params (revive flags unused named ones).
- Why: dependencies slice 2 had to pull the live rule and Undo/Redo relations forward (AC-2/10/15 went green a slice early); AC-4 passed from slice 0.
- Applies to: plan, build
- Source: features/dependencies (2026-12-02)

## Designs state the edge results of UI queries and adapter-only rules <!-- confirmed: dependencies learn 2026-12-02 -->
- For every latest-wins UI query, the design says what a superseded or failed call resolves to (dependencies: `null` = keep the current list). Every adapter-only contract rule (e.g. "candidate notes are empty") gets an AC or a named acceptance test, since ADR 0010 allows no adapter unit tests. New ARIA names are checked against existing e2e locators.
- Why: the build had to choose the superseded result itself; blank candidate notes were left untested; a listbox named "Tasks to link" broke unrelated specs.
- Applies to: design
- Source: features/dependencies (2026-12-02)

## Specs read keys from the code <!-- confirmed: dependencies learn 2026-12-02 -->
- The current key table lives in `TaskList.svelte` (and App.svelte), not in older specs: today-list's table is stale (Space now cycles status; Shift+Enter expands).
- Why: the dependencies spec said Space expands a row; caught in design.
- Applies to: spec
- Source: features/dependencies (2026-12-02)

## Real-app interaction checks are a human step <!-- confirmed -->
- Agents can't drive the mouse in the real Wails app (synthetic events are dropped without macOS Accessibility trust). Plans mark real-app drag/click checks as a human step, and the review gate asks for them explicitly instead of leaving them as a footnote.
- Why: drag-reorder slice 4 built and launched the app but could not drag a row; the check stayed open through review.
- Applies to: plan, build, review
- Source: features/drag-reorder (2026-12-02)

## Re-read the brain at the build/review boundary <!-- confirmed -->
- Parallel features promote conventions mid-flight. Before review, re-read conventions.md for rules newer than this feature's design (e.g. "the next feature extracts X"), and have the design's reuse analysis list any pending extraction duty in the area it touches.
- Why: dock-badge's "shared acceptance helpers" rule landed after drag-reorder's design; the feature added a third copy, which became a blocking review finding.
- Applies to: design, review
- Source: features/drag-reorder (2026-12-02)

## Verifying shell (Wails) features from an agent <!-- confirmed -->
- Agents verify the worktree's own bundle, not `~/Applications/dayplan.app`: concurrent feature worktrees share that install path, and another session's `make install` replaced it mid-check. Launch with `open -n -a <worktree>/bin/dayplan.app --env DAYPLAN_DB=<scratch copy> --env DAYPLAN_LOG=<scratch>`, quit by path (`osascript -e 'tell application "<path>" to quit'`) or by PID, never by name (`quit app "Dayplan"` can quit the user's installed app; notes-icon-opens 2026-12-05). Read the Dock badge with `lsappinfo info -long <ASN>` (`-only StatusLabel` prints `[ NULL ]`). Window close/Cmd+W, Dock clicks and keyboard Cmd+Q can't be automated (no Accessibility permission, no TCP API port): plans mark them human-only from the start, and the human still runs them on the installed app before done.
- Real-app recipe: seed a scratch DB with the e2e server (`TMPDIR=<scratch> go run ./test/e2e/server -addr 127.0.0.1:<port>`, `/__e2e/reset`, AddTask over HTTP, then `sqlite3 <db> ".backup <scratch>/dayplan.db"`), launch `bin/Dayplan.app/Contents/MacOS/dayplan` with `DAYPLAN_DB`/`DAYPLAN_LOG`. Keys need the app frontmost: activate it by pid and check the frontmost pid in the same osascript before each short batch (the user may be active). It opens with focus in the command bar, so keys are text until Esc/↓. Wails v3: `Screen.WorkArea` and `Window.Position`/`SetPosition` use global logical points (Y down); `SetSize` keeps the bottom-left corner, so size before position. <!-- calendar-views 2026-12-02 -->
- `screencapture` captures the whole screen, including the user's unrelated private windows: capture only the app window (`-l <windowid>`) or delete the file at once, and never publish it. <!-- priority-phase 2026-12-02 -->
- Wails shell recipe <!-- confirmed: reminders learn 2026-12-06 -->: wrap optional Wails services (notifications): a service whose `ServiceStartup` fails aborts `app.Run`, and on macOS notifications fail without a bundle id (a raw binary), after which every other call throws, so the wrapper logs the failure and gates **every later call** on "started" (`optionalNotifications` in `main.go`). Services start synchronously before the run loop, so slow startup work delays the window. The running bundle id is `mac.GetBundleID()` (`wails/v3/pkg/mac`; dev and prod share one binary). A launch by a notification click carries no `--env`: for real-app checks `launchctl setenv DAYPLAN_DB <scratch>` / `DAYPLAN_LOG` (then `unsetenv`) so every LaunchServices launch uses the scratch DB, and use a fresh notification identity: a copy of the dev bundle with `plutil -replace CFBundleIdentifier` + a distinct `CFBundleName`, ad-hoc re-signed (fresh first-prompt and Alerts default). The app logger is Info level (`DAYPLAN_DEBUG` only adds API timing), so a plan's "verify the Debug log line" can't be checked on a normal build, and events the shell handles silently (`shell:ready`) are only confirmed indirectly; plans say so.
- When the user's installed `~/Applications/Dayplan.app` is running, activating the worktree process by pid brings the installed app forward (same bundle id), so agent key checks hit the wrong app. Use a bundle copy with a distinct `CFBundleIdentifier`, or hand the key checks to the human; never quit the user's app. <!-- confirmed: task-statuses learn 2026-12-06 --> Plans expect the real-app keyboard check to fall back to the human whenever the user's installed Dayplan is frontmost (it keeps or retakes focus, and the frontmost guard rightly refuses to type; recurring-tasks slice 7). <!-- confirmed: recurring-tasks learn 2026-12-06 -->
- Recipe additions (recurring-tasks slice 9) <!-- confirmed: recurring-tasks learn 2026-12-06 -->: the window id for `screencapture -l` comes from a ~6-line Swift script over `CGWindowListCopyWindowInfo` filtered by owner pid and layer 0 (`swift wid.swift <pid>`); an AppleScript that takes the pid and key names and returns "ABORT" unless that pid is frontmost makes the per-batch frontmost guard one call. Seed with `/__e2e/reset?now=<today>` plus Connect-JSON AddTask (`curl -H 'Content-Type: application/json' -d '{…}' http://127.0.0.1:<port>/dayplan.v1.PlannerService/AddTask`).
- Why: dock-badge slice 3 lost its installed-app check to another worktree's install, and close/reopen checks had to be handed back late.
- Applies to: plan, build
- Source: features/dock-badge (2026-12-02)

## Spec where in-place affordances put their data <!-- confirmed -->
- When the spec places a UI affordance somewhere (a new-task line below a row), it also says where the resulting data goes and stays (order, day), including edge cases (carried-over and later-day anchors, repeated inserts).
- Why: "Enter opens a line below" vs "new tasks go to the end" forced a mid-build decision and an extra slice (7b) plus a new AC.
- Applies to: spec, design
- Source: features/today-list (2026-12-01)

## Design precision: prose, diagrams and contracts must agree, and be checked <!-- confirmed -->
- Run every CEL rule through `buf lint` while designing; make the sequence diagrams and the prose describe the same reconcile/ordering rule; when a contract (e.g. `apply(step, record)`) can't express a stated behaviour (AddTask uses Insert), say where it happens; update component props in design.md when a slice deviates.
- Why: four implementer deviations in today-list (isUuid(), reconcile timing, Insert inside apply, TaskRow props) came from design text that couldn't hold literally.
- Applies to: design, build
- Also: a function returning null for two reasons the caller treats differently (no-op vs tie) must carry the distinction in its contract; table-test small view formulas against every group shape (alone in a group, another day above, own section below), not only the AC examples; an AC case the public API can't set up (no subtasks yet) names the unit test that covers it. <!-- drag-reorder 2026-12-02 -->
- Source: features/today-list (2026-12-01), features/drag-reorder (2026-12-02)

## Plan slices by real dependency <!-- confirmed -->
- Give each AC part to the slice that builds its UI or API (not just the first slice that touches the AC). A test case that exercises paths from several slices goes to the **latest** of them, and the tracker says which cases of a multi-case AC go green in which slice (swipe-navigation: AC-17's key-vs-swipe cases waited for the gesture slice; AC-12's counter-case passed before its guard slice). <!-- swipe-navigation 2026-12-05 --> list the existing tests a new core check will break; and have test-writer prompts cross-check every case the plan assigns to `test/acceptance`.
- Why: AC-13/AC-22 parts sat as fixmes for two slices; a core client check broke unlisted tests; the "used ID" acceptance case was missed and added separately.
- Applies to: plan, build
- Source: features/today-list (2026-12-01)

## Design extractions list every helper the new folder would copy <!-- confirmed -->
- When a design picks test helpers to extract into the harness, list every generic helper the new feature folder would otherwise copy (snapshot readers included), not only the ones an earlier note names.
- The design's reuse table and every build slice that adds acceptance tests list the harness helpers to reuse or promote; reviewers grep feature `_test.go` helpers against other feature folders.
- Why: priority-phase review round 1's only blocking finding was a copied snapshot reader that the extraction slice left out. It recurred as calendar-views' r1 blocking finding (`sameDay`, a move wrapper): the third feature in a row.
- Applies to: design, plan
- Source: features/priority-phase (2026-12-02)

## Contract stubs name unused parameters `_` <!-- confirmed -->
- Contract-only stub methods name their unused parameters `_` (revive `unused-parameter` fails `make lint` otherwise), and the slice that implements them renames them back. An unexported stub with no caller also needs `//nolint:unused // contract stub` (golangci `unused`), removed when wired. Plans say so in the contracts slice.
- Why: priority-phase slice 0's first lint run failed on the stubs.
- Applies to: plan, build
- Source: features/priority-phase (2026-12-02)

## Native-window ACs are human checks from the plan; run one spec by its file name <!-- confirmed: theme-switch learn 2026-12-13 -->
- The frontmost guard refuses keystrokes while the user works in another app, even for a LaunchServices-launched bundle copy with its own bundle ID, so anything only the native window shows (NSWindow appearance, backdrop, traffic lights) is planned as a human check on an isolated bundle copy (`plutil -replace CFBundleIdentifier`, scratch `DAYPLAN_DB`/`DAYPLAN_LOG`: its WebKit storage is separate too), with the launch command handed over ready to paste. Agents still verify the launch ("ui ready", no ui error) and a window-only screenshot.
- Run one feature's e2e specs with `E2E_ARGS=<slug>.spec.ts`, never a bare slug: Playwright matches positional filters against the absolute path, and the worktree dir `dayplan-<slug>` contains the slug, so a bare slug runs the whole suite (~385 tests, ~9 min).
- When an implementation note moves or renames a test file, the acceptance README's "Tested in" column changes in the same slice.
- Why: theme-switch slice 3's keyboard checks were refused twice and went to the user late; the test writer's `E2E_ARGS=theme-switch` ran 385 tests instead of 18; r1 TEST-1 was a README pointing at `theme.svelte.test.ts`, which had become `theme.test.ts`.
- Applies to: plan, build
- Source: features/theme-switch (2026-12-13)

## Holds leave the next-wake calculation; check releases against the shutdown order <!-- confirmed: device-reminders learn 2026-12-19 (branch: device-reminders → mobile) -->
- **Holds.** Scheduler state that keeps a past-due item unconsumed (a hold, a deferral) must count at the hold's deadline in the loop's next-wake calculation, never at the item's instant. Otherwise `waitFor`'s 1 ms `minWait` floor turns the hold into a busy loop that takes `mu` thousands of times. Test it with a counting clock and mutation-check it.
- **Releases.** A contract that releases waiters "on stop" is checked against `main.go`'s shutdown order. `stopNotify()` runs before `syncer.Stop()`, and the core drops watchers asynchronously, so a release on stop can consume a reminder into a channel no one reads. Release only where no attempt can follow, and let the caller's cap end the rest.
- Why: device-reminders' design critique raised ARCH-1 (blocking: a held, past-due reminder made the scheduler re-run every 1 ms for 10 s) and ARCH-2 (major: `releaseAll` on Stop could lose a reminder at shutdown).
- Applies to: design, review
- Source: features/device-reminders (2026-12-19)

## One outage is one failure streak: compare failure kinds, not messages <!-- confirmed: device-reminders learn 2026-12-19 (branch: device-reminders → mobile) -->
- A single outage fails attempts with different connection errors (refused, reset, EOF) depending on timing. A "record once per streak" rule that compares exact messages re-records on every variant, and it fails only under load: locally at load around 6, and on the CI runner. `syncclient.sameFailure` treats any two "worker unreachable" failures as one streak. Any other "same failure again" check compares the failure's class, not its text.
- Tests on a running client: the client acts at once, so a negative intermediate check ("still held") races with the release it triggers. Prove the intermediate state through ordering (a marker delivered first) instead.
- Why: sync-client `TestAC19_BackoffWhileOffline` failed 3 of 4 runs on base `0001521` under parallel load, and failed in PR #73's CI; fixed in `d00d283`. The device-reminders AC-9 "running client in a backoff" subtest failed in CI on its "held" check; fixed in `9714fc4`.
- Applies to: build, review
- Source: features/device-reminders (2026-12-19)

## Lint for Linux before pushing: CI lints with GOOS=linux -tags=purego <!-- confirmed: device-reminders PR #73 CI, 2026-12-19 -->
- Local `make lint` runs on macOS, where darwin-only files hide unused code in the `!darwin || !cgo` stubs. CI lints on Linux with `-tags=purego`, so constants used only by `_darwin.go` and named stub parameters fail there (revive `unused-parameter`, `unused`). Before pushing a change that touches darwin-only code, build golangci-lint for the host and lint for Linux: `go build -modfile=tools/go.mod -o <tmp>/golangci-lint github.com/golangci/golangci-lint/v2/cmd/golangci-lint && GOOS=linux CGO_ENABLED=0 GOFLAGS=-tags=purego <tmp>/golangci-lint run ./...` (`go tool` with GOOS=linux builds a Linux binary that can't run). Keep darwin-only constants in the `_darwin.go` file, and leave stub parameters unnamed.
- Why: mac-hub-pairing (#72) merged with CI lint red on mobile; device-reminders' PR #73 inherited the failure (6 issues, 3 more hidden behind them).
- Applies to: build, review
- Source: features/device-reminders (2026-12-19)

## Phone network specs name the LAN permission; error actions render everywhere; slice 0 reaches androidTest <!-- confirmed: android-sync learn 2026-12-20 (branch: android-sync → mobile) -->
- **Spec:** anything that touches the phone's network says when `ACCESS_LOCAL_NETWORK` is asked: on Android 17 (targetSdk 37) it gates pairing to a LAN address, `.local` names and NSD, not just discovery. Ask from the user action that starts it (pairing), never from the background.
- **Design/review:** an error that offers an action (Allow, Retry) renders that action on every screen that can show the error — a flow that reuses another's path can show its failure elsewhere (a scan's join failure lands on the choices screen).
- **Build/tests:** slice 0's bridge signature changes also update androidTest callers (compiled only by `android-test-device`). Instrumented ACs use times relative to now (`TodayA11yTest.ac20`'s fixed 14:30 reminder fails after 14:30). "No request after X" on a looping client first waits for its Watch to open. Dev/test peers bind 127.0.0.1 (the emulator reaches the host's loopback at 10.0.2.2) on ports away from the user's running hub (7443).
- Why: android-sync's spec asked for the permission "after pairing" (amended at design); review r1 UX-1 (Allow missing after a failed scan); slice 4 found CorePerfTest uncompiled; AC-27 flaked on an in-flight Watch; SEC-1; `make android-peer` first collided with the user's hub on 7443.
- Applies to: spec, design, build, review
- Source: features/android-sync (2026-12-20)

## Wire perf helpers; check minSdk; cheap predictors cover structure; specs name how perf is measured <!-- confirmed: android-editing learn 2026-12-21 (branch: android-editing → mobile) -->
- **Build/review:** a perf slice's done check greps that production calls its new helpers (caches, cheap predictors): their unit tests prove nothing about the hot path. Platform calls above `minSdk` 26 need an `SDK_INT` guard, and `make lint` doesn't run Android lint (NewApi): check each new platform call or run `:app:lintDebug`.
- **Design/review:** a cheap single-entity predictor (`predictTask`) covers its container's structural edits (a parent's Restore or Delete brings back or hides its children), or falls back to the full prediction.
- **Spec/design:** a perf AC names how it is measured (the Compose test API floors end-to-end timings at ~50 ms, and waits for the core's round trip: ~110 ms for a drop; frame budgets are timed in-app). Write a frame budget as "the next frame (≤ 16.7 ms at 60 Hz)" — a release on a vsync composes one frame later — and name the in-app timing hook in the design (android-gestures `EditTiming`). Budgets are asserted **in-app** (EditTiming from the intent to the composition that shows it) with looser end-to-end guards; the test API's idle wait also covers progressive rendering, so an e2e guard there measures the full render, not the open (android-details AC-25, confirmed: android-details learn 2026-12-23 (branch: android-details → mobile)). A design that narrows a spec AC (priority shown for top-level tasks only) says so at the gate, not silently. <!-- extended: android-gestures learn 2026-12-21 -->
- Why: android-editing r1 PRAC-1 (RowCache/predictTask committed unwired), r1 PRAC-2 (`getRecommendedTimeoutMillis`, API 29, would crash Android 8–9), r2 PRAC-1 (deferred), AC-22 re-negotiated at build (16 ms test vs ~50 ms floor), AC-8 subtask priority caught by the test writer.
- Applies to: spec, design, build, review
- Source: features/android-editing (2026-12-21)

## Porting a UI rule to the core keeps its input; device tests have traps <!-- confirmed: android-gestures learn 2026-12-21 (branch: android-gestures → mobile) -->
- **Design:** a UI rule moved into the core for another client keeps the exemplar's input shape (order.ts's `Drop {above, below, parent}`), so the port is literal and one fixture file drives every copy; a re-encoded input (target + placement) lost the carried/own boundary step. Validation covers every null the port can return except "already there" (or the port returns a typed result), else stale requests become silent same-revision successes. A new optional view parameter (WatchDay's `day`) rewrites the response field docs too, and a new intent RPC that overlaps an existing one (NestTask/UnnestTask) compares side effects (collapse expansion, day) in the reuse table.
- **Build/tests:** rebuild the AAR (`make android-aar`) after any Go change before device tests. Today fixtures: the Desk-list card wraps its rows (no empty part inside `LIST`) and its 16 dp bottom padding doesn't scroll (start swipes inside the rows); carried tasks of different days can't show a reorder across them (each keeps its day's group). Rejection tests carry a control request that must succeed, or they pass against a refuse-everything stub. A contracts-check scratch worktree needs `android/app/libs/*` and `local.properties` copied in.
- Why: android-gestures design critique r1 ARCH-1/2, API-2, r2 API-1/ARCH-1/2; slice 3 (every day-nav device test failed on the slice-0 AAR; AC-5 fixtures); slice 7 (perf drop fixture); the test writer's control drops.
- Applies to: design, build, review
- Source: features/android-gestures (2026-12-21)

## Mac-rule ports, multi-day screens, known device-run flakes <!-- confirmed: android-calendar learn 2026-12-22 (branch: android-calendar → mobile) -->
- **Design:** a core port of a Mac UI rule (`order.ts`) also ports the guards the Mac keeps in its drag layer (`dnd.ts`: a completed task never changes day), or the core is more permissive than the Mac; a shared fixture section lists its readers, and cases carry the viewed day.
- **Build/review:** a screen showing several days at once ports **every** VM action that read a single "last view" to the view of the task's own day (delete, nest/unnest, TalkBack moves) and tests each on a day other than the shown one; a position registry keyed by content (cell → bounds) is pruned when the content changes (paging), and lookups filter on the shown set; a view switch that reopens a stream keeps the last state instead of a loading state in the other mode's chrome.
- **Known flakes (fix at their cause, separate PR on `mobile`):** `SyncViewModelTest` (ac2/ac23) fails ~1 in 3 under load; UiAutomation-injected touches stopped lifting rows on this host's AVDs (`GesturesPerfTest.ac30` fails on origin/mobile too; the week-drag jank budget stays a Nord 4 human check). Also (android-polish 2026-12-22): on the API 37 AVD Espresso's `onIdle` runs main-looper frames through `TestLooperManager` from the instrumentation thread, so Compose reports "Detected multithreaded access to SnapshotStateObserver" / "performMeasureAndLayout called during measure layout" in a random test (reproduced on base `CalendarPerfTest`); `EditingSupport.tapOutsideSheet` injects `input tap` before a just-opened sheet's dialog window takes input (dropped by InputDispatcher). A checks gate is resolved per failure: each failing device test gets its own cause line (logcat timeline tying it to the test step, or a base reproduction) — "untouched by this feature" is not a cause when the test's gesture runs the feature's code. When the test writer works while slices land, "expected failing" is checked in a scratch worktree at the slice-0 sha.
- Why: android-calendar design critique r2 ARCH-1/2/3, review r1 PRAC-1/2/3 + SPEC-1, slice 4/7 runs.
- Applies to: design, build, review
- Source: features/android-calendar (2026-12-22)

## Overlays host the notices; second live views settle the same edits <!-- confirmed: android-details learn 2026-12-23 (branch: android-details → mobile) -->
- **Design/build:** a full-page overlay over a screen that shows app-wide notices hosts them itself, docked under its content (a floating snackbar covers the page's bottom controls, e.g. Delete). Visibility is tested with a real touch (`onRoot().performTouchInput { click(...) }`): semantics actions ignore occlusion. A second view stream live alongside the list (the detail over Today) states how the one `Pending` settles against both; a screen showing tasks of other days takes every intent from the task's own view, never `shownTask`/`lastView`. A design's Security bullet that names intent flags or categories is traced to code like an Observability line.
- Why: android-details review r1 SPEC-1 (blocking: every snackbar under the detail page; the device tests passed on semantics), the first fix covered the page's Delete row (EditingTest ac14), design critique ARCH-1/ARCH-4, r1 SEC-1 (links opened without CATEGORY_BROWSABLE).
- Applies to: design, build, review

## Long device runs: detached, watched, run once after the last shared change <!-- confirmed: android-ui-tweaks learn 2026-12-23 (branch: android-ui-tweaks → mobile) -->
- Run full `make android-test-device` / `android-perf` detached from any Monitor (a Monitor's 30-minute limit kills its child: the suite died at 200/229), with a stall watchdog on `TestRunner` `started:` lines, and tell the user what runs and its ETA. Run them in full only after the last change to shared code (drag, list items); a killed run still counts once checks.md records where it stopped and the unfinished class has run in full. Compare any failure against a base worktree before calling it a regression or a pre-existing flake.
- Before the suite: check who owns the test-peer ports 7543/7544 (`lsof`): a stale `androidpeer` from another worktree answers silently (`make android-peer` only fails with "address already in use"); uninstall any hand-installed APK (`adb uninstall dev.nacx.dayplan.debug`) or the notification-access tests (`AccessTest`, `AccessDetailsTest`) fail their fresh-install fixture. `ReminderSyncTest` sleeps through real reminder times (~6 min a test): set the stall threshold above it, not at 4 min. <!-- confirmed: unified-filters learn 2026-12-24 -->
- Why: android-ui-tweaks' user had to ask "running or stuck?" several times; one perf test hung 12 min unnoticed; review r1/r2 returned FIX only because the full suite hadn't run at HEAD. unified-filters cancelled a full run over a "stall" that was ReminderSyncTest's designed length, and lost 3 notification tests to a hand-installed APK.
- Applies to: build, review
- Source: features/android-ui-tweaks (2026-12-23)

## Device-test setups that fail before the feature; reveals wait for the screen <!-- confirmed: mobile-search learn 2026-12-23 (branch: mobile-search → main) -->
- **Test writing:** an empty day composes no `TodayTags.LIST` (wait on the header counts); in the unmerged tree a merged row's test tag and its title's text are different nodes (`hasTestTag(X) and hasAnyDescendant(hasText(t))`); open tasks of past days carry over to today and push today's own rows below the fold; `MoveTask` onto a day with tasks must name a neighbour (else FAILED_PRECONDITION); a Week heading scrolls off above a row deep in its section (check the agenda's `IndexForKey(weekRowKey(day, id))`). A flash is asserted on the paused clock (sample the row's mean colour vs. its resting colour; skip when animators are off); process-scoped state is tested without a restart (two activities, nothing in shared_prefs, reset holder) and a real cold start is the human check.
- **Build:** after a view-model navigation returns, the screen recomposes later: an effect that scrolls to/flashes the target waits until the composed state holds that row, then lets the day change's own scroll-to-top run (frames), or it scrolls the old day's list.
- Why: mobile-search's test writer shipped five setup bugs found only on the device (a52ee36, 43c9824); AC-12/16 first scrolled the previous day's list.
- Applies to: build, review
- Source: features/mobile-search (2026-12-23)

