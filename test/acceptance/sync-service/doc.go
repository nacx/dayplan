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

// Package syncservice holds the acceptance tests of the sync relay worker and its SyncService API
// (AC-1..AC-31, see README.md). API tests drive a real worker served over HTTPS with its own
// certificate (harness.NewSyncStack) through the generated client, pinning the fingerprint like a
// device; hub-mode steps use the worker's Go API (registering, listing and revoking devices). The
// standalone ACs run the dayplan-sync binary, built once in TestMain, as a subprocess. AC-31
// checks the dependency graph of the worker and the binary.
package syncservice
