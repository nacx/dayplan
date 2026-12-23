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

package mobilesearch_test

import (
	"testing"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-17: a task deleted elsewhere after it was listed is gone from the next search; a task moved to
// another day is listed on its current day.
func TestAC17_DeletedOrMovedAfterListing(t *testing.T) {
	c := harness.NewClient(t)
	x := add(t, c, "rent the van", harness.DayOffset(4))
	y := add(t, c, "rent a bike", harness.DayOffset(-2))
	keep := add(t, c, "pay rent", nil)

	before := searchAll(t, c, "rent")
	mustMatch(t, "before the delete", before, x)
	mustMatch(t, "before the move", before, y)

	harness.Remove(t, c, other, x)
	harness.Move(t, c, other, y, harness.DayOffset(6), "", "")

	after := search(t, c, "rent")
	if match(after.GetMatches(), x) != nil {
		t.Errorf("the deleted task is still a match: %q", titles(after.GetMatches()))
	}
	if after.GetTotalCount() != 2 {
		t.Errorf("total after the delete = %d, want 2", after.GetTotalCount())
	}
	mustMatch(t, "after the delete", after.GetMatches(), keep)
	harness.WantDay(t, "the moved task", mustMatch(t, "after the move", after.GetMatches(), y).GetTask(), harness.DayOffset(6))
}
