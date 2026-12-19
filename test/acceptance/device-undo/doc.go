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

// Package deviceundo holds the acceptance tests of per-device undo that drops steps touched by
// remote changes (AC-1..AC-13, see README.md). A replica is a harness.Replica: the real stack on
// its own SQLite file, with its own replica ID and settable clock. Local commands, Undo and Redo
// go through the generated client with explicit client IDs; remote writes enter through the
// core's ApplyRemote with hand-built group writes stamped above (winning) or below (losing) the
// stored ones.
package deviceundo
