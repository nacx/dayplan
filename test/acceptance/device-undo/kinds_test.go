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

package deviceundo_test

import (
	"testing"
	"time"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-8: a remote change matches the steps holding that entity by kind: a reminder change matches
// only steps holding that task's reminder (not its task values), a link change the steps holding
// that pair, and a series change the steps holding that series.
func TestAC8_EntityKindsMatchByKind(t *testing.T) {
	remind := harness.Now.Add(2 * time.Hour)

	t.Run("a reminder change on S keeps the step renaming S", func(t *testing.T) {
		r := newReplica(t)
		c := r.Client()
		tk := harness.Add(t, c, seed, "T", nil).GetId()
		s := harness.Add(t, c, seed, "S", nil).GetId()
		harness.SetTitle(t, c, client, s, "S renamed") // step N
		harness.SetReminder(t, c, client, tk, remind)  // step R

		res := apply(t, r, reminderWrite(s, harness.Now.Add(3*time.Hour), true, stampAt(time.Minute)))
		wantChanged(t, "fixture", res, core.EntityRef{Entity: domain.EntityReminder, ID: s})

		harness.Undo(t, c, client)
		if at, ok := harness.RemindAt(task(t, "after the first undo", c, tk)); ok {
			t.Errorf("after the first undo: T still has a reminder at %v, want none (step R reverted)", at)
		}
		wantTitle(t, "after the first undo", c, s, "S renamed")
		harness.Undo(t, c, client)
		wantTitle(t, "after the second undo", c, s, "S")
	})

	t.Run("a link change drops the step holding that pair", func(t *testing.T) {
		r := newReplica(t)
		c := r.Client()
		tk := harness.Add(t, c, seed, "T", nil).GetId()
		u := harness.Add(t, c, seed, "U", nil).GetId()
		marker := newMarker(t, c)
		harness.Link(t, c, client, u, tk, dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY) // T blocks U

		l := domain.Link{Prereq: domain.ID(tk), Dependent: domain.ID(u), Kind: domain.LinkBlocks}
		res := apply(t, r, linkWrite(l, true, stampAt(time.Minute)))
		wantChanged(t, "fixture", res, core.EntityRef{Entity: domain.EntityLink, ID: domain.PairID(domain.PairOf(l.Prereq, l.Dependent))})

		wantUndoNoop(t, "undo", c, client, marker)
		harness.WantLinks(t, "after the undo", task(t, "after the undo", c, u), map[string]dayplanv1.LinkRole{tk: dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY})
	})

	t.Run("a series change drops the step holding that series", func(t *testing.T) {
		r := newReplica(t)
		c := r.Client()
		tk := harness.Add(t, c, seed, "T", nil).GetId()
		marker := newMarker(t, c)
		sid := harness.SetRecurrence(t, c, client, tk, harness.Daily()).GetTask().GetSeriesId()
		if sid == "" {
			t.Fatal("fixture: T has no series after SetRecurrence")
		}

		res := apply(t, r, seriesPresentWrite(sid, true, stampAt(time.Minute)))
		wantChanged(t, "fixture", res, core.EntityRef{Entity: domain.EntitySeries, ID: sid})

		wantUndoNoop(t, "undo", c, client, marker)
		if got := task(t, "after the undo", c, tk).GetSeriesId(); got != sid {
			t.Errorf("after the undo: T is in series %q, want %q", got, sid)
		}
	})

	t.Run("a reminder change drops the step holding that reminder", func(t *testing.T) {
		r := newReplica(t)
		c := r.Client()
		tk := harness.Add(t, c, seed, "T", nil).GetId()
		marker := newMarker(t, c)
		harness.SetReminder(t, c, client, tk, remind)

		later := harness.Now.Add(3 * time.Hour)
		res := apply(t, r, reminderWrite(tk, later, true, stampAt(time.Minute)))
		wantChanged(t, "fixture", res, core.EntityRef{Entity: domain.EntityReminder, ID: tk})

		wantUndoNoop(t, "undo", c, client, marker)
		if at, ok := harness.RemindAt(task(t, "after the undo", c, tk)); !ok || !at.Equal(later) {
			t.Errorf("after the undo: T's reminder is at %v (set %v), want the remote %v", at, ok, later)
		}
	})
}
