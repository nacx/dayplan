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

// Package apphttp is the HTTP surface the UI reaches besides the API itself: it routes API
// calls to the Connect handler and everything else to the UI assets, logs failed calls, and
// takes the UI's reports (it has loaded, or something went wrong) so errors land in the log
// instead of a console nobody sees. The desktop app and the e2e server both use it, so the
// tests exercise the same routing as the app. It does not import Wails.
package apphttp

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// ReportPath is where the UI posts its reports.
const ReportPath = "/__dayplan/report"

// statusClientClosed is the status Connect answers a call the client cancelled with
// (CodeCanceled), e.g. a type-ahead search superseded by the next keystroke.
const statusClientClosed = 499

// maxReportBytes bounds a report body.
const maxReportBytes = 64 << 10

// Report is what the UI sends: Kind is "ready" once the first view has rendered, "error" for a
// failure the user sees, or "warn" for a recoverable one (Message, and Stack when there is one).
type Report struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
	Stack   string `json:"stack,omitempty"`
	// Detail is free-form context, e.g. the number of tasks shown when ready.
	Detail string `json:"detail,omitempty"`
}

// Options configure the routing.
type Options struct {
	// Logger receives failed API calls and the UI's error reports.
	Logger *slog.Logger
	// Debug also logs every API call and its duration.
	Debug bool
	// LogPath is where the log is kept; the UI shows it so the user can attach it to a report.
	LogPath string
	// OnReport, if set, is called with each report after it has been logged.
	OnReport func(Report)
}

// Route returns a middleware that sends requests under apiPrefix to api, reports to the
// report handler, and everything else to the next handler (the UI assets).
//
// An API response that never sets a status gets 200, as net/http does. The Wails asset server
// finishes such a response with 501 instead, which broke every call answering with an empty
// message (e.g. the first snapshot of an empty database).
//
// An API response reaches the webview as one chunk per flush, never two back to back (see
// chunkGap): WebKit holds back a chunk that follows another at once, which left every
// streamed message unseen until the next one.
//
// Failed API calls are logged as errors, except calls the client cancelled: those are part of
// normal use (a newer search replaces the previous one) and are only logged at debug level.
func Route(apiPrefix string, api http.Handler, opts Options) func(http.Handler) http.Handler {
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.URL.Path == ReportPath:
				serveReport(w, r, logger, opts)
			case strings.HasPrefix(r.URL.Path, apiPrefix):
				start := time.Now()
				cw := newChunkWriter(w)
				sw := &statusWriter{ResponseWriter: cw}
				api.ServeHTTP(sw, r)
				if !sw.wroteHeader {
					sw.WriteHeader(http.StatusOK)
				}
				cw.finish()
				took := time.Since(start)
				switch {
				case sw.status == statusClientClosed || r.Context().Err() != nil:
					logger.Debug("api call cancelled", "path", r.URL.Path, "status", sw.status, "took", took)
				case sw.status >= http.StatusBadRequest:
					logger.Error("api call failed", "path", r.URL.Path, "status", sw.status, "took", took)
				case opts.Debug:
					logger.Info("api call", "path", r.URL.Path, "status", sw.status, "took", took)
				}
			default:
				next.ServeHTTP(w, r)
			}
		})
	}
}

func serveReport(w http.ResponseWriter, r *http.Request, logger *slog.Logger, opts Options) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var rep Report
	if err := json.NewDecoder(io.LimitReader(r.Body, maxReportBytes)).Decode(&rep); err != nil {
		http.Error(w, "bad report: "+err.Error(), http.StatusBadRequest)
		return
	}
	switch rep.Kind {
	case "error":
		logger.Error("ui error", "message", rep.Message, "stack", rep.Stack, "detail", rep.Detail)
	case "warn":
		logger.Warn("ui warning", "message", rep.Message, "stack", rep.Stack, "detail", rep.Detail)
	case "ready":
		logger.Info("ui ready", "detail", rep.Detail)
	default:
		http.Error(w, "unknown report kind", http.StatusBadRequest)
		return
	}
	if opts.OnReport != nil {
		opts.OnReport(rep)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"log": opts.LogPath})
}

// statusWriter records the status the handler set, if any.
type statusWriter struct {
	http.ResponseWriter
	wroteHeader bool
	status      int
}

func (w *statusWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.wroteHeader = true
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.wroteHeader = true
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// Flush keeps streaming responses (WatchChanges) flowing through the wrapper.
func (w *statusWriter) Flush() {
	if !w.wroteHeader {
		w.wroteHeader = true
		w.status = http.StatusOK
	}
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap gives http.ResponseController access to the underlying writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
