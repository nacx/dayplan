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
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// `dayplan sync` runs against DAYPLAN_DB without starting the app.
func TestRunSync(t *testing.T) {
	t.Setenv("DAYPLAN_DB", filepath.Join(t.TempDir(), "dayplan.db"))
	var out, errOut bytes.Buffer
	if code := runSync(context.Background(), []string{"status"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("dayplan sync status: exit %d, %s", code, errOut.String())
	}
	if out.String() != "paired: no\n" {
		t.Errorf("dayplan sync status = %q, want %q", out.String(), "paired: no\n")
	}
}
