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

package applyremote_test

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: a remote title write with a higher stamp replaces T's title; every other field of T is
// unchanged.
func TestAC1_NewerRemoteWriteWins(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "a", nil)
	harness.SetNotes(t, c, seed, tk.GetId(), "Some notes")
	harness.SetPriority(t, c, seed, tk.GetId(), dayplanv1.Priority_PRIORITY_HIGH)
	before := mustFind(t, "before", view(t, c), tk.GetId())

	apply(t, r, titleWrite(tk.GetId(), "b", stampAt(time.Minute)))

	got := mustFind(t, "after the merge", view(t, c), tk.GetId())
	wantSameTask(t, "after the merge", got, with(before, func(x *dayplanv1.Task) { x.Title = "b" }))
}

// AC-2: a title write with a stamp older than or equal to T's (an older write, the exact stored
// write again, or this replica's own write echoed back) leaves the title, the revision and the
// change stream as they were.
func TestAC2_OlderOrDuplicateWriteIsIgnored(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "a", nil)
	marker := harness.Add(t, c, seed, "Marker", nil)
	own := writeOf(t, "fixture: T's own title write", harness.Outbox(t, r.Store()), domain.EntityTask, tk.GetId(), domain.GroupTitle)
	stored := mustRegister(t, "fixture", r, domain.EntityTask, tk.GetId(), domain.GroupTitle)
	if stored.Stamp != own.Stamp {
		t.Fatalf("fixture: T's stored title stamp %+v isn't its outbox write's %+v", stored.Stamp, own.Stamp)
	}
	s := stored.Stamp
	w := harness.Watch(t, c)

	older := s
	older.Wall -= 1000
	older.Replica = remote
	for _, tt := range []struct {
		name string
		w    core.GroupWrite
	}{
		{"older", titleWrite(tk.GetId(), "older", older)},
		{"the stored write again", stored},
		{"own write echoed back", own},
	} {
		rev := revision(t, c)
		apply(t, r, tt.w)
		if got := mustFind(t, tt.name, view(t, c), tk.GetId()).GetTitle(); got != "a" {
			t.Errorf("%s: title %q, want %q", tt.name, got, "a")
		}
		if got := revision(t, c); got != rev {
			t.Errorf("%s: revision %d, want %d (unchanged)", tt.name, got, rev)
		}
		wantNoEvent(t, tt.name, w, c, marker.GetId())
	}

	// The same replica does take a newer write, and publishes it: the ignored writes were
	// ignored for their stamps.
	newerStamp := s
	newerStamp.Wall += 1000
	newerStamp.Replica = remote
	apply(t, r, titleWrite(tk.GetId(), "newer", newerStamp))
	if got := mustFind(t, "a newer write", view(t, c), tk.GetId()).GetTitle(); got != "newer" {
		t.Errorf("a newer write: title %q, want %q", got, "newer")
	}
}

// AC-3: R1 renames T while R2 moves it to another day; once each applied the other's outbox,
// both show the new title on the new day.
func TestAC3_ConcurrentEditsToDifferentGroupsBothSurvive(t *testing.T) {
	r1, r2 := newReplica(t), newReplica(t)
	tk := harness.Add(t, r1.Client(), seed, "Draft", nil)
	share(t, r1, r2)

	harness.SetTitle(t, r1.Client(), client, tk.GetId(), "Final")
	harness.Move(t, r2.Client(), client, tk.GetId(), harness.DayOffset(1), "", "")
	exchangeAll(t, r1, r2)

	for i, r := range []*harness.Replica{r1, r2} {
		got := mustFind(t, "after the exchange", view(t, r.Client()), tk.GetId())
		if got.GetTitle() != "Final" {
			t.Errorf("R%d: title %q, want %q", i+1, got.GetTitle(), "Final")
		}
		harness.WantDay(t, fmt.Sprintf("R%d", i+1), got, harness.DayOffset(1))
	}
}

// AC-4: both replicas rename T offline; once exchanged, both show the title written with the
// higher stamp.
func TestAC4_ConcurrentEditsToTheSameGroupConverge(t *testing.T) {
	r1, r2 := newReplica(t), newReplica(t)
	tk := harness.Add(t, r1.Client(), seed, "Draft", nil)
	share(t, r1, r2)

	harness.SetTitle(t, r1.Client(), client, tk.GetId(), "From R1")
	harness.SetTitle(t, r2.Client(), client, tk.GetId(), "From R2")
	w1 := writeOf(t, "R1", harness.Outbox(t, r1.Store()), domain.EntityTask, tk.GetId(), domain.GroupTitle)
	w2 := writeOf(t, "R2", harness.Outbox(t, r2.Store()), domain.EntityTask, tk.GetId(), domain.GroupTitle)
	want := "From R1"
	if w2.Stamp.Compare(w1.Stamp) > 0 {
		want = "From R2"
	}
	exchangeAll(t, r1, r2)

	for i, r := range []*harness.Replica{r1, r2} {
		if got := mustFind(t, "after the exchange", view(t, r.Client()), tk.GetId()).GetTitle(); got != want {
			t.Errorf("R%d: title %q, want %q (the higher stamp's)", i+1, got, want)
		}
	}
}

