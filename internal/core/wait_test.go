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

package core

import (
	"context"
	"testing"
	"time"
)

func TestWaitFor(t *testing.T) {
	kicked := make(chan struct{}, 1)
	kicked <- struct{}{}
	tests := []struct {
		name   string
		d      time.Duration
		kick   <-chan struct{}
		cancel bool
		want   bool
	}{
		{name: "timer", d: time.Millisecond, want: true},
		{name: "zero waits minWait", d: 0, want: true},
		{name: "negative waits minWait", d: -time.Hour, want: true},
		{name: "kick", d: time.Hour, kick: kicked, want: true},
		{name: "ctx done", d: time.Hour, cancel: true, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.cancel {
				cancel()
			}
			start := time.Now()
			if got := waitFor(ctx, tt.d, tt.kick); got != tt.want {
				t.Errorf("waitFor(%s) = %v, want %v", tt.d, got, tt.want)
			}
			if took := time.Since(start); took > time.Minute {
				t.Errorf("waitFor(%s) took %s", tt.d, took)
			}
		})
	}
}

func TestWaitForWaitsAtLeastMinWait(t *testing.T) {
	start := time.Now()
	if !waitFor(context.Background(), -time.Hour, nil) {
		t.Fatal("waitFor = false, want true")
	}
	if took := time.Since(start); took < minWait {
		t.Errorf("waitFor(-1h) took %s, want at least %s", took, minWait)
	}
}

func TestWaitForReturnsWhenCancelledWhileWaiting(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	got := make(chan bool, 1)
	go func() { got <- waitFor(ctx, time.Hour, make(chan struct{})) }()
	cancel()
	select {
	case ok := <-got:
		if ok {
			t.Error("waitFor = true after cancel, want false")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("waitFor didn't return after cancel")
	}
}

func TestWaitForReturnsOnKickWhileWaiting(t *testing.T) {
	kick := make(chan struct{})
	got := make(chan bool, 1)
	go func() { got <- waitFor(context.Background(), time.Hour, kick) }()
	kick <- struct{}{}
	select {
	case ok := <-got:
		if !ok {
			t.Error("waitFor = false after kick, want true")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("waitFor didn't return after kick")
	}
}
