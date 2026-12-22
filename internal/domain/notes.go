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

// ToggleTaskLine flips the GFM task-list checkbox on the 0-based source line of md ("[ ]" ↔ "[x]")
// and returns the new notes; md comes back unchanged when that line isn't a task-list item. It is
// a literal port of ui/src/lib/markdown.ts toggleTask: both read test/fixtures/notes.json.
func ToggleTaskLine(md string, _ int) string {
	return md // contract stub (slice 2)
}