// AC-11: merging a batch of remote writes adds nothing to the local outbox.
func TestAC11_RemoteWritesAreNotResent(t *testing.T) {
	r1, r2 := newReplica(t), newReplica(t)
	harness.Add(t, r1.Client(), seed, "Local", nil)
	harness.AckAll(t, r1.Store())
	if ws := harness.Outbox(t, r1.Store()); len(ws) != 0 {
		t.Fatalf("fixture: R1's outbox holds %s after acknowledging all", harness.DescribeWrites(ws))
	}
	n := harness.Add(t, r2.Client(), seed, "Remote", nil)
	harness.SetNotes(t, r2.Client(), seed, n.GetId(), "From R2")

	harness.Exchange(t, r2, r1)

	mustFind(t, "the merged task", view(t, r1.Client()), n.GetId())
	if ws := harness.Outbox(t, r1.Store()); len(ws) != 0 {
		t.Errorf("R1's outbox holds %s after the merge, want it empty", harness.DescribeWrites(ws))
	}
}

// AC-14: a batch that changes T and U bumps the revision by exactly 1 and publishes one event,
// with origin "sync:<source replica>", listing T and U.
func TestAC14_OneChangeEventPerEffectiveBatch(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "T", nil)
	u := harness.Add(t, c, seed, "U", nil)
	marker := harness.Add(t, c, seed, "Marker", nil)
	w := harness.Watch(t, c)
	rev := revision(t, c)

	apply(t, r, titleWrite(tk.GetId(), "T merged", stampAt(time.Minute)), titleWrite(u.GetId(), "U merged", stampAt(time.Minute)))

	if got := revision(t, c); got != rev+1 {
		t.Errorf("revision %d after the batch, want %d", got, rev+1)
	}
	ev := w.Next(t)
	if ev.GetRevision() != rev+1 {
		t.Errorf("event at revision %d, want %d", ev.GetRevision(), rev+1)
	}
	if want := "sync:" + remote; ev.GetOriginClientId() != want {
		t.Errorf("event origin %q, want %q", ev.GetOriginClientId(), want)
	}
	for id, title := range map[string]string{tk.GetId(): "T merged", u.GetId(): "U merged"} {
		if got := harness.Upserted(ev, id); got == nil || got.GetTitle() != title {
			t.Errorf("event upserts %v, want %s titled %q", ev.GetUpserted(), id, title)
		}
	}
	wantNoEvent(t, "after the batch's event", w, c, marker.GetId())
}

// AC-16: a batch with one malformed write (an undecodable value, a missing ID, a title over the
// API limit) fails with an invalid-argument error and leaves the tasks, registers, clock,
// revision and outbox as they were.
func TestAC16_MalformedBatchIsRejectedWhole(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "Original", nil)
	valid := titleWrite(tk.GetId(), "Merged", stampAt(time.Minute))
	for _, tt := range []struct {
		name string
		bad  core.GroupWrite
	}{
		{"undecodable value", rawWrite(domain.EntityTask, tk.GetId(), domain.GroupNotes, `{"notes":`, domain.GroupSchemaV1, stampAt(time.Minute))},
		{"missing ID", titleWrite("", "No ID", stampAt(time.Minute))},
		{"title over the API limit", titleWrite(tk.GetId(), strings.Repeat("x", domain.MaxTitleLen+1), stampAt(2*time.Minute))},
		// Review r1 FX-1: a stamp at the int64 limit would make the next local write's stamp wrap.
		{"stamp at the int64 limit", func() core.GroupWrite {
			w := titleWrite(tk.GetId(), "Far", stampAt(time.Minute))
			w.Stamp.Wall, w.Stamp.Counter = math.MaxInt64, math.MaxUint32
			return w
		}()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tasks, rev := view(t, c), revision(t, c)
			regs := harness.Registers(t, r.Stack)
			if _, ok := register(regs, domain.EntityTask, tk.GetId(), domain.GroupTitle); !ok {
				t.Fatalf("fixture: T's title isn't a stored register (registers %s)", harness.DescribeWrites(regs))
			}
			clock := r.Store().LastStamp()
			outbox := harness.Outbox(t, r.Store())
			if len(outbox) == 0 {
				t.Fatal("fixture: R's outbox is empty")
			}

			_, err := applyErr(r, remote, valid, tt.bad)
			if !errors.Is(err, core.ErrInvalid) {
				t.Fatalf("ApplyRemote: error %v, want one wrapping core.ErrInvalid", err)
			}
			wantSameView(t, "tasks", view(t, c), tasks)
			if got := revision(t, c); got != rev {
				t.Errorf("revision %d, want %d (unchanged)", got, rev)
			}
			wantSameWrites(t, "registers", harness.Registers(t, r.Stack), regs)
			if got := r.Store().LastStamp(); got != clock {
				t.Errorf("clock %+v, want %+v (unchanged)", got, clock)
			}
			wantSameWrites(t, "outbox", harness.Outbox(t, r.Store()), outbox)
		})
	}

	// The valid write alone is merged: the batches were rejected for the malformed write.
	apply(t, r, valid)
	if got := mustFind(t, "the valid write alone", view(t, c), tk.GetId()).GetTitle(); got != "Merged" {
		t.Errorf("the valid write alone: title %q, want %q", got, "Merged")
	}
}

