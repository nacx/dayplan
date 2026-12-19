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

import (
	"path/filepath"
	"testing"
)

func TestDataDir(t *testing.T) {
	tests := []struct {
		name string
		flag string
		env  map[string]string
		want string
		err  bool
	}{
		{name: "flag wins", flag: "/srv/sync", env: map[string]string{"XDG_DATA_HOME": "/x", "HOME": "/h"}, want: "/srv/sync"},
		{name: "XDG_DATA_HOME", env: map[string]string{"XDG_DATA_HOME": "/x", "HOME": "/h"}, want: filepath.Join("/x", "dayplan-sync")},
		{name: "HOME fallback", env: map[string]string{"HOME": "/h"}, want: filepath.Join("/h", ".local", "share", "dayplan-sync")},
		{name: "nothing", err: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dataDir(tt.flag, func(k string) string { return tt.env[k] })
			if (err != nil) != tt.err {
				t.Fatalf("dataDir() error = %v, want error %v", err, tt.err)
			}
			if got != tt.want {
				t.Errorf("dataDir() = %q, want %q", got, tt.want)
			}
		})
	}
}
