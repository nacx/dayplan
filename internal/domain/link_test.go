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
	"fmt"
	"testing"
)

func TestPairOf(t *testing.T) {
	tests := []struct {
		name string
		a, b ID
		want Pair
	}{
		{"ordered", "a", "b", Pair{"a", "b"}},
		{"reversed", "b", "a", Pair{"a", "b"}},
		{"uuids", "f0000000-0000-0000-0000-000000000000", "10000000-0000-0000-0000-000000000000", Pair{
			"10000000-0000-0000-0000-000000000000", "f0000000-0000-0000-0000-000000000000",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PairOf(tt.a, tt.b); got != tt.want {
				t.Errorf("PairOf(%s, %s) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
	// Both directions and both kinds of a link share one pair.
	l1 := Link{Prereq: "x", Dependent: "y", Kind: LinkBlocks}
	l2 := Link{Prereq: "y", Dependent: "x", Kind: LinkDependsOn}
	if l1.Pair() != l2.Pair() {
		t.Errorf("Pair: %v != %v", l1.Pair(), l2.Pair())
	}
}

func TestLinkRole(t *testing.T) {
	blocks := Link{Prereq: "p", Dependent: "d", Kind: LinkBlocks}
	dependsOn := Link{Prereq: "p", Dependent: "d", Kind: LinkDependsOn}
	tests := []struct {
		name      string
		link      Link
		id        ID
		wantRole  LinkRole
		wantOther ID
		wantOK    bool
	}{
		{"blocked by", blocks, "d", RoleBlockedBy, "p", true},
		{"blocks", blocks, "p", RoleBlocks, "d", true},
		{"depends on", dependsOn, "d", RoleDependsOn, "p", true},
		{"needed by", dependsOn, "p", RoleNeededBy, "d", true},
		{"not an end", blocks, "x", 0, "", false},
		{"invalid kind", Link{Prereq: "p", Dependent: "d"}, "d", 0, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			role, other, ok := tt.link.Role(tt.id)
			if role != tt.wantRole || other != tt.wantOther || ok != tt.wantOK {
				t.Errorf("Role(%s) = %v, %q, %v; want %v, %q, %v", tt.id, role, other, ok, tt.wantRole, tt.wantOther, tt.wantOK)
			}
		})
	}
}

// graph is an adjacency list (prerequisite → dependents) for Reaches.
type graph map[ID][]ID

func (g graph) next(id ID) []ID { return g[id] }

func TestReaches(t *testing.T) {
	chain := graph{}
	for i := range 10_000 {
		chain[ID(fmt.Sprint(i))] = []ID{ID(fmt.Sprint(i + 1))}
	}
	// a → b → d, a → c → d, d → e: a diamond with a tail.
	diamond := graph{"a": {"b", "c"}, "b": {"d"}, "c": {"d"}, "d": {"e"}}
	cyclic := graph{"a": {"b"}, "b": {"c"}, "c": {"a"}}
	tests := []struct {
		name     string
		g        graph
		from, to ID
		want     bool
	}{
		{"itself", graph{}, "a", "a", true},
		{"no edges", graph{}, "a", "b", false},
		{"direct", graph{"a": {"b"}}, "a", "b", true},
		{"against the direction", graph{"a": {"b"}}, "b", "a", false},
		{"long chain", chain, "0", "10000", true},
		{"long chain backwards", chain, "10000", "0", false},
		{"diamond tail", diamond, "a", "e", true},
		{"diamond side", diamond, "b", "c", false},
		{"diamond join", diamond, "c", "d", true},
		{"through a cycle", cyclic, "b", "a", true},
		{"cycle without target", cyclic, "a", "z", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Reaches(tt.from, tt.to, tt.g.next); got != tt.want {
				t.Errorf("Reaches(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestReachesVisitsEachTaskOnce(t *testing.T) {
	// Layers of fully connected tasks: without visit tracking the paths grow exponentially.
	g := graph{}
	const layers, width = 30, 4
	id := func(l, i int) ID { return ID(fmt.Sprintf("%d.%d", l, i)) }
	for l := range layers - 1 {
		for i := range width {
			for j := range width {
				g[id(l, i)] = append(g[id(l, i)], id(l+1, j))
			}
		}
	}
	calls := 0
	next := func(n ID) []ID { calls++; return g[n] }
	if Reaches(id(0, 0), "missing", next) {
		t.Fatal("Reaches found a missing task")
	}
	if want := 1 + (layers-1)*width; calls != want {
		t.Errorf("next called %d times, want %d", calls, want)
	}
}

func TestBlocked(t *testing.T) {
	done := map[ID]bool{"done": true}
	isDone := func(id ID) bool { return done[id] }
	tests := []struct {
		name  string
		links []Link
		want  bool
	}{
		{"no links", nil, false},
		{"unfinished blocker", []Link{{Prereq: "open", Dependent: "t", Kind: LinkBlocks}}, true},
		{"done blocker", []Link{{Prereq: "done", Dependent: "t", Kind: LinkBlocks}}, false},
		{"one of two blockers done", []Link{
			{Prereq: "done", Dependent: "t", Kind: LinkBlocks},
			{Prereq: "open", Dependent: "t", Kind: LinkBlocks},
		}, true},
		{"both blockers done", []Link{
			{Prereq: "done", Dependent: "t", Kind: LinkBlocks},
			{Prereq: "done", Dependent: "t", Kind: LinkBlocks},
		}, false},
		{"soft link never blocks", []Link{{Prereq: "open", Dependent: "t", Kind: LinkDependsOn}}, false},
		{"blocking others doesn't block", []Link{{Prereq: "t", Dependent: "open", Kind: LinkBlocks}}, false},
		{"other tasks' links ignored", []Link{{Prereq: "open", Dependent: "x", Kind: LinkBlocks}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Blocked("t", tt.links, isDone); got != tt.want {
				t.Errorf("Blocked = %v, want %v", got, tt.want)
			}
		})
	}
}
