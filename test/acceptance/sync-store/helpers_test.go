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
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// Feature-specific helpers; the shared ones (Add, AddSub, SetTitle, Link, Unlink, SetRecurrence,
// SetReminder, Outbox, AckAll, GroupValue, …) are in the harness.

// Client IDs used by the tests. Fixtures are made by seed, so client starts with no undo history
// and an Undo by client undoes only the command under test.
const (
	client = "client-a"
	seed   = "seed"
)

// taskGroups are the field groups of a task (ADR 0029, spec "Vocabulary").
var taskGroups = []domain.Group{
	domain.GroupAlive, domain.GroupPosition, domain.GroupStatus, domain.GroupTitle,
	domain.GroupNotes, domain.GroupPriority, domain.GroupCollapsed, domain.GroupSeries,
}

// newStack returns a stack on a settable clock at harness.Now whose reminder scheduler notices a
// moved clock within a millisecond.
func newStack(t *testing.T) (*harness.Stack, *harness.SettableClock) {
	t.Helper()
	clock := harness.NewSettableClock(harness.Now)
	return harness.NewStack(t, clock, core.WithReminderCheck(time.Millisecond)), clock
}

// pending returns every pending group write of the stack's store, in sequence order.
func pending(t *testing.T, st *harness.Stack) []core.GroupWrite {
	t.Helper()
	return harness.Outbox(t, st.Store())
}

// drain returns every pending group write of the stack's store and acknowledges them, so the
// test sees only what follows (and can compare later stamps with the drained ones).
func drain(t *testing.T, st *harness.Stack) []core.GroupWrite {
	t.Helper()
	ws := pending(t, st)
	harness.AckAll(t, st.Store())
	if rest := pending(t, st); len(rest) != 0 {
		t.Fatalf("fixture: %d writes still pending after acknowledging all: %s", len(rest), describe(rest))
	}
	return ws
}

// key identifies a pending write: the outbox keeps at most one per key.
type key struct {
	entity domain.Entity
	id     string
	group  domain.Group
}

func (k key) String() string { return fmt.Sprintf("%s %s %s", k.entity, k.id, k.group) }

func keyOf(w core.GroupWrite) key { return key{w.Entity, w.ID, w.Group} }

// taskKeys returns the keys of the given groups of task id (every task group when none given).
func taskKeys(id string, groups ...domain.Group) []key {
	if len(groups) == 0 {
		groups = taskGroups
	}
	out := make([]key, len(groups))
	for i, g := range groups {
		out[i] = key{domain.EntityTask, id, g}
	}
	return out
}

// describe renders writes for failure messages.
func describe(ws []core.GroupWrite) string {
	out := make([]string, len(ws))
	for i, w := range ws {
		out[i] = fmt.Sprintf("#%d %s %s", w.Seq, keyOf(w), w.Value)
	}
	return "[" + strings.Join(out, "; ") + "]"
}

// wantKeys fails the test unless ws holds exactly one write for each key in want and nothing else.
func wantKeys(t *testing.T, what string, ws []core.GroupWrite, want ...key) {
	t.Helper()
	got := map[key]int{}
	for _, w := range ws {
		got[keyOf(w)]++
	}
	ok := len(got) == len(want) && len(ws) == len(want)
	for _, k := range want {
		if got[k] != 1 {
			ok = false
		}
	}
	if !ok {
		ks := make([]string, len(want))
		for i, k := range want {
			ks[i] = k.String()
		}
		slices.Sort(ks)
		t.Errorf("%s: outbox holds %s, want exactly one write each of %v", what, describe(ws), ks)
	}
}

// matching returns the writes of ws with the given entity and ID (any ID when id is empty) and
// group (any group when group is empty).
func matching(ws []core.GroupWrite, entity domain.Entity, id string, group domain.Group) []core.GroupWrite {
	var out []core.GroupWrite
	for _, w := range ws {
		if w.Entity == entity && (id == "" || w.ID == id) && (group == "" || w.Group == group) {
			out = append(out, w)
		}
	}
	return out
}

// mustWrite returns the one write of ws for (entity, id, group), stopping the test when there is
// none or more than one.
func mustWrite(t *testing.T, what string, ws []core.GroupWrite, entity domain.Entity, id string, group domain.Group) core.GroupWrite {
	t.Helper()
	got := matching(ws, entity, id, group)
	if len(got) != 1 {
		t.Fatalf("%s: %d pending writes of %s, want 1 (outbox %s)", what, len(got), key{entity, id, group}, describe(ws))
	}
	return got[0]
}

// wantValue fails the test unless w's decoded value is want (numbers as float64).
func wantValue(t *testing.T, what string, w core.GroupWrite, want map[string]any) {
	t.Helper()
	if got := harness.GroupValue(t, w); !reflect.DeepEqual(got, want) {
		t.Errorf("%s: %s value %s, want %v", what, keyOf(w), w.Value, want)
	}
}

// wantField fails the test unless w's decoded value has field set to want (numbers as float64).
func wantField(t *testing.T, what string, w core.GroupWrite, field string, want any) {
	t.Helper()
	v := harness.GroupValue(t, w)
	if got, ok := v[field]; !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("%s: %s value %s, want %s = %v", what, keyOf(w), w.Value, field, want)
	}
}

// wantNewer fails the test unless w's stamp is greater than every stamp in earlier.
func wantNewer(t *testing.T, what string, w core.GroupWrite, earlier []core.GroupWrite) {
	t.Helper()
	for _, e := range earlier {
		if w.Stamp.Compare(e.Stamp) <= 0 {
			t.Errorf("%s: %s stamp %+v is not greater than the earlier %s stamp %+v", what, keyOf(w), w.Stamp, keyOf(e), e.Stamp)
		}
	}
}

