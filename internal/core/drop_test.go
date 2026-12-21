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

package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/testutil"
)

// dropFixtures are the shared drop cases (test/fixtures/drops.json, ADR 0043), read by the Mac's
// order.test.ts too.
type dropFixtures struct {
	PlanMove []dropCase `json:"planMove"`
}

type dropCase struct {
	Name  string `json:"name"`
	Tasks []struct {
		ID        string `json:"id"`
		Rank      string `json:"rank"`
		Day       int    `json:"day"`
		Done      bool   `json:"done"`
		Completed *int   `json:"completed"`
		Parent    string `json:"parent"`
	} `json:"tasks"`
	Move string `json:"move"`
	Drop struct {
		Above  string `json:"above"`
		Below  string `json:"below"`
		Parent string `json:"parent"`
	} `json:"drop"`
	Want json.RawMessage `json:"want"`
}

func loadDropFixtures(t *testing.T) dropFixtures {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "test", "fixtures", "drops.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f dropFixtures
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// TestDropTaskFixtures runs every shared case through DropTask in the view of today: the result
// is the order of every task after it, "noop" (no step, the same revision) or "refused"
// (ErrPrecondition, nothing changed).
func TestDropTaskFixtures(t *testing.T) {
	for _, c := range loadDropFixtures(t).PlanMove {
		t.Run(c.Name, func(t *testing.T) {
			ids := map[string]domain.ID{}
			names := map[domain.ID]string{}
			id := func(name string) domain.ID {
				if name == "" {
					return ""
				}
				if _, ok := ids[name]; !ok {
					ids[name] = uid(len(ids) + 1)
					names[ids[name]] = name
				}
				return ids[name]
			}
			var ts []domain.Task
			for _, ft := range c.Tasks {
				tk := domain.Task{ID: id(ft.ID), Rank: ft.Rank, Day: today.AddDays(ft.Day), ParentID: id(ft.Parent)}
				if ft.Done {
					done := ft.Day
					if ft.Completed != nil {
						done = *ft.Completed
					}
					tk.Phase, tk.CompletedAt = domain.PhaseDone, now.AddDate(0, 0, done)
				}
				ts = append(ts, tk)
			}
			s := newService(t, newMemStore(ts...))
			before := s.revision
			res, err := s.DropTask(context.Background(), DropTask{
				Client: "c1", ID: id(c.Move), Day: today,
				Above: id(c.Drop.Above), Below: id(c.Drop.Below), Parent: id(c.Drop.Parent),
			})
			var want any
			if err := json.Unmarshal(c.Want, &want); err != nil {
				t.Fatal(err)
			}
			switch want {
			case "noop":
				if err != nil || res.Revision != before {
					t.Fatalf("got revision %d, err %v; want a no-op at %d", res.Revision, err, before)
				}
			case "refused":
				if !errors.Is(err, ErrPrecondition) {
					t.Fatalf("err = %v, want ErrPrecondition", err)
				}
			default:
				if err != nil {
					t.Fatalf("DropTask: %v", err)
				}
				var order []string
				if err := json.Unmarshal(c.Want, &order); err != nil {
					t.Fatal(err)
				}
				if got := treeOrder(s, names); !slices.Equal(got, order) {
					t.Fatalf("order = %v, want %v", got, order)
				}
				if _, err := s.Undo(context.Background(), "c1"); err != nil {
					t.Fatalf("undo: %v", err)
				}
				if s.revision == before {
					t.Fatal("undo didn't change the revision")
				}
			}
		})
	}
}

// treeOrder writes every live task as the fixtures do: top-level ones by (day, rank, id), each
// followed by its subtasks prefixed with ">", with "@n" for a day other than today.
func treeOrder(s *Service, names map[domain.ID]string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := func(t domain.Task) string {
		if n := today.DaysUntil(t.Day); n != 0 {
			return fmt.Sprintf("%s@%d", names[t.ID], n)
		}
		return names[t.ID]
	}
	var top []domain.Task
	for _, t := range s.tasks {
		if t.ParentID == "" {
			top = append(top, t)
		}
	}
	sortTasks(top)
	var out []string
	for _, t := range top {
		out = append(out, name(t))
		for _, c := range s.children(t) {
			out = append(out, ">"+name(c))
		}
	}
	return out
}

// BenchmarkDropTask lands a drop among today's ~450 own tasks of 10k (the phone's perf data):
// the landing rule reads the view's order and the day's full order on every drop.
func BenchmarkDropTask(b *testing.B) {
	ts := make([]domain.Task, 0, 10_000)
	for i := range 10_000 {
		t := domain.Task{ID: benchID(i), Rank: fmt.Sprintf("V%04dV", i)}
		switch {
		case i < 50:
			t.Day = today.AddDays(-1 - i%10)
		case i < 500:
			t.Day = today
		default:
			t.Day = today.AddDays(1 + i%190)
		}
		ts = append(ts, t)
	}
	s, err := New(context.Background(), newMemStore(ts...), testutil.Fixed(now))
	if err != nil {
		b.Fatal(err)
	}
	ctx := context.Background()
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		// Alternate two tasks between the first two own rows, so every drop moves one.
		a, c := benchID(100), benchID(101)
		if i%2 == 1 {
			a, c = c, a
		}
		if _, err := s.DropTask(ctx, DropTask{Client: "c1", ID: c, Day: today, Below: a}); err != nil {
			b.Fatal(err)
		}
	}
}
