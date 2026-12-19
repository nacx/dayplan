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
	"maps"
	"slices"
	"strings"
	"testing"
	"time"
)

func groupDay(t *testing.T, s string) Day {
	t.Helper()
	d, err := ParseDay(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func groupTask(t *testing.T) Task {
	return Task{
		ID: "t1", ParentID: "p1", Day: groupDay(t, "2026-12-01"), Rank: "m", Title: "Buy \"milk\"",
		Notes: "line\n<b>", Priority: PriorityHigh, Phase: PhaseDone, PostponeCount: 2,
		CreatedAt: time.UnixMilli(1_000), UpdatedAt: time.UnixMilli(9_999), CompletedAt: time.UnixMilli(2_000),
		Collapsed: true, CompletedWithParent: true, SeriesID: "s1", StatusNote: "ok", ReopenPhase: PhaseDoing,
	}
}

func asStrings(m map[Group][]byte) map[Group]string {
	out := map[Group]string{}
	for g, b := range m {
		out[g] = string(b)
	}
	return out
}

// The V1 bytes are a contract between replicas: these goldens must never change.
func TestGroupsV1Golden(t *testing.T) {
	tests := []struct {
		name string
		got  map[Group][]byte
		want map[Group]string
	}{
		{"task", TaskGroupsV1(groupTask(t), true), map[Group]string{
			GroupAlive:     `{"alive":true,"created_at":1000}`,
			GroupPosition:  `{"day":"2026-12-01","parent":"p1","rank":"m","postpone_count":2}`,
			GroupStatus:    `{"phase":2,"completed_at":2000,"completed_with_parent":true,"reopen_phase":1,"status_note":"ok"}`,
			GroupTitle:     `{"title":"Buy \"milk\""}`,
			GroupNotes:     `{"notes":"line\n\u003cb\u003e"}`,
			GroupPriority:  `{"priority":3}`,
			GroupCollapsed: `{"collapsed":true}`,
			GroupSeries:    `{"series":"s1"}`,
		}},
		{"deleted plain task", TaskGroupsV1(Task{
			ID: "t2", Day: groupDay(t, "2026-01-02"), Rank: "a",
			CreatedAt: time.UnixMilli(5), Phase: PhaseTodo, ReopenPhase: PhaseTodo,
		}, false), map[Group]string{
			GroupAlive:     `{"alive":false,"created_at":5}`,
			GroupPosition:  `{"day":"2026-01-02","parent":"","rank":"a","postpone_count":0}`,
			GroupStatus:    `{"phase":0,"completed_at":0,"completed_with_parent":false,"reopen_phase":0,"status_note":""}`,
			GroupTitle:     `{"title":""}`,
			GroupNotes:     `{"notes":""}`,
			GroupPriority:  `{"priority":0}`,
			GroupCollapsed: `{"collapsed":false}`,
			GroupSeries:    `{"series":""}`,
		}},
		{"blocks link", LinkGroupsV1(Link{Prereq: "b", Dependent: "a", Kind: LinkBlocks}, true), map[Group]string{
			GroupLink: `{"present":true,"kind":"blocks","prereq":"b"}`,
		}},
		{"unlinked depends-on", LinkGroupsV1(Link{Prereq: "a", Dependent: "b", Kind: LinkDependsOn}, false), map[Group]string{
			GroupLink: `{"present":false,"kind":"depends_on","prereq":"a"}`,
		}},
		{"series", SeriesGroupsV1(Series{
			ID: "s1", Rule: Rule{Cadence: CadenceWeekly, Weekdays: 0b0100010},
			Anchor: groupDay(t, "2026-12-01"), Open: "t1",
		}, true), map[Group]string{
			GroupPresent: `{"present":true}`,
			GroupRule:    `{"cadence":3,"weekdays":34,"n":0,"day_of_month":0,"anchor":"2026-12-01"}`,
			GroupOpen:    `{"open":"t1"}`,
		}},
		{"stopped series", SeriesGroupsV1(Series{
			ID: "s2", Rule: Rule{Cadence: CadenceMonthly, DayOfMonth: 15},
			Anchor: groupDay(t, "2026-11-15"),
		}, false), map[Group]string{
			GroupPresent: `{"present":false}`,
			GroupRule:    `{"cadence":6,"weekdays":0,"n":0,"day_of_month":15,"anchor":"2026-11-15"}`,
			GroupOpen:    `{"open":""}`,
		}},
		{"reminder", ReminderGroupsV1(Reminder{Task: "t1", At: time.UnixMilli(1_764_576_000_000)}, true), map[Group]string{
			GroupReminder: `{"present":true,"at":1764576000000}`,
		}},
		{"consumed reminder", ReminderGroupsV1(Reminder{Task: "t1", At: time.UnixMilli(60_000)}, false), map[Group]string{
			GroupReminder: `{"present":false,"at":60000}`,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := asStrings(tt.got)
			if !maps.Equal(got, tt.want) {
				for _, g := range slices.Sorted(maps.Keys(tt.want)) {
					if got[g] != tt.want[g] {
						t.Errorf("%s:\n got %s\nwant %s", g, got[g], tt.want[g])
					}
				}
				for g := range got {
					if _, ok := tt.want[g]; !ok {
						t.Errorf("unexpected group %s", g)
					}
				}
			}
		})
	}
}

// Every task field belongs to exactly one group (except UpdatedAt, which isn't synced, and ID,
// which is the entity), so changing it changes that group's bytes and no other's.
func TestTaskGroupsV1FieldOwnership(t *testing.T) {
	tests := []struct {
		field string
		group Group // "" = no group
		edit  func(*Task)
	}{
		{"CreatedAt", GroupAlive, func(x *Task) { x.CreatedAt = x.CreatedAt.Add(time.Second) }},
		{"Day", GroupPosition, func(x *Task) { x.Day = groupDay(t, "2026-12-02") }},
		{"ParentID", GroupPosition, func(x *Task) { x.ParentID = "" }},
		{"Rank", GroupPosition, func(x *Task) { x.Rank = "n" }},
		{"PostponeCount", GroupPosition, func(x *Task) { x.PostponeCount++ }},
		{"Phase", GroupStatus, func(x *Task) { x.Phase = PhaseTodo }},
		{"CompletedAt", GroupStatus, func(x *Task) { x.CompletedAt = time.Time{} }},
		{"CompletedWithParent", GroupStatus, func(x *Task) { x.CompletedWithParent = false }},
		{"ReopenPhase", GroupStatus, func(x *Task) { x.ReopenPhase = PhaseTodo }},
		{"StatusNote", GroupStatus, func(x *Task) { x.StatusNote = "" }},
		{"Title", GroupTitle, func(x *Task) { x.Title = "x" }},
		{"Notes", GroupNotes, func(x *Task) { x.Notes = "x" }},
		{"Priority", GroupPriority, func(x *Task) { x.Priority = PriorityLow }},
		{"Collapsed", GroupCollapsed, func(x *Task) { x.Collapsed = false }},
		{"SeriesID", GroupSeries, func(x *Task) { x.SeriesID = "" }},
		{"UpdatedAt", "", func(x *Task) { x.UpdatedAt = x.UpdatedAt.Add(time.Hour) }},
	}
	base := TaskGroupsV1(groupTask(t), true)
	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			x := groupTask(t)
			tt.edit(&x)
			got := TaskGroupsV1(x, true)
			for g, b := range base {
				if changed := string(got[g]) != string(b); changed != (g == tt.group) {
					t.Errorf("group %s changed = %v", g, changed)
				}
			}
		})
	}
	if string(TaskGroupsV1(groupTask(t), false)[GroupAlive]) == string(base[GroupAlive]) {
		t.Error("alive=false encodes like alive=true")
	}
}

