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

package bridge

import (
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestHeaders(t *testing.T) {
	tests := []struct {
		name  string
		lines string
		want  http.Header
	}{
		{"one", "Content-Type: application/proto", http.Header{"Content-Type": {"application/proto"}}},
		{"value with colon", "X-Note: a: b: c\n", http.Header{"X-Note": {"a: b: c"}}},
		{"repeated", "Accept: a\naccept: b", http.Header{"Accept": {"a", "b"}}},
		{"junk lines", "\nno colon\n: empty name\nA: 1", http.Header{"A": {"1"}}},
		{"empty", "", http.Header{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := decodeHeaders(tt.lines)
			if len(got) != len(tt.want) {
				t.Fatalf("decodeHeaders(%q) = %v, want %v", tt.lines, got, tt.want)
			}
			for k, v := range tt.want {
				if strings.Join(got[k], "|") != strings.Join(v, "|") {
					t.Fatalf("decodeHeaders(%q)[%s] = %v, want %v", tt.lines, k, got[k], v)
				}
			}
			// Encoding round-trips.
			again := decodeHeaders(encodeHeaders(got))
			if encodeHeaders(again) != encodeHeaders(got) {
				t.Fatalf("round trip: %q != %q", encodeHeaders(again), encodeHeaders(got))
			}
		})
	}
	if got := encodeHeaders(http.Header{"B": {"2"}, "A": {"1", "x: y"}, http.TrailerPrefix + "T": {"t"}}); got != "A: 1\nA: x: y\nB: 2\n" {
		t.Fatalf("encodeHeaders = %q", got)
	}
}

func TestCallRecoversPanics(t *testing.T) {
	c := newCore(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }),
		slog.New(slog.DiscardHandler), func() {}, func() error { return nil })
	resp, err := c.Call("POST", "/x", "", nil)
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if resp.Status != http.StatusInternalServerError || !strings.Contains(string(resp.Body), `"code":"internal"`) {
		t.Fatalf("Call = %d %s, want a 500 Connect internal error", resp.Status, resp.Body)
	}
}

// recorder is a StreamListener counting what it gets.
type recorder struct {
	mu      sync.Mutex
	headers int
	data    [][]byte
	ends    int
	endErr  string
	ended   chan struct{}
	afterFn func(*recorder)
}

func newRecorder() *recorder { return &recorder{ended: make(chan struct{})} }

func (r *recorder) OnHeaders(int, string) { r.mu.Lock(); r.headers++; r.mu.Unlock() }

func (r *recorder) OnData(chunk []byte) {
	r.mu.Lock()
	r.data = append(r.data, chunk)
	fn := r.afterFn
	r.mu.Unlock()
	if fn != nil {
		fn(r)
	}
}

func (r *recorder) OnEnd(_ string, errMessage string) {
	r.mu.Lock()
	r.ends++
	r.endErr = errMessage
	n := r.ends
	r.mu.Unlock()
	if n == 1 {
		close(r.ended)
	}
}

// ticking streams one chunk every millisecond until its request ends.
var ticking = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	for {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(time.Millisecond):
			_, _ = w.Write([]byte("x"))
			w.(http.Flusher).Flush()
		}
	}
})

func TestStreamEndsOnceUnderCancelAndClose(t *testing.T) {
	for range 50 {
		closed := atomic.Bool{}
		c := newCore(ticking, slog.New(slog.DiscardHandler), func() {}, func() error { closed.Store(true); return nil })
		rs := make([]*recorder, 4)
		ss := make([]*Stream, 4)
		for i := range rs {
			rs[i] = newRecorder()
			s, err := c.StartStream("POST", "/s", "", []byte("req"), rs[i])
			if err != nil {
				t.Fatalf("StartStream: %v", err)
			}
			ss[i] = s
		}
		var wg sync.WaitGroup
		for _, s := range ss {
			wg.Go(s.Cancel)
			wg.Go(s.Cancel)
		}
		wg.Go(func() { _ = c.Close() })
		wg.Wait()
		_ = c.Close()
		if !closed.Load() {
			t.Fatal("Close returned before the store closed")
		}
		for i, r := range rs {
			<-r.ended
			r.mu.Lock()
			if r.ends != 1 || r.headers > 1 {
				t.Fatalf("stream %d: %d ends, %d headers; want 1 end, at most 1 header", i, r.ends, r.headers)
			}
			r.mu.Unlock()
		}
	}
}

