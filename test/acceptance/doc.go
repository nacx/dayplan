// Copyright 2026 The dayplan Authors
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

// Package acceptance holds black-box acceptance tests: each test drives the real stack (SQLite
// store, core, Connect API) through the generated API client only, the way any consumer
// would, and asserts the behaviour a feature's acceptance criteria describe. Unit tests stay
// next to the code they test; tests that drive the real app UI live in test/e2e.
package acceptance
