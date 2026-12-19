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

package harness

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
)

// The proxy forwards to the worker, refuses and counts connections while cut, follows a
// restarted worker on the same URL, and Calls counts requests per procedure.
func TestSyncStackProxy(t *testing.T) {
	s := NewSyncStack(t)
	_, token := s.Register(t, "proxy test")
	pull := func() error {
		c := SyncClient(s.URL(), s.Worker().Fingerprint(), token)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := c.Pull(ctx, connect.NewRequest(&syncv1.PullRequest{}))
		return err
	}
	if err := pull(); err != nil {
		t.Fatalf("Pull through the proxy: %v", err)
	}
	s.Proxy().Cut()
	if err := pull(); err == nil {
		t.Fatal("Pull while cut succeeded")
	}
	if s.Proxy().Attempts() == 0 {
		t.Error("no attempt counted while cut")
	}
	s.Proxy().Restore()
	s.Restart(t)
	if err := pull(); err != nil {
		t.Fatalf("Pull after Restore and Restart: %v", err)
	}
	if got := s.Calls("Pull"); got != 2 {
		t.Errorf("Calls(Pull) = %d, want 2 (the cut one never reached the worker)", got)
	}
	var cerr *connect.Error
	c := SyncClient(s.URL(), s.Worker().Fingerprint(), "")
	_, err := c.Pull(context.Background(), connect.NewRequest(&syncv1.PullRequest{}))
	if !errors.As(err, &cerr) || cerr.Code() != connect.CodeUnauthenticated {
		t.Errorf("Pull without a token = %v, want unauthenticated", err)
	}
	if got := s.Calls("Pull"); got != 3 {
		t.Errorf("Calls(Pull) = %d after a refused call, want 3", got)
	}
}

// The test stack exposes its SQLite file.
func TestStackPath(t *testing.T) {
	s := NewStack(t, NewSettableClock(Now))
	if s.Path() == "" {
		t.Fatal("Path is empty")
	}
}
