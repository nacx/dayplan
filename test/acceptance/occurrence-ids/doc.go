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

// Package occurrenceids holds the acceptance tests of deterministic IDs for generated recurring
// occurrences (AC-1..AC-12, see README.md). Commands go through the generated client on the real
// stack wired by the shared harness in test/acceptance/harness; "two replicas" are two stacks on
// separate SQLite files seeded with the same client-chosen IDs and the same clock. The series'
// open occurrence, which the API doesn't expose, is read through the core.Store port of the same
// SQLite store (harness.Stack.Store). Expected IDs come from the frozen domain contract
// (domain.OccurrenceID, domain.SubtaskOccurrenceID) and from golden values (AC-12).
package occurrenceids
