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

// Package dockbadge holds the API-level acceptance tests of the dock-badge feature
// (AC-1..AC-4, see README.md): the pending count read and watched through the generated client
// only, on the real stack wired by the shared harness in test/acceptance/harness. AC-5..AC-9 are
// tested by unit tests and manually on the installed app.
package dockbadge
