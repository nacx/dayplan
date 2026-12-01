package sqlite

import (
	"context"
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
	child := domain.Task{ID: "c", ParentID: "p", Day: parent.Day, Rank: "V", Title: "child", CreatedAt: ts, UpdatedAt: ts}
	gone := domain.Task{ID: "g", Day: parent.Day, Rank: "l", Title: "gone", CreatedAt: ts, UpdatedAt: ts}

	if err := s.Apply(ctx, core.Mutation{Upsert: []domain.Task{parent, child, gone}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(ctx, core.Mutation{Remove: []domain.ID{"g"}}); err != nil {
		t.Fatal(err)
	}
	child.Title = "renamed"
	if err := s.Apply(ctx, core.Mutation{Upsert: []domain.Task{child}}); err != nil {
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

func equalTask(a, b domain.Task) bool {
	return a.ID == b.ID && a.ParentID == b.ParentID && a.Day == b.Day && a.Rank == b.Rank &&
		a.Title == b.Title && a.Notes == b.Notes && a.Priority == b.Priority && a.Phase == b.Phase &&
		a.SnoozedUntil == b.SnoozedUntil && a.PostponeCount == b.PostponeCount &&
		a.CreatedAt.Equal(b.CreatedAt) && a.UpdatedAt.Equal(b.UpdatedAt) && a.CompletedAt.Equal(b.CompletedAt)
}
