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

// Package syncclient connects one replica to a sync worker (docs/adr/0035-sync-client.md). It
// pushes the replica's outbox to SyncService.Push and acks what the worker stored, pulls the
// other devices' records after a persisted cursor into core's ApplyRemote, and keeps a Watch
// stream open while it runs, retrying with backoff: being offline is normal. It reaches the core
// through Replica (*core.Service) and the replica's storage through Store and Pairings
// (*sqlite.Store), all wired by main; it never imports the store. RunCommand implements the
// `dayplan sync` subcommands. The client's API is plain (ints, strings, no channels), so a
// gomobile bridge can call it later. Values travel as plaintext (key ID 0) until end-to-end
// encryption; codec.go is the one place that will seal and open them.
package syncclient
