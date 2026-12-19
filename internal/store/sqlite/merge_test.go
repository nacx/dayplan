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

package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

// remoteReplica is the replica the merge tests' writes come from.
const remoteReplica = "00000000-0000-4000-8000-00000000000r"

// at is a remote stamp n ms after syncNow.
func at(n int64) domain.Stamp {
	return domain.Stamp{Wall: syncNow.UnixMilli() + n, Replica: remoteReplica}
}

// taskWrites returns every group of t as remote writes stamped st.
func taskWrites(t domain.Task, alive bool, st domain.Stamp) []core.GroupWrite {
	var ws []core.GroupWrite
	for g, v := range domain.TaskGroupsV1(t, alive) {
		ws = append(ws, core.GroupWrite{Entity: domain.EntityTask, ID: string(t.ID), Group: g, Value: v, Version: 1, Stamp: st})
	}
	return ws
}

// one returns the remote write of group g of t.
func one(t domain.Task, alive bool, g domain.Group, st domain.Stamp) core.GroupWrite {
	return core.GroupWrite{Entity: domain.EntityTask, ID: string(t.ID), Group: g, Value: domain.TaskGroupsV1(t, alive)[g], Version: 1, Stamp: st}
}

func merge(t *testing.T, s *Store, ws ...core.GroupWrite) core.Merged {
	t.Helper()
	m, err := s.Merge(context.Background(), ws)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func loadTask(t *testing.T, s *Store, id domain.ID) (domain.Task, bool) {
	t.Helper()
	ts, err := s.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range ts {
		if x.ID == id {
			return x, true
		}
	}
	return domain.Task{}, false
}

// A newer write replaces the value and stamp; an older or equal one is ignored; nothing reaches
// the outbox; the clock moves past what it received.
func TestMergeLastWriterWins(t *testing.T) {
	s, _, _ := openSync(t)
	a := syncTask("a")
	m := merge(t, s, taskWrites(a, true, at(10))...)
	if len(m.Mutation.Upsert) != 1 || m.Won != 8 || m.Received != 8 {
		t.Fatalf("first merge = %+v, want task a upserted, 8 writes won", m)
	}
	if got := m.Stamps[core.GroupKey{Entity: domain.EntityTask, ID: "a", Group: domain.GroupPosition}]; got != at(10) {
		t.Errorf("position stamp %+v, want %+v", got, at(10))
	}
	renamed := a
	renamed.Title = "newer"
	merge(t, s, one(renamed, true, domain.GroupTitle, at(20)))
	older := a
	older.Title = "older"
	m = merge(t, s, one(older, true, domain.GroupTitle, at(15)), one(renamed, true, domain.GroupTitle, at(20)))
	if m.Ignored != 2 || m.Won != 0 || len(m.Changed) != 0 {
		t.Errorf("older and duplicate writes = %+v, want both ignored, nothing changed", m)
	}
	if got, _ := loadTask(t, s, "a"); got.Title != "newer" {
		t.Errorf("title %q, want the newer write's", got.Title)
	}
	if ws := outbox(t, s); len(ws) != 0 {
		t.Errorf("merge wrote the outbox: %v", groupsOf(ws))
	}
	if last := s.LastStamp(); last.Wall < at(20).Wall {
		t.Errorf("clock %+v not past the received %+v", last, at(20))
	}
}

// A task's groups arriving before its alive group are held, then all land on its row; created_at
// comes from alive; a remote delete keeps the row; undelete brings it back.
func TestMergeMaterialisesAndDeletes(t *testing.T) {
	s, _, _ := openSync(t)
	a := syncTask("a")
	a.Notes, a.Priority, a.Phase, a.ReopenPhase = "notes", domain.PriorityHigh, domain.PhaseDoing, domain.PhaseTodo
	var early []core.GroupWrite
	for _, g := range []domain.Group{domain.GroupNotes, domain.GroupStatus, domain.GroupPriority, domain.GroupTitle, domain.GroupPosition} {
		early = append(early, one(a, true, g, at(1)))
	}
	m := merge(t, s, early...)
	if m.Held != 5 || len(m.Mutation.Upsert) != 0 || len(m.Changed) != 1 {
		t.Fatalf("early writes = %+v, want 5 held, no row", m)
	}
	if _, ok := loadTask(t, s, "a"); ok {
		t.Fatal("task a is visible before its alive group arrived")
	}
	m = merge(t, s, one(a, true, domain.GroupAlive, at(2)))
	got, ok := loadTask(t, s, "a")
	if !ok || got.Notes != "notes" || got.Priority != domain.PriorityHigh || got.Phase != domain.PhaseDoing || got.Title != a.Title {
		t.Fatalf("materialised task = %+v (live %v), want every early group applied", got, ok)
	}
	if !got.CreatedAt.Equal(a.CreatedAt) {
		t.Errorf("created_at %v, want alive's %v", got.CreatedAt, a.CreatedAt)
	}
	if got := m.Stamps[core.GroupKey{Entity: domain.EntityTask, ID: "a", Group: domain.GroupPosition}]; got != at(1) {
		t.Errorf("materialising batch reports position stamp %+v, want the held one %+v", got, at(1))
	}
	var held int
	if err := s.db.QueryRow("SELECT count(*) FROM sync_held").Scan(&held); err != nil || held != 0 {
		t.Errorf("%d held rows left (%v), want none", held, err)
	}

	m = merge(t, s, one(a, false, domain.GroupAlive, at(3)))
	if len(m.Mutation.Remove) != 1 || m.DeletedTasks["a"].Title != a.Title {
		t.Errorf("remote delete = %+v, want a removed with its values", m)
	}
	if _, ok := loadTask(t, s, "a"); ok {
		t.Error("task a still live after a remote delete")
	}
	merge(t, s, one(a, true, domain.GroupAlive, at(4)))
	if _, ok := loadTask(t, s, "a"); !ok {
		t.Error("task a not back after a remote undelete")
	}
}

// Two replicas that created the same derived task: the winning alive value's created_at wins.
func TestMergeAliveSetsCreatedAt(t *testing.T) {
	s, _, _ := openSync(t)
	a := syncTask("a")
	apply(t, s, core.Mutation{Insert: []domain.Task{a}})
	other := a
	other.CreatedAt = time.UnixMilli(5000)
	merge(t, s, one(other, true, domain.GroupAlive, at(1_000_000)))
	if got, _ := loadTask(t, s, "a"); !got.CreatedAt.Equal(other.CreatedAt) {
		t.Errorf("created_at %v, want the winning alive value's %v", got.CreatedAt, other.CreatedAt)
	}
}

// Links, reminders and series merge onto their rows, including tombstones and links to tasks
// this replica doesn't have.
func TestMergeSideEntities(t *testing.T) {
	s, _, _ := openSync(t)
	l := domain.Link{Prereq: "y", Dependent: "x", Kind: domain.LinkBlocks}
	r := domain.Reminder{Task: "x", At: syncNow.Add(time.Hour).Truncate(time.Minute)}
	sr := domain.Series{ID: "s", Rule: domain.Rule{Cadence: domain.CadenceDaily}, Anchor: domain.NewDay(2026, 12, 19), Open: "x"}
	var ws []core.GroupWrite
	for g, v := range domain.LinkGroupsV1(l, true) {
		ws = append(ws, core.GroupWrite{Entity: domain.EntityLink, ID: domain.PairID(l.Pair()), Group: g, Value: v, Version: 1, Stamp: at(1)})
	}
	for g, v := range domain.ReminderGroupsV1(r, true) {
		ws = append(ws, core.GroupWrite{Entity: domain.EntityReminder, ID: "x", Group: g, Value: v, Version: 1, Stamp: at(1)})
	}
	sg := domain.SeriesGroupsV1(sr, true)
	ws = append(ws, core.GroupWrite{Entity: domain.EntitySeries, ID: "s", Group: domain.GroupOpen, Value: sg[domain.GroupOpen], Version: 1, Stamp: at(1)})
	m := merge(t, s, ws...)
	if len(m.Mutation.LinkUpsert) != 1 || len(m.Mutation.ReminderUpsert) != 1 || len(m.Mutation.SeriesUpsert) != 0 {
		t.Fatalf("merge = %+v, want the link and reminder stored, the series waiting for its rule", m.Mutation)
	}
	ws = nil
	for _, g := range []domain.Group{domain.GroupPresent, domain.GroupRule} {
		ws = append(ws, core.GroupWrite{Entity: domain.EntitySeries, ID: "s", Group: g, Value: sg[g], Version: 1, Stamp: at(2)})
	}
	for g, v := range domain.LinkGroupsV1(l, false) {
		ws = append(ws, core.GroupWrite{Entity: domain.EntityLink, ID: domain.PairID(l.Pair()), Group: g, Value: v, Version: 1, Stamp: at(2)})
	}
	m = merge(t, s, ws...)
	if len(m.Mutation.SeriesUpsert) != 1 || m.Mutation.SeriesUpsert[0] != sr || len(m.Mutation.LinkRemove) != 1 {
		t.Errorf("merge = %+v, want series s with its open occurrence, the link removed", m.Mutation)
	}
	links, err := s.LoadLinks(context.Background())
	if err != nil || len(links) != 0 {
		t.Errorf("LoadLinks = %v, %v, want the tombstone skipped", links, err)
	}
}

// A failing merge changes nothing: no row, stamp, held value or clock move.
func TestMergeIsAllOrNothing(t *testing.T) {
	s, _, _ := openSync(t)
	bad := core.GroupWrite{Entity: domain.EntityTask, ID: "a", Group: domain.GroupTitle, Value: []byte(`{"title":""}`), Version: 1, Stamp: at(5)}
	a := syncTask("a")
	apply(t, s, core.Mutation{Insert: []domain.Task{a}})
	ackAll(t, s)
	before := s.LastStamp()
	if _, err := s.Merge(context.Background(), append(taskWrites(syncTask("b"), true, at(4)), bad)); err == nil {
		t.Fatal("Merge accepted an empty title")
	}
	if _, ok := loadTask(t, s, "b"); ok {
		t.Error("task b was stored by a failed merge")
	}
	if s.LastStamp() != before {
		t.Errorf("clock moved to %+v after a failed merge, want %+v", s.LastStamp(), before)
	}
	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM sync_stamps WHERE entity_id = 'b'").Scan(&n); err != nil || n != 0 {
		t.Errorf("%d stamps of b after a failed merge (%v)", n, err)
	}
}

