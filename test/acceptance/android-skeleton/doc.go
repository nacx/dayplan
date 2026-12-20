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

// Package androidskeleton holds the host acceptance tests of the Android bridge (see README.md):
// they drive mobile/bridge's exported API exactly as the Android app does, opening a replica
// with Open and sending Connect requests (encoded with the generated Go types) through Call and
// StartStream, plus the sync loop methods. Sync runs against a real worker
// (harness.NewSyncStack) and a second desktop replica (harness.NewDesktop).
package androidskeleton
