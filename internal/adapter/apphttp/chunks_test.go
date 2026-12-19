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

package apphttp_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/adapter/apphttp"
)

// chunk is one write the webview received, and when.
type chunk struct {
	data string
	at   time.Time
}

// webview records the chunks a response hands on, as the Wails asset server's writer gets them.
type webview struct {
	header http.Header
	mu     sync.Mutex
	chunks []chunk
	got    chan struct{}
}

func newWebview() *webview {
	return &webview{header: http.Header{}, got: make(chan struct{}, 64)}
}

func (w *webview) Header() http.Header { return w.header }
func (w *webview) WriteHeader(int)     {}
func (w *webview) Flush()              {}
func (w *webview) Write(b []byte) (int, error) {
	w.mu.Lock()
	w.chunks = append(w.chunks, chunk{string(b), time.Now()})
	w.mu.Unlock()
	w.got <- struct{}{}
	return len(b), nil
}

func (w *webview) snapshot() []chunk {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]chunk(nil), w.chunks...)
}

// wait waits for the n-th chunk.
func (w *webview) wait(t *testing.T, n int) {
	t.Helper()
	for len(w.snapshot()) < n {
		select {
		case <-w.got:
		case <-time.After(time.Second):
			t.Fatalf("got %d chunks, want %d", len(w.snapshot()), n)
		}
	}
}

func route(api http.Handler) http.Handler {
	return apphttp.Route(prefix, api, apphttp.Options{})(http.NotFoundHandler())
}

// A streamed message written in parts reaches the webview as one chunk when flushed, before
// the stream ends.
func TestStreamedMessageIsOneChunk(t *testing.T) {
	wv := newWebview()
	sent, done := make(chan struct{}), make(chan struct{})
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("hdr"))
		_, _ = w.Write([]byte("msg"))
		w.(http.Flusher).Flush()
		close(sent)
		<-done
	})
	go func() {
		route(api).ServeHTTP(wv, httptest.NewRequest(http.MethodPost, prefix+"Watch", nil))
	}()
	<-sent
	wv.wait(t, 1)
	close(done)
	if c := wv.snapshot(); c[0].data != "hdrmsg" {
		t.Errorf("first chunk %q, want the whole message", c[0].data)
	}
}

// Messages flushed in quick succession never reach the webview back to back: they are merged,
// or sent at least a few milliseconds apart, and none is lost.
func TestChunksAreSpacedAndComplete(t *testing.T) {
	wv := newWebview()
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for _, m := range []string{"a", "b", "c", "d"} {
			_, _ = w.Write([]byte(m))
			w.(http.Flusher).Flush()
		}
		time.Sleep(20 * time.Millisecond)
		_, _ = w.Write([]byte("e"))
		w.(http.Flusher).Flush()
		_, _ = w.Write([]byte("f")) // left for the end of the response
	})
	route(api).ServeHTTP(wv, httptest.NewRequest(http.MethodPost, prefix+"Watch", nil))
	chunks := wv.snapshot()
	var all strings.Builder
	for i, c := range chunks {
		all.WriteString(c.data)
		if i > 0 {
			if gap := c.at.Sub(chunks[i-1].at); gap < 4*time.Millisecond {
				t.Errorf("chunk %d (%q) came %s after the previous one", i, c.data, gap)
			}
		}
	}
	if all.String() != "abcdef" {
		t.Errorf("the webview got %q, want abcdef", all.String())
	}
	if len(chunks) > 4 {
		t.Errorf("%d chunks for messages flushed together, want them merged", len(chunks))
	}
}
