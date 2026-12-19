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

import (
	"errors"
	"strings"
	"testing"
)

func TestCheckTask(t *testing.T) {
	valid := Task{ID: "t", Day: NewDay(2026, 12, 1), Rank: "m", Title: "Write"}
	tests := []struct {
		name   string
		change func(*Task)
		ok     bool
	}{
		{"valid", func(*Task) {}, true},
		{"subtask", func(t *Task) { t.ParentID = "p" }, true},
		{"full fields", func(t *Task) {
			t.Notes, t.StatusNote, t.Priority, t.Phase, t.ReopenPhase, t.PostponeCount = "n", "waiting", PriorityHigh, PhaseDone, PhaseDoing, 3
		}, true},
		{"last day", func(t *Task) { t.Day = LastDay }, true},
		{"title at the limit", func(t *Task) { t.Title = strings.Repeat("é", MaxTitleLen) }, true},
		{"no ID", func(t *Task) { t.ID = "" }, false},
		{"own parent", func(t *Task) { t.ParentID = t.ID }, false},
		{"zero day", func(t *Task) { t.Day = Day{} }, false},
		{"empty rank", func(t *Task) { t.Rank = "" }, false},
		{"rank ending in the lowest digit", func(t *Task) { t.Rank = "m0" }, false},
		{"rank with a foreign digit", func(t *Task) { t.Rank = "m!" }, false},
		{"empty title", func(t *Task) { t.Title = "" }, false},
		{"untrimmed title", func(t *Task) { t.Title = " Write" }, false},
		{"title over the limit", func(t *Task) { t.Title = strings.Repeat("a", MaxTitleLen+1) }, false},
		{"notes over the limit", func(t *Task) { t.Notes = strings.Repeat("a", MaxNotesLen+1) }, false},
		{"status note over the limit", func(t *Task) { t.StatusNote = strings.Repeat("a", MaxStatusNoteLen+1) }, false},
		{"two-line status note", func(t *Task) { t.StatusNote = "a\nb" }, false},
		{"untrimmed status note", func(t *Task) { t.StatusNote = "a " }, false},
		{"unknown priority", func(t *Task) { t.Priority = PriorityHigh + 1 }, false},
		{"unknown phase", func(t *Task) { t.Phase = PhaseBlocked + 1 }, false},
		{"reopen phase done", func(t *Task) { t.ReopenPhase = PhaseDone }, false},
		{"negative postpone count", func(t *Task) { t.PostponeCount = -1 }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := valid
			tt.change(&task)
			err := CheckTask(task)
			if tt.ok && err != nil {
				t.Errorf("CheckTask() = %v, want nil", err)
			}
			if !tt.ok && !errors.Is(err, ErrInvalidTask) {
				t.Errorf("CheckTask() = %v, want ErrInvalidTask", err)
			}
		})
	}
}

func TestLinkKindV1RoundTrip(t *testing.T) {
	for _, k := range []LinkKind{LinkBlocks, LinkDependsOn} {
		name, ok := LinkKindV1(k)
		if !ok {
			t.Fatalf("LinkKindV1(%d) has no name", k)
		}
		if got, ok := ParseLinkKindV1(name); !ok || got != k {
			t.Errorf("ParseLinkKindV1(%q) = %d, %v, want %d", name, got, ok, k)
		}
	}
	if _, ok := ParseLinkKindV1("follows"); ok {
		t.Error(`ParseLinkKindV1("follows") is ok, want unknown`)
	}
}
