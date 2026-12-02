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

package dependencies_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// titles returns the candidates' titles in order.
func titles(cands []*dayplanv1.LinkCandidate) []string {
	out := make([]string, 0, len(cands))
	for _, cand := range cands {
		out = append(out, cand.GetTask().GetTitle())
	}
	return out
}

// distance returns how many days the candidate's day is from today.
func distance(cand *dayplanv1.LinkCandidate) int {
	d := cand.GetTask().GetDay()
	day := time.Date(int(d.GetYear()), time.Month(d.GetMonth()), int(d.GetDay()), 0, 0, 0, 0, time.Local)
	today := time.Date(harness.Now.Year(), harness.Now.Month(), harness.Now.Day(), 0, 0, 0, 0, time.Local)
	n := int(math.Round(day.Sub(today).Hours() / 24))
	if n < 0 {
		n = -n
	}
	return n
}

// AC-14: the candidate search returns unfinished, live tasks matching the text from any day,
// closest first, never the task itself, and at most 20.
func TestAC14_CandidateSearch(t *testing.T) {
	c := harness.NewClient(t)
	self := harness.Add(t, c, clientA, "Report review", nil) // matches the query, but is the task linking
	harness.Add(t, c, clientA, "Write report", nil)
	harness.Add(t, c, clientA, "Report taxes", harness.DayOffset(5))
	harness.Complete(t, c, clientA, harness.Add(t, c, clientA, "Report old", nil).GetId())
	harness.Remove(t, c, clientA, harness.Add(t, c, clientA, "Report gone", nil).GetId())
	harness.Add(t, c, clientA, "Unrelated", nil)

	for _, query := range []string{"report", "REPORT"} {
		got := search(t, c, self.GetId(), query, harness.Today, 0)
		if want := []string{"Write report", "Report taxes"}; !slices.Equal(titles(got), want) {
			t.Errorf("search %q: %q, want %q (closest first)", query, titles(got), want)
		}
	}

	// An empty query lists the day's candidates: still never the task itself, nor finished ones.
	empty := titles(search(t, c, self.GetId(), "", harness.Today, 0))
	if !slices.Contains(empty, "Write report") {
		t.Errorf("empty query: %q, want it to list today's %q", empty, "Write report")
	}
	for _, never := range []string{self.GetTitle(), "Report old", "Report gone"} {
		if slices.Contains(empty, never) {
			t.Errorf("empty query: %q lists %q", empty, never)
		}
	}

	// At most 20, the closest first, whatever page size is asked for.
	for i := range 30 {
		harness.Add(t, c, clientA, fmt.Sprintf("Report %02d", i), harness.DayOffset(i%15-7))
	}
	for _, pageSize := range []int32{0, 20, 21, 1000} {
		got := search(t, c, self.GetId(), "report", harness.Today, pageSize)
		if len(got) != 20 {
			t.Errorf("page size %d: %d candidates, want 20", pageSize, len(got))
		}
		for i, cand := range got {
			if cand.GetTask().GetId() == self.GetId() {
				t.Errorf("page size %d: the task itself is a candidate", pageSize)
			}
			if i > 0 && distance(cand) < distance(got[i-1]) {
				t.Errorf("page size %d: %q (%d days away) after %q (%d days away), want closest first",
					pageSize, cand.GetTask().GetTitle(), distance(cand), got[i-1].GetTask().GetTitle(), distance(got[i-1]))
			}
		}
	}
	if got := search(t, c, self.GetId(), "report", harness.Today, 3); len(got) != 3 {
		t.Errorf("page size 3: %d candidates, want 3", len(got))
	}
}
