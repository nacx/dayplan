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

// Package recurringtasks holds the API-level acceptance tests of the recurring-tasks feature
// (AC-1..AC-16, see README.md). The tests drive the real stack through the generated client only,
// wired by the shared harness in test/acceptance/harness. AC-17 is a store unit test
// (internal/store/sqlite); AC-18..AC-24 are UI behaviour, tested in test/e2e.
package recurringtasks
