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
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

// benchStore opens a store holding n top-level tasks (ADR 0032: Apply's write cost, with the
// sync records, is watched here; the API benchmarks use in-memory stores).
func benchStore(b *testing.B, n int) (*Store, []domain.Task) {
	b.Helper()
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(b.TempDir(), "dayplan.db"))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = s.Close() })
	ts := time.UnixMilli(1_000)
	tasks := make([]domain.Task, n)
	for i := range tasks {
		tasks[i] = domain.Task{
			ID: domain.ID(fmt.Sprintf("t%04d", i)), Day: domain.NewDay(2026, 12, 1), Rank: fmt.Sprintf("V%04d1", i),
			Title: fmt.Sprintf("task %d", i), CreatedAt: ts, UpdatedAt: ts,
		}
	}
	if _, err := s.Apply(ctx, core.Mutation{Insert: tasks}); err != nil {
		b.Fatal(err)
	}
	return s, tasks
}

// BenchmarkApplyEdit is one title edit: the most common write.
func BenchmarkApplyEdit(b *testing.B) {
	ctx := context.Background()
	s, tasks := benchStore(b, 500)
	t := tasks[250]
	b.ResetTimer()
	for i := range b.N {
		t.Title = fmt.Sprintf("edit %d", i)
		if _, err := s.Apply(ctx, core.Mutation{Upsert: []domain.Task{t}}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkApplyCascade deletes and restores a parent with ten subtasks: a wide write.
func BenchmarkApplyCascade(b *testing.B) {
	ctx := context.Background()
	s, tasks := benchStore(b, 500)
	family := []domain.Task{tasks[0]}
	for i := range 10 {
		c := tasks[0]
		c.ID, c.ParentID, c.Title = domain.ID(fmt.Sprintf("c%02d", i)), tasks[0].ID, fmt.Sprintf("child %d", i)
		family = append(family, c)
	}
	if _, err := s.Apply(ctx, core.Mutation{Upsert: family}); err != nil {
		b.Fatal(err)
	}
	ids := make([]domain.ID, len(family))
	for i, t := range family {
		ids[i] = t.ID
	}
	b.ResetTimer()
	for i := range b.N {
		m := core.Mutation{Remove: ids}
		if i%2 == 1 {
			m = core.Mutation{Upsert: family}
		}
		if _, err := s.Apply(ctx, m); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkApplyRemote merges a batch of 100 newer title writes from another replica through the
// core (ADR 0033): the stamp compare, the row writes, memory, normalization and the event.
func BenchmarkApplyRemote(b *testing.B) {
	ctx := context.Background()
	const replica = "0192f000-0000-7000-8000-0000000000ee"
	path := filepath.Join(b.TempDir(), "dayplan.db")
	s, err := Open(ctx, path)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = s.Close() })
	ts := time.UnixMilli(1_000)
	tasks := make([]domain.Task, 500)
	for i := range tasks {
		tasks[i] = domain.Task{
			ID: domain.ID(fmt.Sprintf("0192f000-0000-7000-8000-%012d", i)), Day: domain.NewDay(2026, 12, 1),
			Rank: fmt.Sprintf("V%04d1", i), Title: fmt.Sprintf("task %d", i), CreatedAt: ts, UpdatedAt: ts,
		}
	}
	if _, err := s.Apply(ctx, core.Mutation{Insert: tasks}); err != nil {
		b.Fatal(err)
	}
	planner, err := core.New(ctx, s, core.SystemClock{})
	if err != nil {
		b.Fatal(err)
	}
	wall := time.Now().UnixMilli()
	b.ResetTimer()
	for i := range b.N {
		ws := make([]core.GroupWrite, 100)
		for j := range ws {
			t := tasks[(i*100+j)%len(tasks)]
			t.Title = fmt.Sprintf("remote %d", i)
			wall++
			ws[j] = core.GroupWrite{
				Entity: domain.EntityTask, ID: string(t.ID), Group: domain.GroupTitle, Version: 1,
				Value: domain.TaskGroupsV1(t, true)[domain.GroupTitle], Stamp: domain.Stamp{Wall: wall, Replica: replica},
			}
		}
		if _, err := planner.ApplyRemote(ctx, core.RemoteBatch{Source: replica, Writes: ws}); err != nil {
			b.Fatal(err)
		}
	}
}
