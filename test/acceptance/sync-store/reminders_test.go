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
	"testing"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-14: setting a reminder records a reminder write with present = true and the instant;
// clearing it leaves the pending write at present = false.
func TestAC14_SetAndClearAreRegisterWrites(t *testing.T) {
	st, _ := newStack(t)
	c := st.Client()
	task := harness.Add(t, c, seed, "Call the bank", nil)
	drain(t, st)

	harness.SetReminder(t, c, client, task.GetId(), at(0, 10, 0))
	ws := pending(t, st)
	wantKeys(t, "after setting", ws, key{domain.EntityReminder, task.GetId(), domain.GroupReminder})
	wantValue(t, "after setting", mustWrite(t, "after setting", ws, domain.EntityReminder, task.GetId(), domain.GroupReminder),
		map[string]any{"present": true, "at": float64(at(0, 10, 0).UnixMilli())})

	harness.ClearReminder(t, c, client, task.GetId())
	ws = pending(t, st)
	wantKeys(t, "after clearing", ws, key{domain.EntityReminder, task.GetId(), domain.GroupReminder})
	wantField(t, "after clearing", mustWrite(t, "after clearing", ws, domain.EntityReminder, task.GetId(), domain.GroupReminder), "present", false)
	if _, ok := harness.RemindAt(harness.All(t, c).Task(t, task.GetId())); ok {
		t.Errorf("after clearing: the API still reports a reminder")
	}
}

// AC-14: a reminder that comes due while reminders are watched is delivered and consumed: the
// pending reminder write is present = false, the API reports no reminder, and after a restart it
// is not delivered again (the next delivery is a later marker).
func TestAC14_ConsumingAReminderIsATombstone(t *testing.T) {
	st, clock := newStack(t)
	c := st.Client()
	task := harness.Add(t, c, seed, "Call the bank", nil)
	harness.SetReminder(t, c, seed, task.GetId(), at(0, 10, 0))
	changes := harness.Watch(t, c)
	w := harness.WatchReminders(t, c)

	clock.Set(at(0, 10, 0))
	if got := w.Next(t); got.GetTaskId() != task.GetId() {
		t.Fatalf("delivered %s (%q), want %s", got.GetTaskId(), got.GetTitle(), task.GetId())
	}
	// The consumption is published once it is stored.
	if ev := changes.Next(t); harness.Upserted(ev, task.GetId()) == nil {
		t.Fatalf("consumption: the change event doesn't carry the task: %v", ev)
	}

	ws := pending(t, st)
	r := mustWrite(t, "after delivery", ws, domain.EntityReminder, task.GetId(), domain.GroupReminder)
	wantField(t, "after delivery", r, "present", false)
	if _, ok := harness.RemindAt(harness.All(t, c).Task(t, task.GetId())); ok {
		t.Errorf("after delivery: the API still reports a reminder")
	}

	c = st.Restart(t)
	if _, ok := harness.RemindAt(harness.All(t, c).Task(t, task.GetId())); ok {
		t.Errorf("after the restart: the API reports the consumed reminder again")
	}
	w = harness.WatchReminders(t, c)
	m := harness.Add(t, c, seed, "Marker", nil)
	harness.SetReminder(t, c, seed, m.GetId(), at(0, 10, 30))
	clock.Set(at(0, 10, 30))
	if got := w.Next(t); got.GetTaskId() != m.GetId() {
		t.Errorf("after the restart: delivered %s (%q), want the marker %s first", got.GetTaskId(), got.GetTitle(), m.GetId())
	}
}
