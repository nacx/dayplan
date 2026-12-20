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
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
)

// origin is the URL every request is resolved against; nothing is ever dialled.
const origin = "http://dayplan.local"

// internalError is the Connect error body a recovered handler panic is answered with.
const internalError = `{"code":"internal","message":"internal error"}`

func newRequest(ctx context.Context, method, path, headers string, body []byte) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, origin+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header = decodeHeaders(headers)
	req.ContentLength = int64(len(body))
	return req, nil
}

// serveUnary serves req to h and returns the whole response; a panic becomes a Connect internal
// error response (HTTP 500), so it never crosses into the app as a crash.
func serveUnary(h http.Handler, req *http.Request, log *slog.Logger) (resp *Response) {
	w := &writer{header: http.Header{}}
	defer func() {
		if r := recover(); r != nil {
			log.Error("bridge call panicked", "path", req.URL.Path, "panic", fmt.Sprint(r))
			resp = &Response{
				Status:  http.StatusInternalServerError,
				Headers: encodeHeaders(http.Header{"Content-Type": {"application/json"}}),
				Body:    []byte(internalError),
			}
		}
	}()
	h.ServeHTTP(w, req)
	return &Response{Status: w.statusOr200(), Headers: encodeHeaders(w.header), Body: w.buf.Bytes()}
}

// serveStream serves req to h, delivering the response to l as it is flushed; l gets OnEnd exactly
// once, with the panic's message if h panicked.
func serveStream(h http.Handler, req *http.Request, l StreamListener, log *slog.Logger) {
	w := &writer{header: http.Header{}, listener: l}
	defer func() {
		msg := ""
		if r := recover(); r != nil {
			log.Error("bridge stream panicked", "path", req.URL.Path, "panic", fmt.Sprint(r))
			msg = "internal error"
		}
		w.end(msg)
	}()
	h.ServeHTTP(w, req)
}

// writer is an http.ResponseWriter and http.Flusher. Without a listener it buffers (unary); with
// one, every Flush hands the buffered bytes to it.
type writer struct {
	mu       sync.Mutex
	header   http.Header
	status   int
	wrote    bool
	ended    bool
	buf      bytes.Buffer
	listener StreamListener
}

func (w *writer) Header() http.Header { return w.header }

func (w *writer) WriteHeader(code int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writeHeaderLocked(code)
}

func (w *writer) writeHeaderLocked(code int) {
	if w.wrote {
		return
	}
	w.wrote, w.status = true, code
	if w.listener != nil {
		w.listener.OnHeaders(code, encodeHeaders(w.header))
	}
}

func (w *writer) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writeHeaderLocked(http.StatusOK)
	return w.buf.Write(p)
}

func (w *writer) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writeHeaderLocked(http.StatusOK)
	w.flushLocked()
}

func (w *writer) flushLocked() {
	if w.listener == nil || w.buf.Len() == 0 {
		return
	}
	chunk := append([]byte(nil), w.buf.Bytes()...)
	w.buf.Reset()
	w.listener.OnData(chunk)
}

// end flushes what is left and sends OnEnd, once.
func (w *writer) end(errMessage string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.ended {
		return
	}
	w.ended = true
	if errMessage == "" {
		w.writeHeaderLocked(http.StatusOK)
		w.flushLocked()
	}
	w.listener.OnEnd(encodeHeaders(trailers(w.header)), errMessage)
}

func (w *writer) statusOr200() int {
	if w.status == 0 {
		return http.StatusOK
	}
	return w.status
}

// trailers returns the headers set after the body started with the http.TrailerPrefix convention
// (used by gRPC; the Connect protocol carries its end-of-stream in the body).
func trailers(h http.Header) http.Header {
	out := http.Header{}
	for k, v := range h {
		if name, ok := strings.CutPrefix(k, http.TrailerPrefix); ok {
			out[name] = v
		}
	}
	return out
}

// encodeHeaders writes h as "Name: value" lines, one per value, in name order.
func encodeHeaders(h http.Header) string {
	names := make([]string, 0, len(h))
	for k := range h {
		if !strings.HasPrefix(k, http.TrailerPrefix) {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	var b strings.Builder
	for _, k := range names {
		for _, v := range h[k] {
			b.WriteString(k)
			b.WriteString(": ")
			b.WriteString(v)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// decodeHeaders reads "Name: value" lines; a value may itself contain ": ". Lines without a colon
// are ignored.
func decodeHeaders(lines string) http.Header {
	h := http.Header{}
	for _, line := range strings.Split(lines, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(k) == "" {
			continue
		}
		h.Add(strings.TrimSpace(k), strings.TrimSpace(v))
	}
	return h
}
