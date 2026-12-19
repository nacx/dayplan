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

// Package applyremote holds the acceptance tests of merging remote group writes and normalizing
// invariants on read (AC-1..AC-29, see README.md). A replica is a harness.Replica: the real stack
// on its own SQLite file, with its own replica ID and settable clock. Commands go through the
// generated client; remote writes enter through the core's ApplyRemote (harness.Exchange), and the
// outbox, registers and clock are read from the same SQLite store.
package applyremote
