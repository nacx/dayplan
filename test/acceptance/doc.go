// Package acceptance holds black-box acceptance tests: each test drives the real stack (SQLite
// store, core, Connect API) through the generated API client only, the way any consumer
// would, and asserts the behaviour a feature's acceptance criteria describe. Unit tests stay
// next to the code they test; tests that drive the real app UI live in test/e2e.
package acceptance
