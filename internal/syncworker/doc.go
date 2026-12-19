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

// Package syncworker is the sync relay (docs/adr/0030-sync-transport-and-pairing.md,
// docs/adr/0034-sync-worker.md): it stores change records and hands them out, and never merges,
// validates or interprets their values. It keeps the newest record per register (entity, ID,
// group), numbers records by arrival (seq), authenticates devices by token and serves the
// dayplan.sync.v1.SyncService Connect API over TLS with its own self-signed certificate.
//
// The same package runs embedded in the Mac app (hub mode) and in cmd/dayplan-sync. It never
// imports internal/core or internal/store: its only dayplan dependency is internal/domain, for
// the stamp order replicas use.
package syncworker
