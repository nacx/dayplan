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
	"strings"
	"testing"
	"unicode/utf8"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-10: each match carries what its row shows: the task (day, priority, phase), the parent's title
// for a subtask, and, for a notes-only match, a one-line excerpt of the notes containing the match.
// Notes themselves never travel.
func TestAC10_MatchesCarryTheRowsData(t *testing.T) {
	c := harness.NewClient(t)
	paperwork := add(t, c, "Paperwork", harness.DayOffset(1))
	form := sub(t, c, "dentist form", paperwork)
	harness.SetPriority(t, c, seed, form, dayplanv1.Priority_PRIORITY_HIGH)
	harness.Start(t, c, seed, form)
	called := add(t, c, "Call dentist", harness.DayOffset(-400)) // 2025: last year
	harness.SetNotes(t, c, seed, called, "the dentist said fine")
	harness.Complete(t, c, seed, called)
	rent := add(t, c, "Pay rent", harness.DayOffset(-10)) // Sat 21 Nov 2026
	harness.SetNotes(t, c, seed, rent, "Bills\nRemember to ask the Dentist about the bill\tsoon")

	ms := searchAll(t, c, "dentist")

	m := mustMatch(t, "the subtask", ms, form)
	if m.GetParentTitle() != "Paperwork" {
		t.Errorf("the subtask's parent title = %q, want %q", m.GetParentTitle(), "Paperwork")
	}
	if m.GetNotesExcerpt() != "" {
		t.Errorf("the subtask matches by title: excerpt %q, want none", m.GetNotesExcerpt())
	}
	harness.WantDay(t, "the subtask", m.GetTask(), harness.DayOffset(1))
	harness.WantPhase(t, "the subtask", m.GetTask(), dayplanv1.Phase_PHASE_DOING)
	if p := m.GetTask().GetPriority(); p != dayplanv1.Priority_PRIORITY_HIGH {
		t.Errorf("the subtask's priority = %s, want HIGH", p)
	}

	m = mustMatch(t, "the done task", ms, called)
	harness.WantPhase(t, "the done task", m.GetTask(), dayplanv1.Phase_PHASE_DONE)
	harness.WantDay(t, "the done task", m.GetTask(), harness.DayOffset(-400))
	if m.GetParentTitle() != "" {
		t.Errorf("a top-level task's parent title = %q, want none", m.GetParentTitle())
	}
	if m.GetNotesExcerpt() != "" {
		t.Errorf("title and notes both match: excerpt %q, want none (the title is highlighted)", m.GetNotesExcerpt())
	}

	m = mustMatch(t, "the notes-only match", ms, rent)
	harness.WantDay(t, "the notes-only match", m.GetTask(), harness.DayOffset(-10))
	ex := m.GetNotesExcerpt()
	if !strings.Contains(ex, "Dentist") {
		t.Errorf("the notes-only match's excerpt %q doesn't contain the match %q", ex, "Dentist")
	}
	if strings.ContainsAny(ex, "\n\r\t") {
		t.Errorf("the excerpt %q isn't one line", ex)
	}

	for _, m := range ms {
		if m.GetTask().GetNotes() != "" {
			t.Errorf("match %q carries its notes %q, want them left out", m.GetTask().GetTitle(), m.GetTask().GetNotes())
		}
	}
}

// AC-10: the excerpt of long notes is one short line around the match, cut with "…".
func TestAC10_ExcerptOfLongNotesIsOneLine(t *testing.T) {
	c := harness.NewClient(t)
	id := add(t, c, "Long read", harness.DayOffset(3))
	before := strings.Repeat("lorem ipsum\n", 20)
	after := strings.Repeat("\ndolor sit amet", 20)
	harness.SetNotes(t, c, seed, id, before+"ask the dentist today"+after)

	ex := mustMatch(t, "the long notes", searchAll(t, c, "dentist"), id).GetNotesExcerpt()
	if !strings.Contains(ex, "dentist") {
		t.Errorf("excerpt %q doesn't contain the match", ex)
	}
	if strings.ContainsAny(ex, "\n\r\t") {
		t.Errorf("excerpt %q isn't one line", ex)
	}
	if n := utf8.RuneCountInString(ex); n > 120 {
		t.Errorf("excerpt %q is %d characters, want at most 120", ex, n)
	}
	if !strings.HasPrefix(ex, "…") || !strings.HasSuffix(ex, "…") {
		t.Errorf("excerpt %q is cut at both ends, want \"…\" at both", ex)
	}
}
