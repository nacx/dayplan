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
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-5: a fixed set of remote writes applied to fresh replicas as one batch, as several batches in
// different orders, and with repeats, gives every replica identical registers and identical reads
// (ignoring updated_at).
func TestAC5_OrderAndDuplicationDontMatter(t *testing.T) {
	src := newReplica(t)
	c := src.Client()
	a := harness.Add(t, c, seed, "Alpha", nil)
	harness.SetNotes(t, c, seed, a.GetId(), "Alpha notes")
	harness.SetPriority(t, c, seed, a.GetId(), dayplanv1.Priority_PRIORITY_HIGH)
	b := harness.AddSub(t, c, seed, "Beta", a.GetId(), "")
	g := harness.Add(t, c, seed, "Gamma", harness.DayOffset(1))
	harness.SetReminder(t, c, seed, g.GetId(), harness.Now.Add(48*time.Hour))
	harness.Link(t, c, seed, a.GetId(), g.GetId(), dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	d := harness.Add(t, c, seed, "Delta", nil)
	harness.SetRecurrence(t, c, seed, d.GetId(), harness.Daily())
	e := harness.Add(t, c, seed, "Epsilon", nil)
	harness.Remove(t, c, seed, e.GetId())
	harness.SetTitle(t, c, seed, a.GetId(), "Alpha 2")
	harness.Complete(t, c, seed, b.GetId())
	ws := harness.Outbox(t, src.Store())
	want := view(t, c)

	one, reversed, repeated := newReplica(t), newReplica(t), newReplica(t)
	applyFrom(t, one, src.ID(), ws...)

	for end := len(ws); end > 0; end -= 3 {
		chunk := slices.Clone(ws[max(0, end-3):end])
		slices.Reverse(chunk)
		applyFrom(t, reversed, src.ID(), chunk...)
	}

	rng := rand.New(rand.NewPCG(5, 5))
	dup := append(slices.Clone(ws), ws...)
	rng.Shuffle(len(dup), func(i, j int) { dup[i], dup[j] = dup[j], dup[i] })
	for len(dup) > 0 {
		n := min(len(dup), 1+rng.IntN(5))
		applyFrom(t, repeated, src.ID(), dup[:n]...)
		dup = dup[n:]
	}
	applyFrom(t, repeated, src.ID(), ws...)

	regs := harness.Registers(t, one.Stack)
	if len(regs) == 0 {
		t.Fatal("no registers after the single batch")
	}
	got := view(t, one.Client())
	for _, id := range []string{a.GetId(), b.GetId(), g.GetId(), d.GetId()} {
		mustFind(t, "single batch", got, id)
	}
	wantSameView(t, "single batch vs the source", got, want)
	wantSameWrites(t, "registers: reversed batches vs single batch", harness.Registers(t, reversed.Stack), regs)
	wantSameWrites(t, "registers: shuffled repeats vs single batch", harness.Registers(t, repeated.Stack), regs)
	wantSameView(t, "reads: reversed batches vs single batch", view(t, reversed.Client()), got)
	wantSameView(t, "reads: shuffled repeats vs single batch", view(t, repeated.Client()), got)
}

// AC-6: a task R2 created (with notes, priority and a reminder) shows on R1, once R1 applied R2's
// writes, on its day with all its fields, and with the creation time R2 recorded.
func TestAC6_ARemoteTaskMaterialises(t *testing.T) {
	r1 := newReplica(t)
	r2 := harness.NewReplica(t, harness.Now.Add(2*time.Hour))
	c2 := r2.Client()
	n := harness.Add(t, c2, seed, "New", harness.DayOffset(1))
	harness.SetNotes(t, c2, seed, n.GetId(), "Remote notes")
	harness.SetPriority(t, c2, seed, n.GetId(), dayplanv1.Priority_PRIORITY_MEDIUM)
	harness.SetReminder(t, c2, seed, n.GetId(), harness.Now.Add(26*time.Hour))
	want := mustFind(t, "R2", view(t, c2), n.GetId())

	harness.Exchange(t, r2, r1)

	got := mustFind(t, "R1", view(t, r1.Client()), n.GetId())
	wantSameTask(t, "R1's copy of N", got, want)
	harness.WantDay(t, "R1's copy of N", got, harness.DayOffset(1))
	if !created(got).Equal(created(n)) {
		t.Errorf("created_at %v on R1, want R2's %v", created(got), created(n))
	}
}

// AC-7: N's title and position writes without its alive write leave N invisible and publish
// nothing; once alive arrives, N shows with the earlier title and position. A link to a task R1
// doesn't have takes effect once that task is live.
func TestAC7_EarlyWritesWaitForTheirEntity(t *testing.T) {
	t.Run("task", func(t *testing.T) {
		r1, r2 := newReplica(t), newReplica(t)
		c := r1.Client()
		marker := harness.Add(t, c, seed, "Marker", nil)
		harness.Add(t, r2.Client(), seed, "Before N", nil)
		n := harness.Add(t, r2.Client(), seed, "N", nil)
		want := mustFind(t, "R2", view(t, r2.Client()), n.GetId())
		ws := harness.Outbox(t, r2.Store())
		w := harness.Watch(t, c)

		applyFrom(t, r1, r2.ID(), writesOf(ws, domain.EntityTask, n.GetId(), domain.GroupTitle, domain.GroupPosition)...)
		if find(view(t, c), n.GetId()) != nil {
			t.Errorf("N is visible before its alive write arrived")
		}
		wantNoEvent(t, "title and position only", w, c, marker.GetId())

		applyFrom(t, r1, r2.ID(), writesOf(ws, domain.EntityTask, n.GetId(), domain.GroupAlive)...)
		got := mustFind(t, "after alive", view(t, c), n.GetId())
		if got.GetTitle() != want.GetTitle() || got.GetRank() != want.GetRank() || got.GetParentId() != want.GetParentId() {
			t.Errorf("after alive: N is %q rank %q parent %q, want %q rank %q parent %q",
				got.GetTitle(), got.GetRank(), got.GetParentId(), want.GetTitle(), want.GetRank(), want.GetParentId())
		}
		harness.WantDay(t, "after alive", got, harness.Today)
	})

	t.Run("link", func(t *testing.T) {
		r1, r2 := newReplica(t), newReplica(t)
		a := harness.Add(t, r1.Client(), seed, "A", nil)
		share(t, r1, r2)
		m := harness.Add(t, r2.Client(), seed, "M", nil)
		harness.Link(t, r2.Client(), seed, m.GetId(), a.GetId(), dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
		ws := harness.Outbox(t, r2.Store())
		pair := domain.PairID(domain.PairOf(domain.ID(a.GetId()), domain.ID(m.GetId())))

		applyFrom(t, r1, r2.ID(), writesOf(ws, domain.EntityLink, pair)...)
		harness.WantLinks(t, "link before M", mustFind(t, "link before M", view(t, r1.Client()), a.GetId()), nil)

		applyFrom(t, r1, r2.ID(), writesOf(ws, domain.EntityTask, m.GetId())...)
		tasks := view(t, r1.Client())
		harness.WantLinks(t, "once M is live", mustFind(t, "once M is live", tasks, a.GetId()),
			map[string]dayplanv1.LinkRole{m.GetId(): dayplanv1.LinkRole_LINK_ROLE_BLOCKS})
		harness.WantBlocked(t, "once M is live", mustFind(t, "once M is live", tasks, m.GetId()), true)
	})
}

// AC-8: a newer alive = false removes T from every read; a still older title write leaves it
// deleted; a newer alive = true brings it back with the merged values.
func TestAC8_RemoteDeleteAndUndelete(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	tk := harness.Add(t, c, seed, "Original", nil)
	before := mustFind(t, "before", view(t, c), tk.GetId())
	pending := harness.PendingCount(t, c)

	apply(t, r, aliveWrite(tk.GetId(), false, created(tk), stampAt(2*time.Minute)))
	if find(view(t, c), tk.GetId()) != nil || harness.TodayList(t, c).Find(tk.GetId()) != nil {
		t.Errorf("after the remote delete: T is still visible")
	}
	if got := harness.PendingCount(t, c); got != pending-1 {
		t.Errorf("after the remote delete: pending count %d, want %d", got, pending-1)
	}

	apply(t, r, titleWrite(tk.GetId(), "Renamed", stampAt(time.Minute)))
	if find(view(t, c), tk.GetId()) != nil {
		t.Errorf("after an older title write: T is visible again")
	}

	apply(t, r, aliveWrite(tk.GetId(), true, created(tk), stampAt(3*time.Minute)))
	got := mustFind(t, "after the remote undelete", view(t, c), tk.GetId())
	wantSameTask(t, "after the remote undelete", got, with(before, func(x *dayplanv1.Task) { x.Title = "Renamed" }))
}

// AC-9: newer present = false writes for a Blocks link and a series remove the link from both
// tasks and stop the series: completing its open occurrence generates no successor.
func TestAC9_RemoteUnlinkAndSeriesStop(t *testing.T) {
	r := newReplica(t)
	c := r.Client()
	a := harness.Add(t, c, seed, "Prereq", nil)
	b := harness.Add(t, c, seed, "Dependent", nil)
	harness.Link(t, c, seed, b.GetId(), a.GetId(), dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	x := harness.Add(t, c, seed, "Daily", nil)
	sid := harness.SetRecurrence(t, c, seed, x.GetId(), harness.Daily()).GetTask().GetSeriesId()
	if sid == "" {
		t.Fatal("fixture: the recurring task has no series")
	}
	tasks := view(t, c)
	harness.WantBlocked(t, "fixture", mustFind(t, "fixture", tasks, b.GetId()), true)

	apply(t, r,
		linkWrite(domain.Link{Prereq: domain.ID(a.GetId()), Dependent: domain.ID(b.GetId()), Kind: domain.LinkBlocks}, false, stampAt(time.Minute)),
		seriesPresentWrite(sid, false, stampAt(time.Minute)),
	)

	tasks = view(t, c)
	harness.WantLinks(t, "after the remote unlink", mustFind(t, "prereq", tasks, a.GetId()), nil)
	harness.WantLinks(t, "after the remote unlink", mustFind(t, "dependent", tasks, b.GetId()), nil)
	harness.WantBlocked(t, "after the remote unlink", mustFind(t, "dependent", tasks, b.GetId()), false)

	res := harness.Complete(t, c, client, x.GetId())
	for _, u := range res.GetUpserted() {
		if u.GetId() != x.GetId() && u.GetSeriesId() == sid {
			t.Errorf("completing the stopped series' occurrence generated %s (%q)", u.GetId(), u.GetTitle())
		}
	}
	var inSeries []string
	for _, task := range view(t, c) {
		if task.GetSeriesId() == sid {
			inSeries = append(inSeries, task.GetId())
		}
	}
	harness.WantIDs(t, "tasks of the stopped series", inSeries, []string{x.GetId()})
}

// AC-10: a newer remote reminder write with present = false means R1 never delivers that
// reminder; a remote reminder with a future instant for another open task is delivered then.
func TestAC10_RemoteReminderConsumptionStopsDelivery(t *testing.T) {
	r := harness.NewReplicaWith(t, harness.Now, core.WithReminderCheck(time.Millisecond))
	c := r.Client()
	tk := harness.Add(t, c, seed, "Consumed elsewhere", nil)
	u := harness.Add(t, c, seed, "Reminded from elsewhere", nil)
	due := harness.Now.Add(time.Hour)
	harness.SetReminder(t, c, seed, tk.GetId(), due)
	if _, ok := harness.RemindAt(mustFind(t, "fixture", view(t, c), tk.GetId())); !ok {
		t.Fatal("fixture: T has no reminder")
	}
	rw := harness.WatchReminders(t, c)

	later := harness.Now.Add(2 * time.Hour)
	apply(t, r,
		reminderWrite(tk.GetId(), due, false, stampAt(time.Minute)),
		reminderWrite(u.GetId(), later, true, stampAt(time.Minute)),
	)
	tasks := view(t, c)
	if at, ok := harness.RemindAt(mustFind(t, "after the merge", tasks, tk.GetId())); ok {
		t.Errorf("after the merge: T still has a reminder at %v", at)
	}
	if at, ok := harness.RemindAt(mustFind(t, "after the merge", tasks, u.GetId())); !ok || !at.Equal(later) {
		t.Errorf("after the merge: U's reminder is %v (set %v), want %v", at, ok, later)
	}

	r.Clock.Set(due)
	r.Clock.Set(later)
	if got := rw.Next(t); got.GetTaskId() != u.GetId() {
		t.Errorf("delivered %s (%q) first, want U %s (T's reminder was consumed elsewhere)", got.GetTaskId(), got.GetTitle(), u.GetId())
	} else if !got.GetRemindAt().AsTime().Equal(later) {
		t.Errorf("U delivered for %v, want %v", got.GetRemindAt().AsTime(), later)
	}
}

// AC-15: applying only the status writes of a parent R2 completed (with its subtasks) and of an
// occurrence R2 completed marks them done on R1 and nothing else: the subtasks are unchanged and
// no successor is generated. A local Undo on R1 never reverts the remote change.
func TestAC15_NoCommandLogicAndNoUndoForRemoteWrites(t *testing.T) {
	r1, r2 := newReplica(t), newReplica(t)
	c1 := r1.Client()
	p := harness.Add(t, c1, seed, "Parent", nil)
	sub := harness.AddSub(t, c1, seed, "Subtask", p.GetId(), "")
	x := harness.Add(t, c1, seed, "Occurrence", nil)
	sid := harness.SetRecurrence(t, c1, seed, x.GetId(), harness.Daily()).GetTask().GetSeriesId()
	q := harness.Add(t, c1, seed, "Local", nil)
	share(t, r1, r2)
	harness.Complete(t, r2.Client(), seed, p.GetId())
	harness.Complete(t, r2.Client(), seed, x.GetId())
	ws := harness.Outbox(t, r2.Store())
	statuses := append(writesOf(ws, domain.EntityTask, p.GetId(), domain.GroupStatus), writesOf(ws, domain.EntityTask, x.GetId(), domain.GroupStatus)...)
	if len(statuses) != 2 {
		t.Fatalf("fixture: R2's status writes for P and X are %s", harness.DescribeWrites(statuses))
	}
	subBefore := mustFind(t, "fixture", view(t, c1), sub.GetId())
	harness.SetTitle(t, c1, client, q.GetId(), "Local renamed")

	applyFrom(t, r1, r2.ID(), statuses...)

	check := func(what string) {
		t.Helper()
		tasks := view(t, c1)
		harness.WantPhase(t, what, mustFind(t, what, tasks, p.GetId()), dayplanv1.Phase_PHASE_DONE)
		harness.WantPhase(t, what, mustFind(t, what, tasks, x.GetId()), dayplanv1.Phase_PHASE_DONE)
		wantSameTask(t, what+": subtask", mustFind(t, what, tasks, sub.GetId()), subBefore)
		var inSeries []string
		for _, task := range tasks {
			if task.GetSeriesId() == sid {
				inSeries = append(inSeries, task.GetId())
			}
		}
		harness.WantIDs(t, what+": tasks of the series", inSeries, []string{x.GetId()})
	}
	check("after the merge")

	harness.Undo(t, c1, client)
	if got := mustFind(t, "after undo", view(t, c1), q.GetId()).GetTitle(); got != "Local" {
		t.Errorf("after undo: the local rename isn't undone (title %q)", got)
	}
	check("after undo")
	harness.Undo(t, c1, client)
	check("after a second undo")
}
