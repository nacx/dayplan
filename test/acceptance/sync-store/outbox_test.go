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

package syncstore_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-15: editing a title three times leaves one pending title write, with the last title and a
// sequence above every earlier one.
func TestAC15_OutboxKeepsTheNewestWritePerGroup(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	task := harness.Add(t, c, seed, "Draft", nil)
	drain(t, st)

	var seqs []uint64
	for i := 1; i <= 3; i++ {
		harness.SetTitle(t, c, client, task.GetId(), fmt.Sprintf("Draft v%d", i+1))
		w := mustWrite(t, fmt.Sprintf("after edit %d", i), pending(t, st), domain.EntityTask, task.GetId(), domain.GroupTitle)
		seqs = append(seqs, w.Seq)
	}

	ws := pending(t, st)
	wantKeys(t, "after three edits", ws, taskKeys(task.GetId(), domain.GroupTitle)...)
	w := mustWrite(t, "after three edits", ws, domain.EntityTask, task.GetId(), domain.GroupTitle)
	wantValue(t, "after three edits", w, map[string]any{"title": "Draft v4"})
	for _, s := range seqs[:len(seqs)-1] {
		if w.Seq <= s {
			t.Errorf("after three edits: seq %d, want above the replaced write's %d", w.Seq, s)
		}
	}
}

// AC-16: a group written again after the outbox was read up to N gets a sequence above N and
// survives acknowledging up to N, while the other entries up to N are gone. Acknowledging the same
// sequence again changes nothing, and acknowledging beyond the highest pending one removes
// everything without an error.
func TestAC16_AcknowledgingDoesNotLoseLaterWrites(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	ctx := context.Background()
	a := harness.Add(t, c, seed, "Draft", nil)
	harness.Add(t, c, seed, "Review", nil)

	read := pending(t, st)
	if len(read) == 0 {
		t.Fatal("fixture: nothing pending")
	}
	n := read[len(read)-1].Seq

	harness.SetTitle(t, c, client, a.GetId(), "Final draft")
	if err := st.Store().AckOutbox(ctx, n); err != nil {
		t.Fatalf("AckOutbox(%d): %v", n, err)
	}

	ws := pending(t, st)
	wantKeys(t, "after acknowledging the read batch", ws, taskKeys(a.GetId(), domain.GroupTitle)...)
	w := mustWrite(t, "after acknowledging the read batch", ws, domain.EntityTask, a.GetId(), domain.GroupTitle)
	wantValue(t, "after acknowledging the read batch", w, map[string]any{"title": "Final draft"})
	if w.Seq <= n {
		t.Errorf("the newer write has seq %d, want above the acknowledged %d", w.Seq, n)
	}

	t.Run("acknowledging an acknowledged sequence again is a no-op", func(t *testing.T) {
		if err := st.Store().AckOutbox(ctx, n); err != nil {
			t.Fatalf("AckOutbox(%d) again: %v", n, err)
		}
		if got := pending(t, st); !reflect.DeepEqual(got, ws) {
			t.Errorf("outbox %s, want unchanged %s", describe(got), describe(ws))
		}
	})

	t.Run("acknowledging beyond the highest pending removes everything", func(t *testing.T) {
		beyond := w.Seq + 1000
		if err := st.Store().AckOutbox(ctx, beyond); err != nil {
			t.Fatalf("AckOutbox(%d): %v", beyond, err)
		}
		if got := pending(t, st); len(got) != 0 {
			t.Errorf("outbox %s, want empty", describe(got))
		}
	})
}

// AC-17: reading the outbox with a limit returns that many entries in increasing sequence order,
// the first ones pending, and the same entries again until they are acknowledged. A limit of zero
// or less is invalid.
func TestAC17_ReadingTheOutbox(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	ctx := context.Background()
	harness.Add(t, c, seed, "Draft", nil)
	harness.Add(t, c, seed, "Review", nil)
	all := pending(t, st)
	const limit = 5
	if len(all) <= 2*limit {
		t.Fatalf("fixture: %d pending writes, want more than %d", len(all), 2*limit)
	}

	readN := func(what string) []core.GroupWrite {
		t.Helper()
		got, err := st.Store().Outbox(ctx, limit)
		if err != nil {
			t.Fatalf("%s: Outbox(%d): %v", what, limit, err)
		}
		if len(got) != limit {
			t.Fatalf("%s: Outbox(%d) returned %d entries", what, limit, len(got))
		}
		for i := 1; i < len(got); i++ {
			if got[i].Seq <= got[i-1].Seq {
				t.Errorf("%s: seq %d after %d, want increasing", what, got[i].Seq, got[i-1].Seq)
			}
		}
		return got
	}

	first := readN("first read")
	if !reflect.DeepEqual(first, all[:limit]) {
		t.Errorf("first read: %s, want the first pending %s", describe(first), describe(all[:limit]))
	}
	if again := readN("second read"); !reflect.DeepEqual(again, first) {
		t.Errorf("second read: %s, want the same %s", describe(again), describe(first))
	}

	if err := st.Store().AckOutbox(ctx, first[limit-1].Seq); err != nil {
		t.Fatalf("AckOutbox: %v", err)
	}
	if next := readN("after acknowledging"); !reflect.DeepEqual(next, all[limit:2*limit]) {
		t.Errorf("after acknowledging: %s, want the next pending %s", describe(next), describe(all[limit:2*limit]))
	}

	for _, n := range []int{0, -1} {
		if _, err := st.Store().Outbox(ctx, n); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("Outbox(%d): error %v, want one wrapping core.ErrInvalid", n, err)
		}
	}
}
