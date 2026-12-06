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

package blockerreason_test

import (
	"strconv"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: an in-progress task set to Blocked with the note "Legal sign-off" in one SetPhase call shows both in the response and a later snapshot, and both survive a restart (and carry-over into today).
func TestAC1_BlockWithANote(t *testing.T) {
	t.Run("set, read back and restart", func(t *testing.T) {
		stack := harness.NewStack(t, harness.NewSettableClock(harness.Now))
		c := stack.Client()
		task := harness.Add(t, c, seed, "Contract", nil)
		harness.Start(t, c, seed, task.GetId())
		before := harness.TodayList(t, c)
		wantFixture(t, before, task.GetId(), doing, "")

		res := setPhaseNote(t, c, client, task.GetId(), blocked, legal)

		harness.WantPhase(t, "response", res.GetTask(), blocked)
		wantNote(t, "response", res.GetTask(), legal)
		if res.GetRevision() <= before.Revision {
			t.Errorf("response revision = %d, want after %d", res.GetRevision(), before.Revision)
		}
		wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), blocked, legal)

		c = stack.Restart(t)

		wantStatus(t, "after restart", harness.TodayList(t, c), task.GetId(), blocked, legal)
	})

	// Edge case: carry-over is display-only, so an unfinished Blocked task carried into today
	// keeps its status and note.
	t.Run("carried over into today", func(t *testing.T) {
		c := harness.NewClient(t)
		task := harness.Add(t, c, seed, "Yesterday's", harness.DayOffset(-1))

		setPhaseNote(t, c, client, task.GetId(), blocked, legal)

		wantStatus(t, "today's snapshot (carried over)", harness.TodayList(t, c), task.GetId(), blocked, legal)
	})
}

// AC-4: SetStatusNote on a task in each status (To do, In progress, each waiting status, Blocked and Done) saves the note and leaves the status (and Done's completion time) unchanged.
func TestAC4_NoteOnAnyStatus(t *testing.T) {
	for _, p := range statuses {
		t.Run(p.String(), func(t *testing.T) {
			c := harness.NewClient(t)
			task := harness.Add(t, c, seed, "Task", nil)
			if p != todo {
				harness.SetPhase(t, c, seed, task.GetId(), p)
			}
			before := harness.TodayList(t, c)
			wantFixture(t, before, task.GetId(), p, "")
			old := before.Find(task.GetId())
			note := "A note on " + p.String()

			res := setStatusNote(t, c, client, task.GetId(), note)

			harness.WantPhase(t, "response", res.GetTask(), p)
			wantNote(t, "response", res.GetTask(), note)
			if res.GetRevision() <= before.Revision {
				t.Errorf("response revision = %d, want after %d", res.GetRevision(), before.Revision)
			}
			got := harness.TodayList(t, c).Task(t, task.GetId())
			harness.WantPhase(t, "snapshot", got, p)
			wantNote(t, "snapshot", got, note)
			if !proto.Equal(got.GetCompletedAt(), old.GetCompletedAt()) {
				t.Errorf("snapshot completed_at = %v, want unchanged %v", got.GetCompletedAt(), old.GetCompletedAt())
			}
			if got.GetTitle() != old.GetTitle() || got.GetNotes() != old.GetNotes() || got.GetRank() != old.GetRank() {
				t.Errorf("snapshot task = %v, want only the status note changed from %v", got, old)
			}
		})
	}
}

// AC-6: saving an empty or whitespace-only note, through SetStatusNote or SetPhase, leaves the task with no note.
func TestAC6_ClearTheNote(t *testing.T) {
	for _, note := range []string{"", " ", "  \t  "} {
		name := strconv.Quote(note)

		t.Run("SetStatusNote "+name, func(t *testing.T) {
			c := harness.NewClient(t)
			task := harness.Add(t, c, seed, "Task", nil)
			setPhaseNote(t, c, seed, task.GetId(), blocked, legal)
			wantFixture(t, harness.TodayList(t, c), task.GetId(), blocked, legal)

			res := setStatusNote(t, c, client, task.GetId(), note)

			harness.WantPhase(t, "response", res.GetTask(), blocked)
			wantNote(t, "response", res.GetTask(), "")
			wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), blocked, "")
		})

		t.Run("SetPhase on the same status "+name, func(t *testing.T) {
			c := harness.NewClient(t)
			task := harness.Add(t, c, seed, "Task", nil)
			setPhaseNote(t, c, seed, task.GetId(), blocked, legal)
			wantFixture(t, harness.TodayList(t, c), task.GetId(), blocked, legal)

			res := setPhaseNote(t, c, client, task.GetId(), blocked, note)

			harness.WantPhase(t, "response", res.GetTask(), blocked)
			wantNote(t, "response", res.GetTask(), "")
			wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), blocked, "")
		})

		t.Run("SetPhase to Blocked "+name, func(t *testing.T) {
			c := harness.NewClient(t)
			task := harness.Add(t, c, seed, "Task", nil)

			res := setPhaseNote(t, c, client, task.GetId(), blocked, note)

			harness.WantPhase(t, "response", res.GetTask(), blocked)
			wantNote(t, "response", res.GetTask(), "")
			wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), blocked, "")
		})
	}
}

