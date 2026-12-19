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

package domain

// The IDs of generated recurring occurrences are derived, not random, so that two replicas that
// generate the same occurrence while offline create the same task and their writes merge
// (docs/adr/0029-sync-model.md). The derivation is a contract between replicas and app versions:
// it never changes.

// OccurrenceID returns the ID of the occurrence generated from occurrence, the open occurrence of
// series: the RFC 9562 version-5 UUID, in canonical lower-case form, of the name
// "occurrence/" + series + "/" + occurrence under dayplan's occurrence namespace. Frozen.
func OccurrenceID(series, occurrence ID) ID {
	_, _ = series, occurrence
	return "" // TODO(occurrence-ids slice 1)
}

// SubtaskOccurrenceID returns the ID of the copy of template, a subtask of the occurrence a
// generated occurrence was generated from, under that generated occurrence successor: the
// version-5 UUID of the name "subtask/" + successor + "/" + template under dayplan's occurrence
// namespace. Frozen.
func SubtaskOccurrenceID(successor, template ID) ID {
	_, _ = successor, template
	return "" // TODO(occurrence-ids slice 1)
}