// wantDistinctStamps fails the test if two writes of ws share a stamp.
func wantDistinctStamps(t *testing.T, what string, ws []core.GroupWrite) {
	t.Helper()
	seen := map[domain.Stamp]key{}
	for _, w := range ws {
		if prev, dup := seen[w.Stamp]; dup {
			t.Errorf("%s: %s and %s share the stamp %+v", what, prev, keyOf(w), w.Stamp)
		}
		seen[w.Stamp] = keyOf(w)
	}
}

// wantReplica fails the test unless every write of ws comes from replica (non-empty) and returns
// it; an empty replica takes the first write's.
func wantReplica(t *testing.T, what string, ws []core.GroupWrite, replica string) string {
	t.Helper()
	for _, w := range ws {
		if replica == "" {
			replica = w.Stamp.Replica
		}
		if w.Stamp.Replica == "" || w.Stamp.Replica != replica {
			t.Errorf("%s: %s from replica %q, want %q (non-empty)", what, keyOf(w), w.Stamp.Replica, replica)
		}
	}
	return replica
}

// ms returns a timestamp in Unix milliseconds as a decoded JSON number (0 when unset).
func ms(ts *timestamppb.Timestamp) float64 {
	if ts == nil {
		return 0
	}
	return float64(ts.AsTime().UnixMilli())
}

// phases maps API phases to the domain integers the group values carry.
var phases = map[dayplanv1.Phase]domain.Phase{
	dayplanv1.Phase_PHASE_TODO:                 domain.PhaseTodo,
	dayplanv1.Phase_PHASE_DOING:                domain.PhaseDoing,
	dayplanv1.Phase_PHASE_DONE:                 domain.PhaseDone,
	dayplanv1.Phase_PHASE_WAITING_FOR_FEEDBACK: domain.PhaseWaitingFeedback,
	dayplanv1.Phase_PHASE_WAITING_FOR_REVIEW:   domain.PhaseWaitingReview,
	dayplanv1.Phase_PHASE_NEEDS_FOLLOW_UP:      domain.PhaseFollowUp,
	dayplanv1.Phase_PHASE_BLOCKED:              domain.PhaseBlocked,
}

// priorities maps API priorities to the domain integers the group values carry.
var priorities = map[dayplanv1.Priority]domain.Priority{
	dayplanv1.Priority_PRIORITY_UNSPECIFIED: domain.PriorityNone,
	dayplanv1.Priority_PRIORITY_LOW:         domain.PriorityLow,
	dayplanv1.Priority_PRIORITY_MEDIUM:      domain.PriorityMedium,
	dayplanv1.Priority_PRIORITY_HIGH:        domain.PriorityHigh,
}

// taskValues returns the decoded value of every group of task as the API reports it (design,
// "Group values, schema 1"). The API reports reopen_phase UNSPECIFIED while a task is open,
// where the domain keeps its zero phase (todo). task must have a day.
func taskValues(task *dayplanv1.Task, alive bool) map[domain.Group]map[string]any {
	reopen := domain.PhaseTodo
	if task.GetReopenPhase() != dayplanv1.Phase_PHASE_UNSPECIFIED {
		reopen = phases[task.GetReopenPhase()]
	}
	return map[domain.Group]map[string]any{
		domain.GroupAlive: {"alive": alive, "created_at": ms(task.GetCreatedAt())},
		domain.GroupPosition: {
			"day": harness.DayKey(task.GetDay()), "parent": task.GetParentId(), "rank": task.GetRank(),
			"postpone_count": float64(task.GetPostponeCount()),
		},
		domain.GroupStatus: {
			"phase": float64(phases[task.GetPhase()]), "completed_at": ms(task.GetCompletedAt()),
			"completed_with_parent": task.GetCompletedWithParent(), "reopen_phase": float64(reopen),
			"status_note": task.GetStatusNote(),
		},
		domain.GroupTitle:     {"title": task.GetTitle()},
		domain.GroupNotes:     {"notes": task.GetNotes()},
		domain.GroupPriority:  {"priority": float64(priorities[task.GetPriority()])},
		domain.GroupCollapsed: {"collapsed": task.GetCollapsed()},
		domain.GroupSeries:    {"series": task.GetSeriesId()},
	}
}

// wantTaskGroups fails the test unless ws holds one write for every group of task, each with the
// value the API reports (alive as given).
func wantTaskGroups(t *testing.T, what string, ws []core.GroupWrite, task *dayplanv1.Task, alive bool) {
	t.Helper()
	values := taskValues(task, alive)
	for _, g := range taskGroups {
		got := matching(ws, domain.EntityTask, task.GetId(), g)
		if len(got) != 1 {
			t.Errorf("%s: %d pending writes of %s, want 1 (outbox %s)", what, len(got), key{domain.EntityTask, task.GetId(), g}, describe(ws))
			continue
		}
		wantValue(t, what, got[0], values[g])
	}
}

// pairID is the link entity ID of the pair {a, b}.
func pairID(a, b string) string { return domain.PairID(domain.PairOf(domain.ID(a), domain.ID(b))) }

// linkValue is the decoded value of a link group (kind "blocks" or "depends_on"; prereq is the
// task that blocks or is depended on).
func linkValue(present bool, kind, prereq string) map[string]any {
	return map[string]any{"present": present, "kind": kind, "prereq": prereq}
}

// at returns the instant h:m on harness.Now's day plus days, in local time.
func at(days, h, m int) time.Time {
	y, mo, d := harness.Now.Date()
	return time.Date(y, mo, d+days, h, m, 0, 0, time.Local)
}
