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
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

func openTemp(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dayplan.db")
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, path
}

func TestRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, path := openTemp(t)
	ts := time.UnixMilli(time.Now().UnixMilli())
	parent := domain.Task{
		ID: "p", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "parent", Notes: "n",
		Priority: domain.PriorityHigh, Phase: domain.PhaseDone, SnoozedUntil: domain.NewDay(2026, 12, 3),
		PostponeCount: 2, CreatedAt: ts, UpdatedAt: ts, CompletedAt: ts,
	}
	child := domain.Task{
		ID: "c", ParentID: "p", Day: parent.Day, Rank: "V", Title: "child", Phase: domain.PhaseDone,
		CreatedAt: ts, UpdatedAt: ts, CompletedAt: ts,
	}
	gone := domain.Task{ID: "g", Day: parent.Day, Rank: "l", Title: "gone", CreatedAt: ts, UpdatedAt: ts}

	if err := s.Apply(ctx, core.Mutation{Upsert: []domain.Task{parent, child, gone}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(ctx, core.Mutation{Remove: []domain.ID{"g"}}); err != nil {
		t.Fatal(err)
	}
	// The upsert of an existing row updates both flags too.
	child.Title, child.CompletedWithParent = "renamed", true
	parent.Collapsed = true
	if err := s.Apply(ctx, core.Mutation{Upsert: []domain.Task{parent, child}}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	// Reopen to check persistence and that migrations are idempotent.
	s2, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s2.Close() }()
	got, err := s2.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[domain.ID]domain.Task{}
	for _, tk := range got {
		byID[tk.ID] = tk
	}
	if len(byID) != 2 {
		t.Fatalf("loaded %d tasks, want 2: %+v", len(byID), got)
	}
	if !equalTask(byID["p"], parent) || !equalTask(byID["c"], child) {
		t.Errorf("round trip mismatch:\n got %+v\n     %+v\nwant %+v\n     %+v", byID["p"], byID["c"], parent, child)
	}
}

func TestUndeleteByUpsert(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	tk := domain.Task{ID: "x", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "x", CreatedAt: time.UnixMilli(1), UpdatedAt: time.UnixMilli(1)}
	for _, m := range []core.Mutation{{Upsert: []domain.Task{tk}}, {Remove: []domain.ID{"x"}}, {Upsert: []domain.Task{tk}}} {
		if err := s.Apply(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Load(ctx)
	if err != nil || len(got) != 1 {
		t.Fatalf("Load = %v, %v; want the restored task", got, err)
	}
}

func TestInsertConflicts(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	ts := time.UnixMilli(1)
	live := domain.Task{ID: "live", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "live", CreatedAt: ts, UpdatedAt: ts}
	gone := domain.Task{ID: "gone", Day: live.Day, Rank: "l", Title: "gone", CreatedAt: ts, UpdatedAt: ts}
	if err := s.Apply(ctx, core.Mutation{Insert: []domain.Task{live, gone}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(ctx, core.Mutation{Remove: []domain.ID{"gone"}}); err != nil {
		t.Fatal(err)
	}

	fresh := domain.Task{ID: "fresh", Day: live.Day, Rank: "d", Title: "fresh", CreatedAt: ts, UpdatedAt: ts}
	for _, dup := range []domain.Task{live, gone} {
		dup.Title = "duplicate"
		// The conflict rolls back the whole mutation, including the valid insert and upsert.
		renamed := live
		renamed.Title = "renamed"
		err := s.Apply(ctx, core.Mutation{Insert: []domain.Task{fresh, dup}, Upsert: []domain.Task{renamed}})
		if !errors.Is(err, core.ErrConflict) {
			t.Fatalf("Insert(%s) err = %v, want ErrConflict", dup.ID, err)
		}
		got, err := s.Load(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || !equalTask(got[0], live) {
			t.Errorf("after the conflict on %s: Load = %+v, want only the unchanged live task", dup.ID, got)
		}
	}
}

func TestDeleteThenUpsertRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	ts := time.UnixMilli(time.Now().UnixMilli())
	tk := domain.Task{
		ID: "x", ParentID: "", Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: "x", Notes: "notes",
		Priority: domain.PriorityMedium, Phase: domain.PhaseDone, SnoozedUntil: domain.NewDay(2026, 12, 4),
		PostponeCount: 3, CreatedAt: ts.Add(-time.Hour), UpdatedAt: ts, CompletedAt: ts,
	}
	for _, m := range []core.Mutation{{Insert: []domain.Task{tk}}, {Remove: []domain.ID{"x"}}, {Upsert: []domain.Task{tk}}} {
		if err := s.Apply(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !equalTask(got[0], tk) {
		t.Errorf("Load = %+v, want %+v", got, tk)
	}
}

// seedTasks stores live tasks with the given IDs.
func seedTasks(t *testing.T, s *Store, ids ...domain.ID) {
	t.Helper()
	ts := time.UnixMilli(1)
	var tasks []domain.Task
	for _, id := range ids {
		tasks = append(tasks, domain.Task{ID: id, Day: domain.NewDay(2026, 12, 1), Rank: "V", Title: string(id), CreatedAt: ts, UpdatedAt: ts})
	}
	if err := s.Apply(context.Background(), core.Mutation{Insert: tasks}); err != nil {
		t.Fatal(err)
	}
}

// loadLinks returns the stored links keyed by pair.
func loadLinks(t *testing.T, s *Store) map[domain.Pair]domain.Link {
	t.Helper()
	links, err := s.LoadLinks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := map[domain.Pair]domain.Link{}
	for _, l := range links {
		if _, dup := out[l.Pair()]; dup {
			t.Fatalf("two links on pair %v: %+v", l.Pair(), links)
		}
		out[l.Pair()] = l
	}
	return out
}

func TestLinksRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, path := openTemp(t)
	seedTasks(t, s, "a", "b", "c")
	ab := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}
	cb := domain.Link{Prereq: "c", Dependent: "b", Kind: domain.LinkDependsOn}
	if err := s.Apply(ctx, core.Mutation{LinkUpsert: []domain.Link{ab, cb}}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	s2, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s2.Close() }()
	got := loadLinks(t, s2)
	if len(got) != 2 || got[ab.Pair()] != ab || got[cb.Pair()] != cb {
		t.Errorf("LoadLinks = %+v, want %+v and %+v", got, ab, cb)
	}

	// Removing is by pair, whatever the order; removing an absent link is not an error.
	if err := s2.Apply(ctx, core.Mutation{LinkRemove: []domain.Pair{domain.PairOf("b", "a"), domain.PairOf("a", "c")}}); err != nil {
		t.Fatal(err)
	}
	if got := loadLinks(t, s2); len(got) != 1 || got[cb.Pair()] != cb {
		t.Errorf("after remove: LoadLinks = %+v, want only %+v", got, cb)
	}
}

func TestLinkUpsertReplacesPair(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	seedTasks(t, s, "a", "b")
	ab := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}
	ba := domain.Link{Prereq: "b", Dependent: "a", Kind: domain.LinkDependsOn}
	for _, l := range []domain.Link{ab, ba} {
		if err := s.Apply(ctx, core.Mutation{LinkUpsert: []domain.Link{l}}); err != nil {
			t.Fatal(err)
		}
		if got := loadLinks(t, s); len(got) != 1 || got[l.Pair()] != l {
			t.Errorf("after upsert %+v: LoadLinks = %+v", l, got)
		}
	}

	// Removes run before upserts, so a mutation can remove and recreate the same pair.
	if err := s.Apply(ctx, core.Mutation{LinkRemove: []domain.Pair{ab.Pair()}, LinkUpsert: []domain.Link{ab}}); err != nil {
		t.Fatal(err)
	}
	if got := loadLinks(t, s); len(got) != 1 || got[ab.Pair()] != ab {
		t.Errorf("after remove+upsert: LoadLinks = %+v, want %+v", got, ab)
	}
}

func TestSelfLinkRejected(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	seedTasks(t, s, "a", "b")
	ok := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}
	self := domain.Link{Prereq: "a", Dependent: "a", Kind: domain.LinkBlocks}
	if err := s.Apply(ctx, core.Mutation{LinkUpsert: []domain.Link{ok, self}}); err == nil {
		t.Fatal("Apply with a self link succeeded")
	}
	// The whole mutation is rolled back.
	if got := loadLinks(t, s); len(got) != 0 {
		t.Errorf("LoadLinks = %+v, want none", got)
	}
}

func TestLinksKeptAcrossSoftDelete(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	seedTasks(t, s, "a", "b")
	ab := domain.Link{Prereq: "a", Dependent: "b", Kind: domain.LinkBlocks}
	if err := s.Apply(ctx, core.Mutation{LinkUpsert: []domain.Link{ab}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(ctx, core.Mutation{Remove: []domain.ID{"a"}}); err != nil {
		t.Fatal(err)
	}
	if got := loadLinks(t, s); len(got) != 1 || got[ab.Pair()] != ab {
		t.Errorf("after deleting a: LoadLinks = %+v, want %+v", got, ab)
	}
}

func TestLoadLinksUnknownKind(t *testing.T) {
	ctx := context.Background()
	s, _ := openTemp(t)
	seedTasks(t, s, "a", "b")
	if err := s.Apply(ctx, core.Mutation{LinkUpsert: []domain.Link{{Prereq: "a", Dependent: "b"}}}); err == nil {
		t.Error("Apply with an invalid link kind succeeded")
	}
	// Bypass the CHECK constraint to simulate a kind written by a newer version.
	if _, err := s.db.ExecContext(ctx, "PRAGMA ignore_check_constraints = ON"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, "INSERT INTO task_links (from_id, to_id, kind) VALUES ('a', 'b', 'later')"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadLinks(ctx); err == nil {
		t.Error("LoadLinks with an unknown kind succeeded")
	}
}

func equalTask(a, b domain.Task) bool {
	return a.ID == b.ID && a.ParentID == b.ParentID && a.Day == b.Day && a.Rank == b.Rank &&
		a.Title == b.Title && a.Notes == b.Notes && a.Priority == b.Priority && a.Phase == b.Phase &&
		a.SnoozedUntil == b.SnoozedUntil && a.PostponeCount == b.PostponeCount &&
		a.CreatedAt.Equal(b.CreatedAt) && a.UpdatedAt.Equal(b.UpdatedAt) && a.CompletedAt.Equal(b.CompletedAt) &&
		a.Collapsed == b.Collapsed && a.CompletedWithParent == b.CompletedWithParent
}
