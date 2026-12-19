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

package apphttp

import (
	"net/http"
	"sync"
	"time"
)

// chunkGap is the least time between two chunks a response hands to the webview.
//
// WebKit (WKURLSchemeTask, which the Wails asset server feeds) holds back a chunk that arrives
// right after another one: fetch() sees it only when the next chunk arrives. A streamed
// message that comes as two writes (Connect writes the 5-byte envelope prefix, then the
// message) or two messages sent together would leave the last one unseen until the stream
// next speaks, so the UI showed the status before the latest one. A gap of 1ms is enough in
// practice; this leaves a margin.
const chunkGap = 5 * time.Millisecond

// chunkWriter buffers a response's writes and hands them on as one chunk per Flush, at least
// chunkGap apart: a Flush sooner than that is merged into a chunk sent when the gap has
// passed. finish sends whatever is left. Header and WriteHeader pass straight through.
type chunkWriter struct {
	http.ResponseWriter

	mu    sync.Mutex
	buf   []byte
	last  time.Time   // when the last chunk was sent; zero before the first
	timer *time.Timer // a pending delayed chunk
	err   error       // the first failed write, returned by every later one
}

func newChunkWriter(w http.ResponseWriter) *chunkWriter {
	return &chunkWriter{ResponseWriter: w}
}

func (w *chunkWriter) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.err != nil {
		return 0, w.err
	}
	w.buf = append(w.buf, b...)
	return len(b), nil
}

// Flush sends the buffered data now, or once chunkGap has passed since the last chunk.
func (w *chunkWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.timer != nil {
		return // the pending chunk takes this data too
	}
	if wait := chunkGap - time.Since(w.last); !w.last.IsZero() && wait > 0 {
		w.timer = time.AfterFunc(wait, func() {
			w.mu.Lock()
			defer w.mu.Unlock()
			if w.timer == nil {
				return // finish sent it
			}
			w.timer = nil
			w.sendLocked()
		})
		return
	}
	w.sendLocked()
}

// finish sends what is left, keeping the gap, once the handler has returned.
func (w *chunkWriter) finish() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.timer != nil {
		w.timer.Stop()
		w.timer = nil
	}
	if len(w.buf) == 0 {
		return
	}
	if wait := chunkGap - time.Since(w.last); !w.last.IsZero() && wait > 0 {
		time.Sleep(wait)
	}
	w.sendLocked()
}

func (w *chunkWriter) sendLocked() {
	if len(w.buf) == 0 || w.err != nil {
		return
	}
	_, err := w.ResponseWriter.Write(w.buf)
	w.buf = w.buf[:0]
	w.last = time.Now()
	if err != nil {
		w.err = err
		return
	}
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap gives http.ResponseController access to the underlying writer.
func (w *chunkWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
