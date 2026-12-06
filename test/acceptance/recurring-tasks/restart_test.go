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
	"testing"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-15: after the app restarts on the same database, the series is still listed with its rule
// and anchor, and completing its open occurrence generates the next one by the same rule.
func TestAC15_GenerationSurvivesARestart(t *testing.T) {
	t.Run("a series set before the restart", func(t *testing.T) {
		st := harness.NewStack(t, harness.NewSettableClock(harness.Now))
		c := st.Client()
		o := repeatTask(t, c, "Water plants", harness.DayOffset(-1), harness.EveryNDays(3))

		c = st.Restart(t)
		s := all(t, c)
		wantSeries(t, "after the restart", s, o.GetSeriesId(), harness.EveryNDays(3), harness.DayOffset(-1))
		if got := s.Task(t, o.GetId()).GetSeriesId(); got != o.GetSeriesId() {
			t.Errorf("after the restart: series_id = %q, want %q", got, o.GetSeriesId())
		}

		n := next(t, "completing after the restart", harness.Complete(t, c, client, o.GetId()), o)
		harness.WantDay(t, "next occurrence", n, harness.DayOffset(2))
	})

	t.Run("an occurrence generated before the restart", func(t *testing.T) {
		st := harness.NewStack(t, harness.NewSettableClock(harness.Now))
		c := st.Client()
		a := repeatTask(t, c, "Stand-up notes", harness.Today, harness.Daily())
		b := next(t, "fixture", harness.Complete(t, c, seed, a.GetId()), a)

		c = st.Restart(t)
		n := next(t, "completing after the restart", harness.Complete(t, c, client, b.GetId()), b)
		harness.WantDay(t, "next occurrence", n, harness.DayOffset(2))
		noNext(t, "completing the past occurrence again after the restart", harness.Complete(t, c, client, a.GetId()), a)
	})
}
