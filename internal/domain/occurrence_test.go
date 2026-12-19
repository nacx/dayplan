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

package domain

import (
	"regexp"
	"testing"
)

// The golden values are frozen: they were computed once with an independent UUIDv5
// implementation (Python's uuid.uuid5) and must never change, since every replica on every
// version derives the same IDs (docs/adr/0029-sync-model.md).
func TestOccurrenceIDGolden(t *testing.T) {
	tests := []struct {
		name string
		got  ID
		want ID
	}{
		{
			"occurrence",
			OccurrenceID("0193a1b2-0000-7000-8000-000000000001", "0193a1b2-0000-7000-8000-000000000002"),
			"d966b44d-1374-524c-8590-72df01a46bd5",
		},
		{
			"subtask",
			SubtaskOccurrenceID("0193a1b2-0000-7000-8000-000000000003", "0193a1b2-0000-7000-8000-000000000004"),
			"60a99a90-a30b-55e7-9247-fd3f804f4ef9",
		},
		{"non-UUID ids enter the name as stored", OccurrenceID("series-1", "task-1"), "7312a57f-b51e-5458-811c-363686b4b39a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %s, want %s", tt.got, tt.want)
			}
		})
	}
}

var canonicalV5 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestOccurrenceIDShape(t *testing.T) {
	a, b := ID("0193a1b2-0000-7000-8000-00000000000a"), ID("0193a1b2-0000-7000-8000-00000000000b")
	ids := map[string]ID{
		"occurrence":         OccurrenceID(a, b),
		"occurrence swapped": OccurrenceID(b, a),
		"subtask":            SubtaskOccurrenceID(a, b),
	}
	seen := map[ID]string{}
	for name, id := range ids {
		if !canonicalV5.MatchString(string(id)) {
			t.Errorf("%s: %q is not a canonical lower-case version-5 UUID", name, id)
		}
		if id == a || id == b {
			t.Errorf("%s: %q equals an input", name, id)
		}
		if other, dup := seen[id]; dup {
			t.Errorf("%s and %s derive the same ID %q", name, other, id)
		}
		seen[id] = name
	}
	if again := OccurrenceID(a, b); again != ids["occurrence"] {
		t.Errorf("OccurrenceID is not deterministic: %s, then %s", ids["occurrence"], again)
	}
}
