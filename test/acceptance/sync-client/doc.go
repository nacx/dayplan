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

// Package syncclient holds the acceptance tests of the sync client: the `dayplan sync` commands
// and the client that connects a replica to a sync worker (AC-1..AC-26, see README.md). Each
// desktop is a harness.Desktop (its own SQLite file, replica ID, settable clock and a real
// syncclient.Client on its core and store), paired through the `dayplan sync` commands run on a
// second connection to its database (harness.RunSync), with a real worker served over pinned
// HTTPS behind a proxy that can cut the network (harness.NewSyncStack). AC-25 runs the
// dayplan-sync binary, built once in TestMain, as a subprocess; AC-26 drives apply-remote's
// random histories (harness.History) over the network.
package syncclient
