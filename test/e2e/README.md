# End-to-end tests

Tests here drive the real UI the way a person uses it (clicking, typing, dragging), against the
real core, and check what is on screen. They cover the experience tenets that unit and
acceptance tests cannot: in-place editing, keyboard flows, drag and drop, and the performance
budgets in [docs/tenets.md](../../docs/tenets.md) (startup, frame-time feedback, drag at 60 fps).

**Approach:**

- Playwright (WebKit, the engine behind the macOS webview) runs the built UI (`ui/dist`) in a
  browser.
- The UI talks to the core over HTTP, through the same Connect handler the desktop app mounts
  in-process. This works because the core is headless and the UI only knows the API
  ([adr/0003](../../docs/adr/0003-headless-core-and-seams.md), [adr/0004](../../docs/adr/0004-protobuf-connect-api.md)).
- [`server`](server) is a test-only Go command that serves the API and the built UI on
  `127.0.0.1` (never any other interface). Playwright starts it with `go run`, with one
  independent instance (database, core, clock, delay, failures) per worker on consecutive ports
  from 4791, and the fixtures point each worker at its own, so the specs run in parallel.
- Each test starts from a fresh temporary database, with the browser and the core clocks at a
  fixed time, in a fixed time zone (`Europe/Madrid`) and locale (`en-US`).
- Run with `make test-e2e` (builds the UI, installs the pinned Playwright and WebKit, runs the
  specs in parallel, then the `@perf` ones alone). Workers default to half the CPUs (at most 8);
  set `E2E_WORKERS=n` to change it, not Playwright's `--workers`, so the server starts as many
  instances. To iterate on one spec: `make ui-build`, then
  `cd test/e2e && npx playwright test smoke.spec.ts`. A server already listening on 4791 is
  reused: stop it if it was started with fewer instances than the workers you run.

## Writing a spec

Name it after the flow, `<flow>.spec.ts`, and import `test` and `expect` from
[`fixtures.ts`](fixtures.ts), not from `@playwright/test`. The fixtures reset the server before
every test and install the browser clock at `NOW` (Tuesday 1 December 2026, 09:00). Then:

| Helper                        | Does                                                                                      |
| ----------------------------- | ----------------------------------------------------------------------------------------- |
| `setNow(page, iso)`           | Moves both clocks, the browser's and the core's (e.g. to test a day rollover)             |
| `setDelay(page, ms)`          | Delays every API call by `ms` (e.g. to check the UI never waits)                          |
| `failNextWrites(page, n)`     | Makes the next `n` database writes fail (e.g. to check rollback)                          |
| `reset(page, now?)`           | Starts over with an empty database (the fixture already does this)                        |
| `pauseClock(page)`            | Stops the browser's clock, so only `page.clock.runFor` moves it (timing windows)          |
| `addTasks(page, ...titles)`   | Adds tasks from the new-task line and waits until the core has saved them                 |
| `answers(page, rpc)`          | Counts the core's successful answers to `rpc` (e.g. `"MoveTask"`)                         |
| `settled(page)`               | Waits until the rows' slides have finished, before measuring rows                         |
| `seedTask(page, title, day?)` | Adds a task through the API under the `SEED` client, so the UI's undo history stays empty |
| `rpc(page, method, body)`     | Calls any planner RPC with Connect JSON (e.g. `CompleteTask`, `MoveTask`) as seed data    |
| `notifications(page)`         | The reminders shown and withdrawn since the reset, as macOS would have shown them         |
| `respond(page, id, snooze)`   | Answers a task's notification with Snooze `"10m"`, `"1h"` or `"tomorrow"`                 |

Delays and failures last until the next reset, so they never leak into another test. Each
worker has its own server instance, so tests in parallel never see each other's data.

The browser's fake clock keeps flowing with real time, so a spec that checks something is still
on screen within a window (a grace period) would count the real time its own steps take, which
grows on a busy machine and with parallel workers. Such a spec calls `pauseClock(page)` first, so
only `page.clock.runFor` moves the time.

A spec that times real frames opts out of the fake clock with `test.use({ fakeClock: false })`
(the fake clock drives `requestAnimationFrame` and `performance.now` from its own timers) and
resets the core to the wall clock, `reset(page, new Date().toISOString())`, so both agree on
today.

## Performance budgets

WebKit has no tracing protocol, so frame budgets are measured in the page: the spec records the
time of every `requestAnimationFrame` while it drives the UI and checks the gaps between frames.
[`reorder-perf.spec.ts`](reorder-perf.spec.ts) drags a row over 200 tasks, one pointer move a
frame, and allows at most one dropped frame (a gap under 32 ms); the drop must be on screen in
the next frame. [`calendar-perf.spec.ts`](calendar-perf.spec.ts) switches between the list, week
and month with 1,000 tasks, and each switch must be on screen within 50 ms of the key press.
[`swipe-perf.spec.ts`](swipe-perf.spec.ts) swipes to the next page and back in the list (today
carries ~500 rows) and in a busy month, with the same tasks: a swipe's first events must do their
work within 16 ms, with the page moved in the next frame, and the new page must be on screen
within 50 ms of the event that crosses the threshold.
They run without a trace: recording one (`trace: "retain-on-failure"` records every run) snapshots
the whole DOM before and after each action, in the page and on its main thread, so the snapshots
land in the measured frames and grow with the DOM (16 ms per pointer move over 200 rows).
These specs are tagged `@perf` and `make test-e2e` runs them after the rest, alone on one worker,
so nothing else competes for the frames they time. CI skips them (`make test-e2e E2E_PERF=0`):
its shared Linux runners render WebKit without a GPU and miss frames for reasons unrelated to the
app (127 ms gaps where a Mac shows 24-29 ms). Run them before merging any change to dragging, the
list or motion.

## Control endpoints

Served by [`server`](server), for the fixtures only:

| Endpoint                          | Effect                                                                |
| --------------------------------- | --------------------------------------------------------------------- |
| `POST /__e2e/reset?now=<RFC3339>` | Fresh temporary SQLite and core, clock at `now`, no delay or failures |
| `POST /__e2e/clock?now=<RFC3339>` | Move the core's clock                                                 |
| `POST /__e2e/delay?ms=<n>`        | Delay every API call by `n` ms                                        |
| `POST /__e2e/fail?n=<k>`          | The next `k` store writes fail                                        |
| `GET /__e2e/notifications`        | Reminders `sent`, `withdrawn` and `authorizations` since the reset    |
| `POST /__e2e/respond`             | Snooze a notification: `{"taskId", "snooze": "10m"/"1h"/"tomorrow"}`  |

## Where tests go

| Kind       | Location                                              | Drives                                |
| ---------- | ----------------------------------------------------- | ------------------------------------- |
| Unit       | next to the code (`*_test.go`, `ui/src/**/*.test.ts`) | one package or component              |
| Acceptance | [`test/acceptance`](../acceptance)                    | the real stack through the API client |
| End-to-end | `test/e2e`                                            | the real UI and the real core         |
