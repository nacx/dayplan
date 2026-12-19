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
	"testing"
)

func TestIgnoredParents(t *testing.T) {
	d1, d2 := NewDay(2026, 12, 1), NewDay(2026, 12, 2)
	task := func(id, parent ID, day Day) Task { return Task{ID: id, ParentID: parent, Day: day} }
	tests := []struct {
		name  string
		tasks []Task
		stamp map[ID]int64 // position stamp walls; absent = zero stamp
		want  []ID
	}{
		{"valid tree", []Task{task("p", "", d1), task("a", "p", d1), task("b", "p", d1)}, nil, nil},
		{"two-cycle, a newer", []Task{task("a", "b", d1), task("b", "a", d1)}, map[ID]int64{"a": 2, "b": 1}, []ID{"a"}},
		{"two-cycle, b newer", []Task{task("a", "b", d1), task("b", "a", d1)}, map[ID]int64{"a": 1, "b": 2}, []ID{"b"}},
		{"three-cycle", []Task{task("a", "b", d1), task("b", "c", d1), task("c", "a", d1)}, map[ID]int64{"a": 1, "b": 2, "c": 3}, []ID{"b", "c"}},
		{"second level, the lower nesting newer", []Task{task("a", "b", d1), task("b", "c", d1), task("c", "", d1)}, map[ID]int64{"a": 2, "b": 1}, []ID{"a"}},
		{"second level, the upper nesting newer", []Task{task("a", "b", d1), task("b", "c", d1), task("c", "", d1)}, map[ID]int64{"a": 1, "b": 2}, []ID{"b"}},
		{"parent missing", []Task{task("a", "gone", d1)}, nil, []ID{"a"}},
		{"parent on another day", []Task{task("p", "", d2), task("a", "p", d1)}, nil, []ID{"a"}},
		{"own parent", []Task{task("a", "a", d1)}, nil, []ID{"a"}},
		{"stamp tie broken by ID", []Task{task("a", "b", d1), task("b", "a", d1)}, map[ID]int64{"a": 1, "b": 1}, []ID{"b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tasks := map[ID]Task{}
			for _, x := range tt.tasks {
				tasks[x.ID] = x
			}
			got := IgnoredParents(tasks, func(id ID) Stamp { return Stamp{Wall: tt.stamp[id]} })
			want := map[ID]bool{}
			for _, id := range tt.want {
				want[id] = true
			}
			if len(got) != len(want) || !maps.Equal(got, want) && len(want) > 0 {
				t.Errorf("IgnoredParents = %v, want %v", got, want)
			}
		})
	}
}

func TestAbsentLinks(t *testing.T) {
	blocks := func(p, d ID) Link { return Link{Prereq: p, Dependent: d, Kind: LinkBlocks} }
	tests := []struct {
		name  string
		links []Link
		stamp map[string]int64 // by PairID
		want  []Pair
	}{
		{"chain", []Link{blocks("a", "b"), blocks("b", "c")}, nil, nil},
		{
			"three-cycle",
			[]Link{blocks("a", "b"), blocks("b", "c"), blocks("c", "a")},
			map[string]int64{"a/b": 1, "b/c": 3, "a/c": 2},
			[]Pair{PairOf("b", "c")},
		},
		{
			"soft links don't count",
			[]Link{blocks("a", "b"), blocks("b", "c"), {Prereq: "c", Dependent: "a", Kind: LinkDependsOn}},
			nil, nil,
		},
		{
			"overlapping cycles",
			[]Link{blocks("a", "b"), blocks("b", "c"), blocks("c", "a"), blocks("c", "d"), blocks("d", "b")},
			map[string]int64{"a/b": 1, "b/c": 2, "a/c": 3, "c/d": 4, "b/d": 5},
			[]Pair{PairOf("c", "a"), PairOf("d", "b")},
		},
		{
			"stamp tie broken by pair",
			[]Link{blocks("a", "b"), blocks("b", "c"), blocks("c", "a")},
			nil,
			[]Pair{PairOf("b", "c")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AbsentLinks(tt.links, func(p Pair) Stamp { return Stamp{Wall: tt.stamp[PairID(p)]} })
			want := map[Pair]bool{}
			for _, p := range tt.want {
				want[p] = true
			}
			if len(got) != len(want) || len(want) > 0 && !maps.Equal(got, want) {
				t.Errorf("AbsentLinks = %v, want %v", got, want)
			}
		})
	}
}
