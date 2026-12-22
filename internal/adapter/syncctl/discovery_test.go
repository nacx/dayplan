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

package syncctl

import (
	"context"
	"errors"
	"testing"
	"time"
)

func next(t *testing.T, ch <-chan Discovered, ok func(Discovered) bool) Discovered {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case d := <-ch:
			if ok(d) {
				return d
			}
		case <-deadline:
			t.Fatal("no matching discovery message")
		}
	}
}

func TestWatchWorkers(t *testing.T) {
	r := newRig()
	r.browser.found = []Found{{Name: "b", WorkerID: "2"}, {Name: "a", WorkerID: "1"}, {Name: "a", WorkerID: "1"}}
	if r.browser.calls != 0 {
		t.Fatal("browsed before anyone watched")
	}
	// The first browse waits until the opening message is read: the channel holds only the
	// latest value, so a reader that came late would otherwise get the found set first.
	r.browser.gate = make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	ch := r.c.WatchWorkers(ctx)
	if first := <-ch; len(first.Workers) != 0 || first.Error != "" {
		t.Fatalf("opening message %+v, want an empty set", first)
	}
	close(r.browser.gate)
	d := next(t, ch, func(d Discovered) bool { return len(d.Workers) > 0 })
	if len(d.Workers) != 2 || d.Workers[0].Name != "a" || d.Workers[1].Name != "b" {
		t.Fatalf("workers %+v, want a then b, once each", d.Workers)
	}
	r.browser.mu.Lock()
	r.browser.err = errors.New("local network access denied")
	r.browser.mu.Unlock()
	if d := next(t, ch, func(d Discovered) bool { return d.Error != "" }); len(d.Workers) != 0 {
		t.Fatalf("a failing browse kept workers %+v", d.Workers)
	}
	cancel()
	for range ch {
	}
	r.browser.mu.Lock()
	calls := r.browser.calls
	r.browser.mu.Unlock()
	time.Sleep(20 * time.Millisecond)
	r.browser.mu.Lock()
	defer r.browser.mu.Unlock()
	if r.browser.calls != calls {
		t.Fatal("still browsing after the watcher left")
	}
}
