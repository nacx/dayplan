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

package main

import "testing"

func TestAppearanceOf(t *testing.T) {
	tests := []struct {
		name   string
		data   any
		want   appearance
		wantOK bool
	}{
		{"system", "system", appearanceSystem, true},
		{"light", "light", appearanceLight, true},
		{"dark", "dark", appearanceDark, true},
		{"empty", "", appearanceSystem, false},
		{"wrong case", "Dark", appearanceSystem, false},
		{"unknown", "sepia", appearanceSystem, false},
		{"nil", nil, appearanceSystem, false},
		{"number", 1, appearanceSystem, false},
		{"object", map[string]any{"theme": "dark"}, appearanceSystem, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := appearanceOf(tt.data)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("appearanceOf(%#v) = %v, %v; want %v, %v", tt.data, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
