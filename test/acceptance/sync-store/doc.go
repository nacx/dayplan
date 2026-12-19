// Copyright 2026 Ignasi Barrera
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package syncstore holds the acceptance tests of the sync-capable store (see README.md): the
// replica ID, the stamps and the outbox every write records, and the tombstones of links, series
// and reminders. Commands go through the generated client on the real stack wired by the shared
// harness in test/acceptance/harness; the outbox is read and acknowledged through the core.Store
// port of the same SQLite store (harness.Stack.Store, harness.Outbox, harness.AckAll). The
// migration (AC-20, AC-21) and the clock's receive operation (AC-23, AC-24) are store and domain
// unit tests; AC-22 and AC-25 are the existing suites and benchmarks.
package syncstore
