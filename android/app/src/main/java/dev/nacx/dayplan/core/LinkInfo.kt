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
package dev.nacx.dayplan.core

/** What a pairing link names, for display before pairing; never its code or sync key. */
data class LinkInfo(val kind: LinkKind, val addresses: List<String>)

/** A pairing link's kind: join a worker with a code, or set up a standalone worker's first device. */
enum class LinkKind { PAIR, SETUP }
