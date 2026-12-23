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
	"slices"
	"testing"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-3: a task matches when its title or notes contain the query, ignoring case, on any day (past or
// future) and in any phase, subtasks included; a task matching neither doesn't.
func TestAC3_TitleOrNotesAnyCaseEveryDayAndPhase(t *testing.T) {
	c := harness.NewClient(t)
	dentist := add(t, c, "Call Dentist", nil)
	rent := add(t, c, "Pay rent", harness.DayOffset(-40))
	harness.SetNotes(t, c, seed, rent, "ask the DENTIST about the bill")
	harness.Complete(t, c, seed, rent)
	paperwork := add(t, c, "Paperwork", harness.DayOffset(10))
	form := sub(t, c, "dentist form", paperwork)
	harness.Start(t, c, seed, form)
	groceries := add(t, c, "Groceries", nil)

	for _, query := range []string{"dentist", "DENTIST", "DeNtIsT"} {
		res := search(t, c, query)
		got := ids(res.GetMatches())
		want := []string{dentist, rent, form}
		if len(got) != len(want) || res.GetTotalCount() != int32(len(want)) {
			t.Errorf("search %q: matches %q (total %d), want exactly %q", query, titles(res.GetMatches()), res.GetTotalCount(),
				[]string{"Call Dentist", "Pay rent", "dentist form"})
		}
		for _, id := range want {
			if !slices.Contains(got, id) {
				t.Errorf("search %q: %s is missing from %q", query, id, titles(res.GetMatches()))
			}
		}
		for _, never := range []string{groceries, paperwork} {
			if slices.Contains(got, never) {
				t.Errorf("search %q: %s matches, but neither its title nor its notes contain the query", query, never)
			}
		}
	}

	// Matching is Unicode-aware, as the desktop filter's lower-casing.
	cafe := add(t, c, "Café ÉTÉ", harness.DayOffset(-3))
	if got := ids(search(t, c, "été").GetMatches()); !slices.Equal(got, []string{cafe}) {
		t.Errorf(`search "été": %q, want only "Café ÉTÉ"`, got)
	}
}

// AC-4: the status note doesn't match, nor does a deleted task.
func TestAC4_StatusNoteAndDeletedTasksDontMatch(t *testing.T) {
	c := harness.NewClient(t)
	noted := add(t, c, "Checkup", nil)
	harness.SetPhase(t, c, seed, noted, dayplanv1.Phase_PHASE_BLOCKED)
	harness.SetStatusNote(t, c, seed, noted, "dentist")
	gone := add(t, c, "dentist visit", harness.DayOffset(2))
	harness.Remove(t, c, seed, gone)
	deletedSub := sub(t, c, "dentist reminder", add(t, c, "Errands", nil))
	harness.Remove(t, c, seed, deletedSub)
	live := add(t, c, "Book the dentist", harness.DayOffset(1)) // a control: search does find things

	res := search(t, c, "dentist")
	if got := ids(res.GetMatches()); !slices.Equal(got, []string{live}) || res.GetTotalCount() != 1 {
		t.Errorf(`search "dentist": %q (total %d), want only "Book the dentist"`, titles(res.GetMatches()), res.GetTotalCount())
	}
}

// AC-5: the query is trimmed; an empty or whitespace-only query matches nothing.
func TestAC5_QueryIsTrimmedAndBlankMatchesNothing(t *testing.T) {
	c := harness.NewClient(t)
	add(t, c, "Call mum", nil)
	add(t, c, "Recall the order", harness.DayOffset(-2))
	add(t, c, "Groceries", nil)

	plain := search(t, c, "call")
	if len(plain.GetMatches()) != 2 {
		t.Fatalf(`search "call": %q, want the two tasks containing "call"`, titles(plain.GetMatches()))
	}
	for _, padded := range []string{"  call  ", "\tcall\n", " call"} {
		res := search(t, c, padded)
		if !slices.Equal(ids(res.GetMatches()), ids(plain.GetMatches())) || res.GetTotalCount() != plain.GetTotalCount() {
			t.Errorf("search %q: %q (total %d), want the results of %q: %q (total %d)", padded,
				titles(res.GetMatches()), res.GetTotalCount(), "call", titles(plain.GetMatches()), plain.GetTotalCount())
		}
	}
	for _, blank := range []string{"", " ", "   ", "\t \n"} {
		wantEmpty(t, "search "+`"`+blank+`"`, search(t, c, blank))
	}
}

// AC-9: a query no task matches returns no matches and a zero total.
func TestAC9_NoMatches(t *testing.T) {
	c := harness.NewClient(t)
	add(t, c, "Call Dentist", nil)
	add(t, c, "Pay rent", harness.DayOffset(-4))

	wantEmpty(t, `search "zzqx"`, search(t, c, "zzqx"))
}
