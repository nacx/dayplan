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
	"sync"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
)

var _ core.Syncer = (*FakeSyncer)(nil)

// FakeSyncer is a core.Syncer under the test's control: a sync client whose attempts finish
// only when the test says so. Bind it with Planner().UseSyncer.
type FakeSyncer struct {
	mu      sync.Mutex
	paired  bool
	waiting []chan struct{}
	calls   int
	called  chan struct{}
}

// NewFakeSyncer returns a fake that reports paired.
func NewFakeSyncer(paired bool) *FakeSyncer {
	return &FakeSyncer{paired: paired, called: make(chan struct{}, 1)}
}

// SetPaired changes what Paired reports.
func (f *FakeSyncer) SetPaired(p bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.paired = p
}

// Paired implements core.Syncer.
func (f *FakeSyncer) Paired(context.Context) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.paired
}

// Attempt implements core.Syncer: the channel stays open until Finish.
func (f *FakeSyncer) Attempt(context.Context) <-chan struct{} {
	f.mu.Lock()
	defer f.mu.Unlock()
	ch := make(chan struct{})
	f.waiting = append(f.waiting, ch)
	f.calls++
	select {
	case f.called <- struct{}{}:
	default:
	}
	return ch
}

// Finish ends every attempt asked for so far, as a sync pass that finished (with any outcome).
// Attempts asked for later wait for the next Finish.
func (f *FakeSyncer) Finish() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, ch := range f.waiting {
		close(ch)
	}
	f.waiting = nil
}

// Calls returns how many attempts the core has asked for.
func (f *FakeSyncer) Calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

// WaitAttempt waits until the core has asked for at least n attempts, failing the test after 10
// seconds: a hold has started once its attempt was asked for.
func (f *FakeSyncer) WaitAttempt(t testing.TB, n int) {
	t.Helper()
	deadline := time.After(10 * time.Second)
	for f.Calls() < n {
		select {
		case <-f.called:
		case <-deadline:
			t.Fatalf("the core asked for %d sync attempts, want %d", f.Calls(), n)
		}
	}
}