// Decoding a task's V1 groups and applying them onto an empty task with its ID gives the task
// back (UpdatedAt isn't synced).
func TestTaskGroupsV1RoundTrip(t *testing.T) {
	want := groupTask(t)
	want.UpdatedAt = time.Time{}
	groups := TaskGroupsV1(want, true)
	got := Task{ID: want.ID}
	alive, created, err := DecodeAliveV1(groups[GroupAlive])
	if err != nil || !alive {
		t.Fatalf("DecodeAliveV1 = %v, %v", alive, err)
	}
	got.CreatedAt = created
	for _, g := range slices.Sorted(maps.Keys(groups)) {
		if g == GroupAlive {
			continue
		}
		if got, err = ApplyTaskGroupV1(got, g, groups[g]); err != nil {
			t.Fatalf("ApplyTaskGroupV1(%s): %v", g, err)
		}
	}
	if !got.CreatedAt.Equal(want.CreatedAt) || !got.CompletedAt.Equal(want.CompletedAt) {
		t.Errorf("times = %v, %v, want %v, %v", got.CreatedAt, got.CompletedAt, want.CreatedAt, want.CompletedAt)
	}
	got.CreatedAt, got.CompletedAt, want.CreatedAt, want.CompletedAt = time.Time{}, time.Time{}, time.Time{}, time.Time{}
	if got != want {
		t.Errorf("round trip = %+v\nwant %+v", got, want)
	}
}

