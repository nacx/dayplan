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

package syncservice_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// AC-31: the worker and the standalone binary don't depend on internal/core or internal/store
// (the depguard rule in .golangci.yml makes `make lint` fail when they import them).
func TestAC31_TheWorkerIsARelay(t *testing.T) {
	const module = "github.com/nacx/dayplan/"
	cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", "./internal/syncworker", "./cmd/dayplan-sync")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps: %v", err)
	}
	deps := strings.Fields(string(out))
	if !slices.Contains(deps, module+"internal/syncworker") {
		t.Fatalf("fixture: go list -deps doesn't list the worker: %v", deps)
	}
	for _, dep := range deps {
		for _, denied := range []string{module + "internal/core", module + "internal/store"} {
			if dep == denied || strings.HasPrefix(dep, denied+"/") {
				t.Errorf("the worker or dayplan-sync depends on %s", dep)
			}
		}
	}
}
