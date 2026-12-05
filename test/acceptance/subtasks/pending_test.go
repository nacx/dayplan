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

package subtasks_test

import (
	"testing"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-21: an open top-level task with two open subtasks counts once in the pending count.
func TestAC21_DockBadgeCountsTopLevelOnly(t *testing.T) {
	c := harness.NewClient(t)
	p := harness.Add(t, c, seed, "P", nil).GetId()
	harness.AddSub(t, c, seed, "S1", p, "")
	harness.AddSub(t, c, seed, "S2", p, "")

	if got := harness.PendingCount(t, c); got != 1 {
		t.Errorf("pending count = %d, want 1 (P only, not its subtasks)", got)
	}
}
