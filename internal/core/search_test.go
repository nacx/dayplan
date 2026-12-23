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

package core

import (
	"strings"
	"testing"
)

func TestContainsFold(t *testing.T) {
	tests := []struct {
		name, s, q string
		want       bool
	}{
		{"exact", "Call dentist", "dentist", true},
		{"upper text", "Call DENTIST", "dentist", true},
		{"mixed", "DeNtIsT", "dentist", true},
		{"accented", "Café CRÈME", "crème", true},
		{"accented upper query lowered", "café", strings.ToLower("CAFÉ"), true},
		{"absent", "Groceries", "dentist", false},
		{"empty query", "anything", "", true},
		{"empty text", "", "a", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := containsFold(tt.s, tt.q); got != tt.want {
				t.Errorf("containsFold(%q, %q) = %v, want %v", tt.s, tt.q, got, tt.want)
			}
		})
	}
}
