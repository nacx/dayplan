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
	"maps"
	"slices"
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
