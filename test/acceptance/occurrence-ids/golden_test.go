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

package occurrenceids_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nacx/dayplan/test/acceptance/harness"
)

// The golden derived IDs of the fixture (computed once with github.com/google/uuid's NewSHA1 under
// the namespace 1a98b967-57f6-4df1-b6b2-bd93aab4e351, names "occurrence/<series>/<occurrence>" and
// "subtask/<successor>/<template>"). They are frozen: a change here breaks every replica that
// shipped the earlier values.
const (
	goldenS        = "0751fbca-75bf-569a-b343-ec0da7061e56" // OccurrenceID(R, X)
	goldenSAgenda  = "b6b7eed5-7cea-5e80-9f08-4bd9798b39cf" // SubtaskOccurrenceID(S, agenda)
	goldenSMinutes = "078fb38e-cc4d-580d-87c5-4b3e0b78017e" // SubtaskOccurrenceID(S, minutes)
	goldenSS       = "7ea8ab8d-5c7c-5213-9f3b-f2cd0b34c883" // OccurrenceID(R, S)
)

// AC-12: the derivation is pinned by golden values, through the API (completing X, then S) and
// through the domain functions, including IDs that aren't UUIDs (they derive from the stored
// string, unparsed).
func TestAC12_TheDerivationIsFrozen(t *testing.T) {
	t.Run("through the API", func(t *testing.T) {
		r, x := seeded(t)
		c := r.Client()
		first := harness.Complete(t, c, client, idX)
		s := successor(t, "completing X", first, x)
		wantID(t, "X's successor", s.GetId(), goldenS)
		wantID(t, "copy of Agenda", copyID(t, "completing X", first.GetUpserted(), s.GetId(), titleAgenda), goldenSAgenda)
		wantID(t, "copy of Minutes", copyID(t, "completing X", first.GetUpserted(), s.GetId(), titleMinutes), goldenSMinutes)
		wantID(t, "S's successor", successor(t, "completing S", harness.Complete(t, c, client, s.GetId()), s).GetId(), goldenSS)
	})

	t.Run("domain functions", func(t *testing.T) {
		for _, tt := range []struct{ name, got, want string }{
			{"OccurrenceID(R, X)", occurrenceID(idR, idX), goldenS},
			{"SubtaskOccurrenceID(S, agenda)", subtaskID(goldenS, idAgenda), goldenSAgenda},
			{"SubtaskOccurrenceID(S, minutes)", subtaskID(goldenS, idMinutes), goldenSMinutes},
			{"OccurrenceID(R, S)", occurrenceID(idR, goldenS), goldenSS},
			{"OccurrenceID of non-UUID IDs", occurrenceID("legacy-series", "legacy-task"), "e6439114-54a9-53f6-9de0-829fd9673aa4"},
			{"SubtaskOccurrenceID of non-UUID IDs", subtaskID("legacy-parent", "legacy-sub"), "abb17a7b-3a35-5d77-bc98-539ba35686f5"},
		} {
			wantID(t, tt.name, tt.got, tt.want)
		}
	})

	// The ADRs record the frozen derivation: the namespace, both seed layouts, and that it never
	// changes. The revive rule and the random fallback are prose, checked in review.
	t.Run("ADRs", func(t *testing.T) {
		for _, name := range []string{"0029-sync-model.md", "0022-recurring-series.md"} {
			b, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "adr", name))
			if err != nil {
				t.Fatalf("ADR %s: %v", name, err)
			}
			text := string(b)
			for _, want := range []string{"1a98b967-57f6-4df1-b6b2-bd93aab4e351", "occurrence/", "subtask/"} {
				if !strings.Contains(text, want) {
					t.Errorf("ADR %s doesn't state %q", name, want)
				}
			}
		}
	})
}