// LoadStamps returns the stored stamps of one group.
func TestLoadStamps(t *testing.T) {
	s, _, _ := openSync(t)
	merge(t, s, taskWrites(syncTask("a"), true, at(7))...)
	got, err := s.LoadStamps(context.Background(), domain.EntityTask, domain.GroupPosition)
	if err != nil || len(got) != 1 || got["a"] != at(7) {
		t.Errorf("LoadStamps = %v, %v, want a at %+v", got, err, at(7))
	}
}

// Registers lists every stamped group with its value, from the row or held.
func TestRegisters(t *testing.T) {
	s, _, _ := openSync(t)
	a := syncTask("a")
	merge(t, s, taskWrites(a, true, at(1))...)
	merge(t, s, core.GroupWrite{Entity: "label", ID: "l1", Group: "name", Value: []byte(`{"name":"x"}`), Version: 1, Stamp: at(2)})
	rs, err := s.Registers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 9 {
		t.Fatalf("Registers = %d, want 8 task groups and the foreign one", len(rs))
	}
	want := domain.TaskGroupsV1(a, true)
	for _, r := range rs {
		if r.Entity == "label" {
			if string(r.Value) != `{"name":"x"}` || r.Stamp != at(2) {
				t.Errorf("foreign register = %+v", r)
			}
			continue
		}
		if string(r.Value) != string(want[r.Group]) || r.Stamp != at(1) || r.Version != 1 {
			t.Errorf("register %s = %s at %+v, want %s at %+v", r.Group, r.Value, r.Stamp, want[r.Group], at(1))
		}
	}
}
