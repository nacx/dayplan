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

// Package machubpairing holds the acceptance tests of the Mac as sync hub, QR pairing and
// discovery (AC-1..AC-31, see README.md). Each Mac is a harness.Mac: a desktop (its own SQLite
// file, replica ID, settable clock and running sync client) with the app's sync control wired as
// main wires it (a real hub on a free loopback port, a shared in-memory mDNS bus and a fake view of
// the network), driven through the generated dayplan.v1 SyncControlService client. Other devices
// are further Macs, plain desktops paired through `dayplan sync pair`, or raw devices calling the
// hub's SyncService with the generated sync client. AC-11 and AC-31 run the dayplan-sync binary,
// built once in TestMain, as a subprocess. UI-only ACs are listed in the README with their e2e
// or manual checks.
package machubpairing
