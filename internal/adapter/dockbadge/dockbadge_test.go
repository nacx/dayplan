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
	dockbadge.Run(context.Background(), ch, badge, log)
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
		dockbadge.Run(ctx, counts, &fakeBadge{}, slog.New(slog.DiscardHandler))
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
