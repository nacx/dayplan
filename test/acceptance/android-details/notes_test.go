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

package androiddetails_test

import (
	"testing"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/mobile/bridge"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// planNotes are AC-4's notes, set from another client.
const planNotes = "# Plan\n- [ ] call\n- [x] book\n**bold** [site](https://example.com)"

// AC-4: notes set from another client reach the detail whole, as their Markdown source (the phone
// renders them); a task with no notes has none.
func TestAC4_NotesReachTheDetailWhole(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "T", nil)
	bare := add(t, c, "Bare", nil)
	harness.SetNotes(t, c, other, id, planNotes)

	if got := current(t, c, id).GetTask().GetNotes(); got != planNotes {
		t.Errorf("the view's notes = %q, want %q", got, planNotes)
	}
	if got := current(t, c, bare).GetTask().GetNotes(); got != "" {
		t.Errorf("a task with no notes has %q", got)
	}
}

// AC-6: a tap on the "call" checkbox (source line 1) toggles that line with Go's rule (the bridge's
// ToggleTaskLine) and saves it: the stored notes read "- [x] call", every other line unchanged. The
// checked "book" line unchecks; a line that isn't a task item is left as it is.
func TestAC6_ChecklistToggle(t *testing.T) {
	cases := []struct {
		name string
		line int
		want string
	}{
		{"check call", 1, "# Plan\n- [x] call\n- [x] book\n**bold** [site](https://example.com)"},
		{"uncheck book", 2, "# Plan\n- [ ] call\n- [ ] book\n**bold** [site](https://example.com)"},
		{"the heading isn't a task item", 0, planNotes},
		{"the link line isn't a task item", 3, planNotes},
		{"past the end", 9, planNotes},
	}
	for _, tc := range cases {
		if got := bridge.ToggleTaskLine(planNotes, tc.line); got != tc.want {
			t.Errorf("%s: ToggleTaskLine(line %d) = %q, want %q", tc.name, tc.line, got, tc.want)
		}
	}

	c := harness.NewClient(t)
	id := add(t, c, "T", nil)
	harness.SetNotes(t, c, other, id, planNotes)
	w, _ := first(t, c, id)
	typeNotes(t, c, id, bridge.ToggleTaskLine(planNotes, 1), "toggle-1")
	untilTask(t, w, "the stored toggle", func(v *dayplanv1.WatchTaskResponse) bool { return v.GetTask().GetNotes() == cases[0].want })
}
