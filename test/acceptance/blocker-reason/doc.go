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

// Package blockerreason holds the API-level acceptance tests of the blocker-reason feature (the
// Blocked status and status notes, #28; see README.md): PHASE_BLOCKED, Task.status_note, the
// SetPhase note, the SetStatusNote RPC, reopen restoring the earlier status and the derived
// blocked state, driven through the generated client only on the real stack wired by the shared
// harness in test/acceptance/harness. The UI-only criteria are tested in test/e2e.
package blockerreason