func TestOtherGroupsV1RoundTrip(t *testing.T) {
	l := Link{Prereq: "b", Dependent: "a", Kind: LinkBlocks}
	if got, present, err := DecodeLinkV1("a/b", LinkGroupsV1(l, true)[GroupLink]); err != nil || !present || got != l {
		t.Errorf("DecodeLinkV1 = %+v, %v, %v, want %+v present", got, present, err, l)
	}
	sr := Series{ID: "s1", Rule: Rule{Cadence: CadenceWeekly, Weekdays: 0b0100010}, Anchor: groupDay(t, "2026-12-01"), Open: "t1"}
	gs := SeriesGroupsV1(sr, false)
	got := Series{ID: "s1"}
	var err error
	for _, g := range []Group{GroupRule, GroupOpen} {
		if got, err = ApplySeriesGroupV1(got, g, gs[g]); err != nil {
			t.Fatalf("ApplySeriesGroupV1(%s): %v", g, err)
		}
	}
	if got != sr {
		t.Errorf("series round trip = %+v, want %+v", got, sr)
	}
	if present, err := DecodePresentV1(gs[GroupPresent]); err != nil || present {
		t.Errorf("DecodePresentV1 = %v, %v, want false", present, err)
	}
	r := Reminder{Task: "t1", At: time.UnixMilli(1_764_576_000_000)}
	if gotR, present, err := DecodeReminderV1("t1", ReminderGroupsV1(r, true)[GroupReminder]); err != nil || !present || !gotR.At.Equal(r.At) || gotR.Task != r.Task {
		t.Errorf("DecodeReminderV1 = %+v, %v, %v, want %+v present", gotR, present, err, r)
	}
}

