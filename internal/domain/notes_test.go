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
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// notesFixture is the shared task-list cases (test/fixtures/notes.json, ADR 0045), read by
// ui/src/lib/markdown.test.ts too, so the Mac's toggleTask and this port agree.
type notesFixture struct {
	Toggle []struct {
		Name string `json:"name"`
		MD   string `json:"md"`
		Line int    `json:"line"`
		Want string `json:"want"`
	} `json:"toggle"`
}

func TestToggleTaskLine(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "test", "fixtures", "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f notesFixture
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Toggle) == 0 {
		t.Fatal("no toggle cases")
	}
	for _, tt := range f.Toggle {
		t.Run(tt.Name, func(t *testing.T) {
			if got := ToggleTaskLine(tt.MD, tt.Line); got != tt.Want {
				t.Errorf("ToggleTaskLine(%q, %d) = %q, want %q", tt.MD, tt.Line, got, tt.Want)
			}
		})
	}
}
