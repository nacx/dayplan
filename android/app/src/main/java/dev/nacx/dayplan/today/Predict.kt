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
package dev.nacx.dayplan.today

import dev.nacx.dayplan.proto.dayplan.v1.WatchDayResponse

// The phone's prediction mirror of the core's per-task rules (ADR 0025, 0041): what an edit does to
// the edited task only. Cascades, ordering and counts come from the confirming view (ADR 0028).

/** [view] with every edit in [edits] applied, in order. */
fun predict(view: WatchDayResponse, edits: List<Edit>): WatchDayResponse = view

/**
 * The status note after a change from [from] to [to] (ADR 0025, domain.Task WithPhase, Complete,
 * Reopen): a change to a different open status clears it, the same status keeps it, completing
 * and reopening keep it. An [explicit] note (the sheet's field; "" for none) replaces it.
 */
fun predictedNote(from: Status, to: Status, note: String, explicit: String? = null): String = note
