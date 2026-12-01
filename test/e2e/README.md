# End-to-end tests

Tests here drive the real UI the way a person uses it (clicking, typing, dragging), against the
real core, and check what is on screen. They cover the experience tenets that unit and
acceptance tests cannot: in-place editing, keyboard flows, drag and drop, and the performance
budgets in [docs/tenets.md](../../docs/tenets.md) (startup, frame-time feedback, drag at 60 fps).

**Approach** (set up with the first UI feature, `today-list`):

- Playwright (WebKit, the engine behind the macOS webview) runs the built UI in a browser.
- The UI talks to the core over HTTP, through the same Connect handler the desktop app mounts
  in-process. This works because the core is headless and the UI only knows the API
  ([adr/0003](../../docs/adr/0003-headless-core-and-seams.md), [adr/0004](../../docs/adr/0004-protobuf-connect-api.md)).
- Each test starts from a fresh temporary database and a fixed clock.
- Run with `make test-e2e`.

**Where tests go:**

| Kind | Location | Drives |
|---|---|---|
| Unit | next to the code (`*_test.go`, `ui/src/**/*.test.ts`) | one package or component |
| Acceptance | [`test/acceptance`](../acceptance) | the real stack through the API client |
| End-to-end | `test/e2e` | the real UI and the real core |
