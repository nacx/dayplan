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

package syncclient

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/nacx/dayplan/internal/core"
)

// A worker found on the local network is logged at Info once per address (spec: Observability).
func TestFoundWorkerLoggedOncePerAddress(t *testing.T) {
	var buf bytes.Buffer
	s := newSession(core.Pairing{Fingerprint: strings.Repeat("ab", 32), URLs: []string{"https://a:1"}}, "", nil,
		slog.New(slog.NewTextHandler(&buf, nil)))
	s.foundAt("https://10.0.0.2:7443")
	s.foundAt("https://10.0.0.2:7443")
	s.foundAt("https://10.0.0.3:7443")
	if n := strings.Count(buf.String(), "sync worker found on the local network"); n != 2 {
		t.Fatalf("logged %d times, want once per address:\n%s", n, buf.String())
	}
	if !strings.Contains(buf.String(), "worker=https://10.0.0.3:7443") {
		t.Fatalf("the address is missing:\n%s", buf.String())
	}
}
