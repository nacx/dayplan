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

package recurringtasks_test

import (
	"slices"
	"testing"
	"time"

	"google.golang.org/genproto/googleapis/type/dayofweek"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-1: setting "weekly on Mon and Thu" on an unfinished top-level task gives it a series id; the
// response, a change event and the snapshot carry that series with the rule, anchored on the
// task's day, and the task stays on its day although Tuesday is not a cadence day.
func TestAC1_SetACadence(t *testing.T) {
	c := harness.NewClient(t)
	task := harness.Add(t, c, seed, "Weekly review", harness.Today) // Tuesday
	rule := harness.Weekly(dayofweek.DayOfWeek_MONDAY, dayofweek.DayOfWeek_THURSDAY)
	w := harness.Watch(t, c)

	res := harness.SetRecurrence(t, c, client, task.GetId(), rule)
	sid := res.GetTask().GetSeriesId()
	if res.GetTask().GetId() != task.GetId() {
		t.Fatalf("response task = %s, want %s", res.GetTask().GetId(), task.GetId())
	}
	if sid == "" {
		t.Fatal("response: the task has no series_id")
	}
	harness.WantDay(t, "response", res.GetTask(), harness.Today)
	wantSeries(t, "response", res, sid, rule, harness.Today)

	ev := w.At(t, res.GetRevision())
	got := harness.Upserted(ev, task.GetId())
	if got == nil || got.GetSeriesId() != sid {
		t.Errorf("event: task = %v, want it with series_id %s", got, sid)
	}
	wantSeries(t, "event", ev, sid, rule, harness.Today)

	s := all(t, c)
	if got := s.Task(t, task.GetId()); got.GetSeriesId() != sid {
		t.Errorf("snapshot: series_id = %q, want %q", got.GetSeriesId(), sid)
	}
	harness.WantDay(t, "snapshot", s.Task(t, task.GetId()), harness.Today)
	wantSeries(t, "snapshot", s, sid, rule, harness.Today)
}

// AC-1: the reminder commands' responses carry the task's series too, like every other response
// that carries a task.
func TestAC1_ReminderResponsesCarryTheSeries(t *testing.T) {
	c := harness.NewClient(t)
	task := repeatTask(t, c, "Water the plants", harness.Today, harness.Daily())
	sid := task.GetSeriesId()

	set := harness.SetReminder(t, c, client, task.GetId(), harness.Now.Add(time.Hour))
	wantSeries(t, "SetReminder response", set, sid, harness.Daily(), harness.Today)
	cleared := harness.ClearReminder(t, c, client, task.GetId())
	wantSeries(t, "ClearReminder response", cleared, sid, harness.Daily(), harness.Today)
}

// AC-11: changing a daily series to "every 3 days" keeps the open occurrence on its day, anchors
// the series on that day, and the next occurrence follows the new rule.
func TestAC11_ChangeTheCadence(t *testing.T) {
	t.Run("open occurrence on today", func(t *testing.T) {
		c := harness.NewClient(t)
		o := repeatTask(t, c, "Call parents", harness.Today, harness.Daily())
		sid := o.GetSeriesId()
		w := harness.Watch(t, c)

		res := harness.SetRecurrence(t, c, client, o.GetId(), harness.EveryNDays(3))
		if got := res.GetTask().GetSeriesId(); got != sid {
			t.Errorf("response: series_id = %q, want the same series %q", got, sid)
		}
		wantSeries(t, "response", res, sid, harness.EveryNDays(3), harness.Today)
		wantSeries(t, "event", w.At(t, res.GetRevision()), sid, harness.EveryNDays(3), harness.Today)
		s := all(t, c)
		harness.WantDay(t, "after the change", s.Task(t, o.GetId()), harness.Today)
		wantSeries(t, "snapshot", s, sid, harness.EveryNDays(3), harness.Today)

		n := next(t, "completing the open occurrence", harness.Complete(t, c, client, o.GetId()), o)
		harness.WantDay(t, "next occurrence", n, harness.DayOffset(3))
	})

	// The anchor moves to the open occurrence's day: counted from the original anchor (today) the
	// next day would be today + 3, but it counts from the open occurrence on today + 1.
	t.Run("anchor moves to the open occurrence's day", func(t *testing.T) {
		c := harness.NewClient(t)
		a := repeatTask(t, c, "Call parents", harness.Today, harness.Daily())
		b := next(t, "fixture", harness.Complete(t, c, seed, a.GetId()), a)

		res := harness.SetRecurrence(t, c, client, a.GetId(), harness.EveryNDays(3)) // from any task of the series
		wantSeries(t, "response", res, a.GetSeriesId(), harness.EveryNDays(3), harness.DayOffset(1))
		harness.WantDay(t, "open occurrence after the change", all(t, c).Task(t, b.GetId()), harness.DayOffset(1))

		n := next(t, "completing the open occurrence", harness.Complete(t, c, client, b.GetId()), b)
		harness.WantDay(t, "next occurrence", n, harness.DayOffset(4))
	})
}

// AC-12: stopping a series reports it as removed in the response and a change event without
// re-sending any task, and a new snapshot doesn't list it while its task keeps its series_id.
// (The full fixture, with a completed occurrence, is TestAC12_StopASeries.)
func TestAC12_StopReportsTheSeriesRemoved(t *testing.T) {
	c := harness.NewClient(t)
	o := repeatTask(t, c, "Water plants", harness.Today, harness.Daily())
	sid := o.GetSeriesId()
	w := harness.Watch(t, c)

	res := harness.StopRecurrence(t, c, client, o.GetId())
	if got := res.GetRemovedSeriesIds(); !slices.Equal(got, []string{sid}) {
		t.Errorf("response: removed_series_ids = %v, want [%s]", got, sid)
	}
	if res.GetTask().GetId() != o.GetId() || res.GetTask().GetSeriesId() != sid {
		t.Errorf("response: task = %v, want %s keeping series_id %s", res.GetTask(), o.GetId(), sid)
	}

	ev := w.At(t, res.GetRevision())
	if got := ev.GetRemovedSeriesIds(); !slices.Equal(got, []string{sid}) {
		t.Errorf("event: removed_series_ids = %v, want [%s]", got, sid)
	}
	if len(ev.GetUpserted()) != 0 {
		t.Errorf("event: re-sent tasks %v, want none", harness.TaskIDs(ev.GetUpserted()))
	}
	wantNotRepeating(t, "event", ev, o)

	s := all(t, c)
	got := s.Task(t, o.GetId())
	if got.GetSeriesId() != sid {
		t.Errorf("snapshot: series_id = %q, want it kept (%q)", got.GetSeriesId(), sid)
	}
	wantNotRepeating(t, "snapshot", s, got)
}

// AC-12: given a series with a completed occurrence and an open one, stopping it reports the
// series as removed without re-sending its other tasks, a new snapshot lists neither task as
// repeating, both still exist (keeping their series_id), and completing the open one generates
// nothing.
func TestAC12_StopASeries(t *testing.T) {
	c := harness.NewClient(t)
	a := repeatTask(t, c, "Water plants", harness.Today, harness.Daily())
	sid := a.GetSeriesId()
	b := next(t, "fixture", harness.Complete(t, c, seed, a.GetId()), a)
	w := harness.Watch(t, c)

	res := harness.StopRecurrence(t, c, client, b.GetId())
	if got := res.GetRemovedSeriesIds(); !slices.Equal(got, []string{sid}) {
		t.Errorf("response: removed_series_ids = %v, want [%s]", got, sid)
	}
	if res.GetTask().GetId() != b.GetId() {
		t.Errorf("response: task = %s, want the requested %s", res.GetTask().GetId(), b.GetId())
	}

	ev := w.At(t, res.GetRevision())
	if got := ev.GetRemovedSeriesIds(); !slices.Equal(got, []string{sid}) {
		t.Errorf("event: removed_series_ids = %v, want [%s]", got, sid)
	}
	for _, task := range ev.GetUpserted() {
		if task.GetSeriesId() == sid && task.GetId() != b.GetId() {
			t.Errorf("event: re-sent %q, another task of the stopped series", task.GetTitle())
		}
	}
	wantNotRepeating(t, "event", ev, a, b)

	s := all(t, c)
	for _, id := range []string{a.GetId(), b.GetId()} {
		task := s.Task(t, id)
		if task.GetSeriesId() != sid {
			t.Errorf("snapshot: %q series_id = %q, want it kept (%q)", task.GetTitle(), task.GetSeriesId(), sid)
		}
		wantNotRepeating(t, "snapshot", s, task)
	}

	count := len(s.Tasks)
	done := harness.Complete(t, c, client, b.GetId())
	noNext(t, "completing the open one after the stop", done, b)
	wantNotRepeating(t, "completing the open one after the stop", done, b)
	if got := len(all(t, c).Tasks); got != count {
		t.Errorf("after completing the open one: %d tasks, want %d (nothing generated)", got, count)
	}
}
