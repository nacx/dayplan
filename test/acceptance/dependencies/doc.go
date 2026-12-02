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

// Package dependencies holds the API-level acceptance tests of the dependencies feature
// (AC-1..AC-15, see README.md): task links, the derived blocked state and the link candidate
// search, driven through the generated client only on the real stack wired by the shared harness
// in test/acceptance/harness. AC-16..AC-23 are e2e tests in test/e2e/links.spec.ts.
package dependencies