// A value a local write of schema 1 could not have produced is ErrInvalidGroup (AC-16).
func TestGroupsV1RejectMalformed(t *testing.T) {
	task := func(g Group, v string) func() error {
		return func() error { _, err := ApplyTaskGroupV1(Task{ID: "t1"}, g, []byte(v)); return err }
	}
	tests := []struct {
		name string
		do   func() error
	}{
		{"unknown field", task(GroupTitle, `{"title":"a","x":1}`)},
		{"missing field", task(GroupPosition, `{"day":"2026-12-01","parent":"","rank":"m"}`)},
		{"trailing space", task(GroupPriority, `{"priority":1 }`)},
		{"key order", task(GroupPosition, `{"parent":"","day":"2026-12-01","rank":"m","postpone_count":0}`)},
		{"spacing", task(GroupTitle, `{ "title":"a"}`)},
		{"trailing data", task(GroupTitle, `{"title":"a"}{}`)},
		{"not an object", task(GroupTitle, `"a"`)},
		{"non-canonical escape", task(GroupNotes, `{"notes":"<b>"}`)},
		{"bad day", task(GroupPosition, `{"day":"2026-13-01","parent":"","rank":"m","postpone_count":0}`)},
		{"empty rank", task(GroupPosition, `{"day":"2026-12-01","parent":"","rank":"","postpone_count":0}`)},
		{"own parent", task(GroupPosition, `{"day":"2026-12-01","parent":"t1","rank":"m","postpone_count":0}`)},
		{"negative postpone count", task(GroupPosition, `{"day":"2026-12-01","parent":"","rank":"m","postpone_count":-1}`)},
		{"empty title", task(GroupTitle, `{"title":""}`)},
		{"untrimmed title", task(GroupTitle, `{"title":" a"}`)},
		{"title over the limit", task(GroupTitle, `{"title":"`+strings.Repeat("a", MaxTitleLen+1)+`"}`)},
		{"unknown phase", task(GroupStatus, `{"phase":99,"completed_at":0,"completed_with_parent":false,"reopen_phase":0,"status_note":""}`)},
		{"reopen phase done", task(GroupStatus, `{"phase":0,"completed_at":0,"completed_with_parent":false,"reopen_phase":2,"status_note":""}`)},
		{"two-line status note", task(GroupStatus, `{"phase":0,"completed_at":0,"completed_with_parent":false,"reopen_phase":0,"status_note":"a\nb"}`)},
		{"unknown priority", task(GroupPriority, `{"priority":9}`)},
		{"fractional priority", task(GroupPriority, `{"priority":1.5}`)},
		{"alive through ApplyTaskGroupV1", task(GroupAlive, `{"alive":true,"created_at":1}`)},
		{"unknown task group", task("color", `{"color":"red"}`)},
		{"alive missing created_at", func() error { _, _, err := DecodeAliveV1([]byte(`{"alive":true}`)); return err }},
		{"link prereq not an end", func() error {
			_, _, err := DecodeLinkV1("a/b", []byte(`{"present":true,"kind":"blocks","prereq":"c"}`))
			return err
		}},
		{"link unknown kind", func() error {
			_, _, err := DecodeLinkV1("a/b", []byte(`{"present":true,"kind":"follows","prereq":"a"}`))
			return err
		}},
		{"link ID out of order", func() error {
			_, _, err := DecodeLinkV1("b/a", []byte(`{"present":true,"kind":"blocks","prereq":"a"}`))
			return err
		}},
		{"self link ID", func() error {
			_, _, err := DecodeLinkV1("a/a", []byte(`{"present":true,"kind":"blocks","prereq":"a"}`))
			return err
		}},
		{"link ID without a pair", func() error {
			_, _, err := DecodeLinkV1("a", []byte(`{"present":true,"kind":"blocks","prereq":"a"}`))
			return err
		}},
		{"invalid rule", func() error {
			_, err := ApplySeriesGroupV1(Series{}, GroupRule, []byte(`{"cadence":3,"weekdays":0,"n":0,"day_of_month":0,"anchor":"2026-12-01"}`))
			return err
		}},
		{"reminder off the minute", func() error {
			_, _, err := DecodeReminderV1("t1", []byte(`{"present":true,"at":60001}`))
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.do(); !errors.Is(err, ErrInvalidGroup) {
				t.Errorf("error = %v, want ErrInvalidGroup", err)
			}
		})
	}
}

func TestKnownGroup(t *testing.T) {
	for e, gs := range knownV1 {
		for _, g := range gs {
			if !KnownGroup(e, g) {
				t.Errorf("KnownGroup(%s, %s) = false", e, g)
			}
		}
	}
	for _, c := range []struct {
		e Entity
		g Group
	}{{EntityTask, GroupLink}, {EntityLink, GroupTitle}, {"label", GroupTitle}, {EntityTask, "color"}} {
		if KnownGroup(c.e, c.g) {
			t.Errorf("KnownGroup(%s, %s) = true", c.e, c.g)
		}
	}
}

// MaxGroupValue holds the largest value any group of a valid task encodes to: every field at its
// longest, of the characters encodeV1 escapes widest.
func TestMaxGroupValueHoldsEveryValidTask(t *testing.T) {
	for _, wide := range []string{"<", "\x01", "\u2028", "\xff"} {
		task := Task{
			ID: "00000000-0000-4000-8000-000000000001", Day: NewDay(2026, 12, 19), Rank: "m",
			Title:      strings.Repeat(wide, MaxTitleLen),
			Notes:      strings.Repeat(wide, MaxNotesLen),
			StatusNote: strings.Repeat(wide, MaxStatusNoteLen),
		}
		longest := 0
		for g, v := range TaskGroupsV1(task, true) {
			if len(v) > MaxGroupValue {
				t.Errorf("%q: group %s encodes to %d bytes, over MaxGroupValue %d", wide, g, len(v), MaxGroupValue)
			}
			longest = max(longest, len(v))
		}
		if wide == "<" && longest != MaxGroupValue {
			t.Errorf("notes of '<' encode to %d bytes, want exactly MaxGroupValue %d (the bound is tight)", longest, MaxGroupValue)
		}
	}
}
