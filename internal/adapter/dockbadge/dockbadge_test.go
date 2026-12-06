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

package dockbadge_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/adapter/dockbadge"
)

// fakeBadge records every call as "set:<label>" or "remove". failSet makes the next Set fail.
type fakeBadge struct {
	calls   []string
	failSet bool
}

func (b *fakeBadge) Set(label string) error {
	b.calls = append(b.calls, "set:"+label)
	if b.failSet {
		b.failSet = false
		return errors.New("badge unavailable")
	}
	return nil
}

func (b *fakeBadge) Remove() error {
	b.calls = append(b.calls, "remove")
	return nil
}

// fakeAuth answers Authorize with allowed/err once release is closed, recording the call.
type fakeAuth struct {
	release chan struct{}
	asked   chan struct{} // closed when Authorize is called
	allowed bool
	err     error
}

func newAuth(allowed bool, err error) *fakeAuth {
	return &fakeAuth{release: make(chan struct{}), asked: make(chan struct{}), allowed: allowed, err: err}
}

func (a *fakeAuth) Authorize() (bool, error) {
	close(a.asked)
	<-a.release
	return a.allowed, a.err
}

// pendingAuth is an Authorizer whose prompt stays open until the test ends.
func pendingAuth(t *testing.T) *fakeAuth {
	t.Helper()
	a := newAuth(true, nil)
	t.Cleanup(func() { close(a.release) })
	return a
}

// syncBadge is a fakeBadge safe to read while Run is running: every call is also sent on
// events.
type syncBadge struct {
	fakeBadge
	events chan string
}

func newSyncBadge() *syncBadge { return &syncBadge{events: make(chan string, 16)} }

func (b *syncBadge) Set(label string) error {
	err := b.fakeBadge.Set(label)
	b.events <- "set:" + label
	return err
}

func (b *syncBadge) Remove() error {
	err := b.fakeBadge.Remove()
	b.events <- "remove"
	return err
}

// next returns the next badge call, failing after a timeout.
func (b *syncBadge) next(t *testing.T) string {
	t.Helper()
	select {
	case c := <-b.events:
		return c
	case <-time.After(5 * time.Second):
		t.Fatal("no badge call")
		return ""
	}
}

// none checks that no badge call happens for a short while.
func (b *syncBadge) none(t *testing.T) {
	t.Helper()
	select {
	case c := <-b.events:
		t.Fatalf("unexpected badge call %q", c)
	case <-time.After(50 * time.Millisecond):
	}
}

// syncBuffer is a log sink safe to read while Run is writing.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

// start runs Run in a goroutine until the test ends, returning the counts channel.
func start(t *testing.T, badge dockbadge.Badge, auth dockbadge.Authorizer, log *slog.Logger) chan<- int {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	counts := make(chan int)
	done := make(chan struct{})
	go func() {
		dockbadge.Run(ctx, counts, badge, auth, log)
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	return counts
}

func TestLabel(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, ""},
		{-1, ""},
		{1, "1"},
		{142, "142"},
	}
	for _, tt := range tests {
		if got := dockbadge.Label(tt.n); got != tt.want {
			t.Errorf("Label(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

// run feeds counts to Run over a closed channel and returns when Run does.
func run(t *testing.T, badge *fakeBadge, log *slog.Logger, counts ...int) {
	t.Helper()
	ch := make(chan int, len(counts))
	for _, n := range counts {
		ch <- n
	}
	close(ch)
	dockbadge.Run(context.Background(), ch, badge, pendingAuth(t), log)
}

func TestRunSetsAndRemoves(t *testing.T) {
	badge := &fakeBadge{}
	run(t, badge, slog.New(slog.DiscardHandler), 3, 0, 142, 1)
	want := []string{"set:3", "remove", "set:142", "set:1"}
	if !slices.Equal(badge.calls, want) {
		t.Fatalf("calls = %v, want %v", badge.calls, want)
	}
}

func TestRunLogsErrorAndRetries(t *testing.T) {
	var log bytes.Buffer
	badge := &fakeBadge{failSet: true}
	run(t, badge, slog.New(slog.NewTextHandler(&log, nil)), 2, 2)
	want := []string{"set:2", "set:2"}
	if !slices.Equal(badge.calls, want) {
		t.Fatalf("calls = %v, want %v", badge.calls, want)
	}
	if !strings.Contains(log.String(), "level=WARN") || !strings.Contains(log.String(), "badge unavailable") {
		t.Fatalf("log = %q, want the error at Warn", log.String())
	}
	if strings.Count(log.String(), "\n") != 1 {
		t.Fatalf("log = %q, want only the failed Set", log.String())
	}
}

func TestRunReturnsWhenCtxIsDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	counts := make(chan int) // never closed
	done := make(chan struct{})
	go func() {
		dockbadge.Run(ctx, counts, &fakeBadge{}, pendingAuth(t), slog.New(slog.DiscardHandler))
		close(done)
	}()
	counts <- 1 // Run is reading
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after ctx was done")
	}
}

func TestRunAsksAtLaunchWithoutWaiting(t *testing.T) {
	badge, auth := newSyncBadge(), pendingAuth(t)
	counts := start(t, badge, auth, slog.New(slog.DiscardHandler))
	select {
	case <-auth.asked:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not ask for permission")
	}
	counts <- 3 // the prompt is still open
	if got := badge.next(t); got != "set:3" {
		t.Fatalf("call = %q, want set:3", got)
	}
}

func TestRunReappliesBadgeOnceAllowed(t *testing.T) {
	badge, auth := newSyncBadge(), newAuth(true, nil)
	counts := start(t, badge, auth, slog.New(slog.DiscardHandler))
	counts <- 0
	counts <- 7
	for _, want := range []string{"remove", "set:7"} {
		if got := badge.next(t); got != want {
			t.Fatalf("call = %q, want %q", got, want)
		}
	}
	close(auth.release) // the user allows notifications
	if got := badge.next(t); got != "set:7" {
		t.Fatalf("call after allow = %q, want set:7 (the latest count again)", got)
	}
	counts <- 2
	if got := badge.next(t); got != "set:2" {
		t.Fatalf("call = %q, want set:2", got)
	}
}

func TestRunAllowedBeforeAnyCountSetsNothing(t *testing.T) {
	badge, auth := newSyncBadge(), newAuth(true, nil)
	counts := start(t, badge, auth, slog.New(slog.DiscardHandler))
	close(auth.release)
	badge.none(t)
	counts <- 4
	if got := badge.next(t); got != "set:4" {
		t.Fatalf("call = %q, want set:4", got)
	}
	badge.none(t)
}

func TestRunDeniedLogsOnceAndKeepsRunning(t *testing.T) {
	tests := []struct {
		name string
		auth *fakeAuth
		want string // in the single log line
	}{
		{"denied", newAuth(false, nil), "level=INFO"},
		{"failed", newAuth(false, errors.New("prompt timed out")), "prompt timed out"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var log syncBuffer
			badge := newSyncBadge()
			counts := start(t, badge, tt.auth, slog.New(slog.NewTextHandler(&log, nil)))
			counts <- 5
			if got := badge.next(t); got != "set:5" {
				t.Fatalf("call = %q, want set:5", got)
			}
			close(tt.auth.release)
			badge.none(t) // nothing to reapply
			counts <- 6
			if got := badge.next(t); got != "set:6" {
				t.Fatalf("call = %q, want set:6", got)
			}
			out := log.String()
			if strings.Count(out, "\n") != 1 || !strings.Contains(out, tt.want) {
				t.Fatalf("log = %q, want one line with %q", out, tt.want)
			}
		})
	}
}
