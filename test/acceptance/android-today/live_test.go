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

package androidtoday_test

import (
	"slices"
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-13: a task whose blocked-by prerequisite is open (here planned tomorrow, outside the view)
// is blocked by a prerequisite; one whose prerequisite is done, or with a non-blocking link, is
// only linked; a task without links has neither; a task in the Blocked phase without links isn't
// blocked by a prerequisite. When the prerequisite is completed by another client, the dependent
// changes to linked on the open stream without any action.
func TestAC13_LinksAndBlockedLive(t *testing.T) {
	c := harness.NewClient(t)
	a := harness.Add(t, c, seed, "A", nil).GetId()
	b := harness.Add(t, c, seed, "B", harness.DayOffset(1)).GetId()
	harness.Link(t, c, seed, a, b, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	cc := harness.Add(t, c, seed, "C", nil).GetId()
	d := harness.Add(t, c, seed, "D", nil).GetId()
	harness.Link(t, c, seed, cc, d, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY)
	harness.Complete(t, c, seed, d)
	e := harness.Add(t, c, seed, "E", nil).GetId()
	f := harness.Add(t, c, seed, "F", nil).GetId()
	harness.Link(t, c, seed, e, f, dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON)
	harness.Add(t, c, seed, "G", nil)
	h := harness.Add(t, c, seed, "H", nil).GetId()
	harness.SetPhase(t, c, seed, h, dayplanv1.Phase_PHASE_BLOCKED)

	w := harness.WatchDay(t, c)
	v := w.Next(t)
	for _, tc := range []struct {
		title          string
		blocked, links bool
	}{
		{"A", true, true},
		{"C", false, true},
		{"E", false, true},
		{"G", false, false},
		{"H", false, false},
	} {
		dt := must(t, v, tc.title)
		if got := dt.GetBlockedByPrerequisite(); got != tc.blocked {
			t.Errorf("%s: blocked_by_prerequisite = %v, want %v", tc.title, got, tc.blocked)
		}
		if got := len(dt.GetTask().GetLinks()) > 0; got != tc.links {
			t.Errorf("%s: has links = %v, want %v", tc.title, got, tc.links)
		}
	}
	if find(v, "B") != nil {
		t.Error("B, planned tomorrow and open, is in today's view")
	}

	harness.Complete(t, c, other, b)
	v = until(t, w, "after B is completed", func(v *dayplanv1.WatchDayResponse) bool {
		dt := find(v, "A")
		return dt != nil && !dt.GetBlockedByPrerequisite()
	})
	if len(must(t, v, "A").GetTask().GetLinks()) == 0 {
		t.Error("A lost its link after B was completed, want it linked")
	}
}

// AC-15: on an open stream, each change another client makes (add, rename, status, complete,
// move to tomorrow, delete, add a subtask) arrives without any action, with the counts following.
func TestAC15_LiveChanges(t *testing.T) {
	c := harness.NewClient(t)
	x := harness.Add(t, c, seed, "X", nil).GetId()
	y := harness.Add(t, c, seed, "Y", nil).GetId()
	z := harness.Add(t, c, seed, "Z", nil).GetId()
	mv := harness.Add(t, c, seed, "W", nil).GetId()
	del := harness.Add(t, c, seed, "V", nil).GetId()

	w := harness.WatchDay(t, c)
	v := w.Next(t)
	wantTitles(t, "first view", v, "X", "Y", "Z", "W", "V")
	wantCounts(t, "first view", v, counts{open: 5})

	steps := []struct {
		name   string
		do     func()
		ok     func(*dayplanv1.WatchDayResponse) bool
		counts counts
	}{
		{
			"an added task", func() { harness.Add(t, c, other, "New", nil) },
			func(v *dayplanv1.WatchDayResponse) bool { return find(v, "New") != nil },
			counts{open: 6},
		},
		{
			"a rename", func() { harness.SetTitle(t, c, other, x, "X renamed") },
			func(v *dayplanv1.WatchDayResponse) bool { return find(v, "X renamed") != nil && find(v, "X") == nil },
			counts{open: 6},
		},
		{
			"a status change", func() { harness.SetPhase(t, c, other, y, dayplanv1.Phase_PHASE_DOING) },
			func(v *dayplanv1.WatchDayResponse) bool {
				return find(v, "Y").GetTask().GetPhase() == dayplanv1.Phase_PHASE_DOING
			},
			counts{open: 5, inProgress: 1},
		},
		{
			"a completion", func() { harness.Complete(t, c, other, z) },
			func(v *dayplanv1.WatchDayResponse) bool {
				return find(v, "Z").GetTask().GetPhase() == dayplanv1.Phase_PHASE_DONE
			},
			counts{open: 4, inProgress: 1, done: 1},
		},
		{
			"a move to tomorrow", func() { harness.Move(t, c, other, mv, harness.DayOffset(1), "", "") },
			func(v *dayplanv1.WatchDayResponse) bool { return find(v, "W") == nil },
			counts{open: 3, inProgress: 1, done: 1},
		},
		{
			"a delete", func() { harness.Remove(t, c, other, del) },
			func(v *dayplanv1.WatchDayResponse) bool { return find(v, "V") == nil },
			counts{open: 2, inProgress: 1, done: 1},
		},
		{
			"an added subtask", func() { harness.AddSub(t, c, other, "X sub", x, "") },
			func(v *dayplanv1.WatchDayResponse) bool {
				p := find(v, "X renamed")
				return p != nil && slices.Equal(subTitles(p), []string{"X sub"})
			},
			counts{open: 2, inProgress: 1, done: 1},
		},
	}
	for _, s := range steps {
		s.do()
		v = until(t, w, "after "+s.name, s.ok)
		wantCounts(t, "after "+s.name, v, s.counts)
	}
	wantTitles(t, "last view", v, "X renamed", "Y", "Z", "New")
}

// AC-19: with only a day-view watcher open, when the local day passes midnight with no command,
// the stream sends the new day's view, in which today's unfinished task is carried over; the next
// message is the next change (one view per rollover); and a stream opened after midnight (the app
// back in the foreground) starts on the new day.
func TestAC19_DayChange(t *testing.T) {
	clock := harness.NewSettableClock(harness.Now)
	c := harness.NewClientWith(t, clock, core.WithDayCheck(time.Millisecond))
	harness.Add(t, c, seed, "Planned today", nil)

	w := harness.WatchDay(t, c)
	v := w.Next(t)
	wantViewDay(t, "first view", v, harness.Today)
	if must(t, v, "Planned today").GetCarriedOver() {
		t.Fatal("fixture: today's task is carried over before midnight")
	}

	y, m, d := harness.Now.Date()
	clock.Set(time.Date(y, m, d+1, 0, 0, 1, 0, time.Local))
	tomorrow := harness.DayOffset(1)
	v = w.Next(t)
	wantViewDay(t, "after midnight", v, tomorrow)
	if !must(t, v, "Planned today").GetCarriedOver() {
		t.Error("after midnight: yesterday's unfinished task isn't carried over")
	}

	harness.Add(t, c, other, "Marker", nil)
	v = w.Next(t)
	if find(v, "Marker") == nil {
		t.Errorf("the message after the rollover view is %v, want the marker's change (one view per rollover)", titles(v))
	}
	wantViewDay(t, "marker", v, tomorrow)

	v = harness.WatchDay(t, c).Next(t)
	wantViewDay(t, "a stream opened after midnight", v, tomorrow)
	if !must(t, v, "Planned today").GetCarriedOver() {
		t.Error("a stream opened after midnight: the task isn't carried over")
	}
}
