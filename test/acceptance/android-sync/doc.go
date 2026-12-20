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

// Package androidsync holds the host acceptance tests of Android sync (see README.md): they drive
// mobile/bridge's exported API as the Android app does (Open with a fake NsdDiscoverer, Call,
// StartStream, StartSync/StopSync/SyncNow, ParseLink) against a real worker and hub
// (harness.NewSyncStack, harness.NewMac) and a second desktop replica.
package androidsync
