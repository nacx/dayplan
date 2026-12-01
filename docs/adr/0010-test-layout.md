# 10. Test layout: unit tests beside the code, the rest under test/

**Status:** accepted (2026-12-01)

**Context.** Unit tests belong next to the code they test (Go convention). Acceptance tests and
end-to-end tests cross every layer, so they belong to no single package. Mixing them into
packages hides what each test proves and blurs the layer boundaries.

**Decision.**
- Unit tests stay beside the code: `*_test.go`, and `*.test.ts` in `ui/`.
- Acceptance tests live in `test/acceptance`. They are black-box Go tests that drive the real stack
  only through the generated API client, one test per acceptance criterion of a feature.
- End-to-end tests live in `test/e2e`. They drive the real UI against the real core
  (see [test/e2e/README.md](../../test/e2e/README.md)).
- Make targets: `test-unit`, `test-acceptance`, `test-e2e`; `make test` runs unit and acceptance.

**Consequences.** Acceptance tests double as executable API documentation and must not import
internals except to wire the stack. Adapter mapping is covered by acceptance tests, not by
separate unit tests.