// AC-17: writes for an unknown entity kind, an unknown task group and a schema-version-2 title
// change no read, are stored with their stamps, survive a restart, and merge last-writer-wins: a
// newer write to the unknown group replaces the stored one, an older one is ignored.
func TestAC17_UnknownDataIsKeptAndMerged(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "Known", nil)
	const tag = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	unknownEntity := rawWrite("tag", tag, "label", `{"name":"x"}`, domain.GroupSchemaV1, stampAt(time.Minute))
	unknownGroup := rawWrite(domain.EntityTask, tk.GetId(), "color", `{"color":"red"}`, domain.GroupSchemaV1, stampAt(time.Minute))
	v2Title := rawWrite(domain.EntityTask, tk.GetId(), domain.GroupTitle, `{"title":"Known v2","lang":"en"}`, 2, stampAt(time.Minute))
	tasks, rev := view(t, c), revision(t, c)

	apply(t, r, unknownEntity, unknownGroup, v2Title)

	wantSameView(t, "reads after the merge", view(t, c), tasks)
	if got := revision(t, c); got != rev {
		t.Errorf("revision %d after the merge, want %d (unchanged)", got, rev)
	}
	for _, w := range []core.GroupWrite{unknownEntity, unknownGroup, v2Title} {
		wantRegister(t, "after the merge", r, w)
	}

	c = r.Restart(t)
	wantSameView(t, "reads after a restart", view(t, c), tasks)
	for _, w := range []core.GroupWrite{unknownEntity, unknownGroup, v2Title} {
		wantRegister(t, "after a restart", r, w)
	}

	newerTag := rawWrite("tag", tag, "label", `{"name":"y"}`, domain.GroupSchemaV1, stampAt(2*time.Minute))
	apply(t, r, newerTag)
	wantRegister(t, "after a newer write", r, newerTag)
	apply(t, r, rawWrite("tag", tag, "label", `{"name":"z"}`, domain.GroupSchemaV1, stampAt(30*time.Second)))
	wantRegister(t, "after an older write", r, newerTag)
}

// AC-28: for a batch where some writes win and some lose, the result lists exactly the entities
// whose stored register changed, and counts the writes.
func TestAC28_ApplyRemoteReportsWhatItChanged(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	t1 := harness.Add(t, c, seed, "Wins", nil)
	t2 := harness.Add(t, c, seed, "Loses", nil)
	const tag = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"

	res := apply(t, r,
		titleWrite(t1.GetId(), "Won", stampAt(time.Minute)),
		titleWrite(t2.GetId(), "Lost", stampAt(-time.Hour)),
		rawWrite("tag", tag, "label", `{"name":"x"}`, domain.GroupSchemaV1, stampAt(time.Minute)),
	)

	want := []core.EntityRef{{Entity: domain.EntityTask, ID: t1.GetId()}, {Entity: "tag", ID: tag}}
	got := slices.Clone(res.Changed)
	order := func(a, b core.EntityRef) int {
		return strings.Compare(string(a.Entity)+"/"+a.ID, string(b.Entity)+"/"+b.ID)
	}
	slices.SortFunc(got, order)
	slices.SortFunc(want, order)
	if !slices.Equal(got, want) {
		t.Errorf("Changed %v, want %v", res.Changed, want)
	}
	if res.Received != 3 || res.Won != 2 || res.Ignored != 1 || res.Held != 1 {
		t.Errorf("counts received %d, won %d, ignored %d, held %d; want 3, 2, 1, 1", res.Received, res.Won, res.Ignored, res.Held)
	}
	tasks := view(t, c)
	if got := mustFind(t, "the winning write", tasks, t1.GetId()).GetTitle(); got != "Won" {
		t.Errorf("the winning write: title %q, want %q", got, "Won")
	}
	if got := mustFind(t, "the losing write", tasks, t2.GetId()).GetTitle(); got != "Loses" {
		t.Errorf("the losing write: title %q, want %q", got, "Loses")
	}
}
