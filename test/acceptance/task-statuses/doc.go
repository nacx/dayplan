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

// Package taskstatuses holds the API-level acceptance tests of the task-statuses feature
// (AC-1..AC-11, see README.md): the waiting statuses and the SetPhase RPC, driven through the
// generated client only on the real stack wired by the shared harness in test/acceptance/harness.
// AC-12..AC-21 are UI behaviour, tested in test/e2e.
package taskstatuses