func TestCancelFromInsideOnData(t *testing.T) {
	c := newCore(ticking, slog.New(slog.DiscardHandler), func() {}, func() error { return nil })
	defer func() { _ = c.Close() }()
	r := newRecorder()
	var s atomic.Pointer[Stream]
	r.afterFn = func(*recorder) {
		if st := s.Load(); st != nil {
			st.Cancel()
		}
	}
	st, err := c.StartStream("POST", "/s", "", nil, r)
	if err != nil {
		t.Fatalf("StartStream: %v", err)
	}
	s.Store(st)
	select {
	case <-r.ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the stream didn't end after Cancel from OnData")
	}
}

func TestStreamPanicEndsWithError(t *testing.T) {
	c := newCore(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }),
		slog.New(slog.DiscardHandler), func() {}, func() error { return nil })
	defer func() { _ = c.Close() }()
	r := newRecorder()
	if _, err := c.StartStream("POST", "/s", "", nil, r); err != nil {
		t.Fatalf("StartStream: %v", err)
	}
	<-r.ended
	if r.endErr == "" {
		t.Fatal("a panicking stream ended without an error")
	}
}

func TestClosedGate(t *testing.T) {
	stops := 0
	c := newCore(http.NotFoundHandler(), slog.New(slog.DiscardHandler), func() { stops++ }, func() error { return nil })
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if stops != 1 {
		t.Fatalf("shutdown ran %d times, want 1", stops)
	}
	if _, err := c.Call("POST", "/x", "", nil); err == nil || err.Error() != ErrClosedMessage {
		t.Fatalf("Call after Close: %v, want %q", err, ErrClosedMessage)
	}
	if _, err := c.StartStream("POST", "/x", "", nil, newRecorder()); err == nil || err.Error() != ErrClosedMessage {
		t.Fatalf("StartStream after Close: %v, want %q", err, ErrClosedMessage)
	}
}

func TestCloseCancelsInflightCalls(t *testing.T) {
	started := make(chan struct{})
	block := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	})
	c := newCore(block, slog.New(slog.DiscardHandler), func() {}, func() error { return nil })
	done := make(chan struct{})
	go func() {
		_, _ = c.Call("POST", "/x", "", nil)
		close(done)
	}()
	<-started
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Close returned while a call was still running")
	}
}

// sink records log lines.
type sink struct {
	mu    sync.Mutex
	lines []string
	lvls  []int
}

func (s *sink) Log(level int, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lvls = append(s.lvls, level)
	s.lines = append(s.lines, message)
}

func TestSinkHandler(t *testing.T) {
	s := &sink{}
	l := newLogger(s).With("a", 1).WithGroup("g")
	l.Debug("hidden")
	l.Warn("careful", "b", "two words")
	if len(s.lines) != 1 {
		t.Fatalf("lines = %q, want only the warning", s.lines)
	}
	if s.lvls[0] != int(slog.LevelWarn) {
		t.Fatalf("level = %d, want %d", s.lvls[0], slog.LevelWarn)
	}
	if want := `msg=careful a=1 g.b="two words"`; s.lines[0] != want {
		t.Fatalf("line = %q, want %q", s.lines[0], want)
	}
	newLogger(nil).Error("discarded") // a nil sink discards
}

func TestOpenAndClose(t *testing.T) {
	s := &sink{}
	path := filepath.Join(t.TempDir(), "dayplan.db")
	c, err := Open(path, "Pixel", "", s, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	resp, err := c.Call("POST", "/dayplan.v1.PlannerService/GetPendingCount",
		"Content-Type: application/json\nConnect-Protocol-Version: 1", []byte("{}"))
	if err != nil || resp.Status != http.StatusOK {
		t.Fatalf("Call = %+v, %v", resp, err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	joined := strings.Join(s.lines, "\n")
	for _, want := range []string{"msg=\"core open\"", "path=" + path, "msg=\"core closed\""} {
		if !strings.Contains(joined, want) {
			t.Fatalf("log lines %q lack %q", joined, want)
		}
	}
	if _, err := Open(filepath.Join(t.TempDir(), "missing", "dir", "dayplan.db"), "", "", s, nil); err == nil {
		t.Fatal("Open in a missing directory succeeded")
	}
}