// AC-7: a note of 201 code points (also with astral or combining characters, and counted as sent, before trimming) or with a line break fails with INVALID_ARGUMENT through both intents and changes nothing; 200 code points are accepted; leading and trailing spaces are trimmed.
func TestAC7_LengthAndTrimming(t *testing.T) {
	const emoji = "\U0001F600" // one code point; four UTF-8 bytes, two UTF-16 units
	const combining = "é"     // two code points, one grapheme
	invalid := []struct{ name, note string }{
		{"201 ASCII code points", strings.Repeat("a", 201)},
		{"201 astral code points", strings.Repeat(emoji, 201)},
		{"201 code points with combining marks", strings.Repeat(combining, 100) + "a"},
		{"201 code points as sent, 200 once trimmed", " " + strings.Repeat("a", 200)},
		{`line break \n`, "Legal\nsign-off"},
		{`line break \r`, "Legal\rsign-off"},
		{`line break \r\n`, "Legal\r\nsign-off"},
		{`line break \v`, "Legal\vsign-off"},
		{`line break \f`, "Legal\fsign-off"},
		{"line break U+0085", "Legal\u0085sign-off"},
		{"line break U+2028", "Legal sign-off"},
		{"line break U+2029", "Legal sign-off"},
		{`trailing \n`, "Legal sign-off\n"},
	}
	valid := []struct{ name, note string }{
		{"200 ASCII code points", strings.Repeat("a", 200)},
		{"200 astral code points", strings.Repeat(emoji, 200)},
		{"200 code points with combining marks", strings.Repeat(combining, 100)},
	}

	c := harness.NewClient(t)
	task := harness.Add(t, c, seed, "Task", nil)
	setPhaseNote(t, c, seed, task.GetId(), review, ana)
	wantFixture(t, harness.TodayList(t, c), task.GetId(), review, ana)

	for _, tt := range invalid {
		t.Run("SetStatusNote "+tt.name, func(t *testing.T) {
			before := harness.TodayList(t, c)
			_, err := setStatusNoteErr(c, client, task.GetId(), tt.note)
			harness.WantCode(t, tt.name, err, connect.CodeInvalidArgument)
			wantUnchanged(t, "the failed call", before, harness.TodayList(t, c))
		})
		t.Run("SetPhase "+tt.name, func(t *testing.T) {
			before := harness.TodayList(t, c)
			_, err := setPhaseNoteErr(c, client, task.GetId(), blocked, tt.note)
			harness.WantCode(t, tt.name, err, connect.CodeInvalidArgument)
			wantUnchanged(t, "the failed call", before, harness.TodayList(t, c))
		})
	}

	for _, tt := range valid {
		t.Run("SetStatusNote "+tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			task := harness.Add(t, c, seed, "Task", nil)
			res := setStatusNote(t, c, client, task.GetId(), tt.note)
			wantNote(t, "response", res.GetTask(), tt.note)
			wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), todo, tt.note)
		})
		t.Run("SetPhase "+tt.name, func(t *testing.T) {
			c := harness.NewClient(t)
			task := harness.Add(t, c, seed, "Task", nil)
			res := setPhaseNote(t, c, client, task.GetId(), blocked, tt.note)
			wantNote(t, "response", res.GetTask(), tt.note)
			wantStatus(t, "snapshot", harness.TodayList(t, c), task.GetId(), blocked, tt.note)
		})
	}

	for _, intent := range []string{"SetStatusNote", "SetPhase"} {
		t.Run(intent+" trims", func(t *testing.T) {
			c := harness.NewClient(t)
			task := harness.Add(t, c, seed, "Task", nil)
			var got *dayplanv1.Task
			if intent == "SetStatusNote" {
				got = setStatusNote(t, c, client, task.GetId(), "  Legal sign-off \t").GetTask()
			} else {
				got = setPhaseNote(t, c, client, task.GetId(), blocked, "  Legal sign-off \t").GetTask()
			}
			wantNote(t, "response", got, legal)
			wantNote(t, "snapshot", harness.TodayList(t, c).Task(t, task.GetId()), legal)
		})
	}
}
