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
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nacx/dayplan/internal/adapter/apphttp"
)

const prefix = "/dayplan.v1.PlannerService/"

// serve runs a request through Route, inside WebviewSemantics like the app's asset server.
func serve(t *testing.T, api http.Handler, opts apphttp.Options, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	assets := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("asset")) })
	h := apphttp.WebviewSemantics(apphttp.Route(prefix, api, opts)(assets))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestEmptyAPIResponseIsOK(t *testing.T) {
	// Headers and an empty body, as Connect answers with an empty message.
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/proto")
	})
	rec := serve(t, api, apphttp.Options{}, http.MethodPost, prefix+"GetSnapshot", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestWebviewSemanticsWithoutRoute(t *testing.T) {
	// The emulation itself: a handler that sets no status gets 501, like the Wails asset server.
	h := apphttp.WebviewSemantics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want 501", rec.Code)
	}
}

func TestFailedAPICallIsLogged(t *testing.T) {
	var log bytes.Buffer
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	opts := apphttp.Options{Logger: slog.New(slog.NewTextHandler(&log, nil))}
	rec := serve(t, api, opts, http.MethodPost, prefix+"Nope", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if !strings.Contains(log.String(), "api call failed") || !strings.Contains(log.String(), "status=404") {
		t.Fatalf("log = %q, want the failed call", log.String())
	}
}

func TestCancelledAPICallIsNotAnError(t *testing.T) {
	var log bytes.Buffer
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(499) })
	logger := slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	rec := serve(t, api, apphttp.Options{Logger: logger}, http.MethodPost, prefix+"SearchLinkCandidates", "")
	if rec.Code != 499 {
		t.Fatalf("status = %d, want 499", rec.Code)
	}
	if strings.Contains(log.String(), "level=ERROR") || !strings.Contains(log.String(), "level=DEBUG msg=\"api call cancelled\"") {
		t.Fatalf("log = %q, want the cancelled call at debug level only", log.String())
	}
}

func TestNonAPIGoesToAssets(t *testing.T) {
	rec := serve(t, http.NotFoundHandler(), apphttp.Options{}, http.MethodGet, "/index.html", "")
	if rec.Body.String() != "asset" {
		t.Fatalf("body = %q, want the asset", rec.Body.String())
	}
}

func TestErrorReportIsLoggedAndForwarded(t *testing.T) {
	var log bytes.Buffer
	var got []apphttp.Report
	opts := apphttp.Options{
		Logger:   slog.New(slog.NewTextHandler(&log, nil)),
		LogPath:  "/tmp/dayplan.log",
		OnReport: func(r apphttp.Report) { got = append(got, r) },
	}
	body := `{"kind":"error","message":"boom","stack":"at x"}`
	rec := serve(t, http.NotFoundHandler(), opts, http.MethodPost, apphttp.ReportPath, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"log":"/tmp/dayplan.log"`) {
		t.Fatalf("body = %q, want the log path", rec.Body.String())
	}
	if !strings.Contains(log.String(), "ui error") || !strings.Contains(log.String(), "boom") {
		t.Fatalf("log = %q, want the error", log.String())
	}
	if len(got) != 1 || got[0].Kind != "error" || got[0].Message != "boom" {
		t.Fatalf("reports = %+v", got)
	}
}

func TestBadReportsAreRejected(t *testing.T) {
	for name, tc := range map[string]struct{ method, body string }{
		"get":          {http.MethodGet, ""},
		"not json":     {http.MethodPost, "nope"},
		"unknown kind": {http.MethodPost, `{"kind":"other"}`},
	} {
		t.Run(name, func(t *testing.T) {
			called := false
			opts := apphttp.Options{OnReport: func(apphttp.Report) { called = true }}
			rec := serve(t, http.NotFoundHandler(), opts, tc.method, apphttp.ReportPath, tc.body)
			if rec.Code < 400 || called {
				t.Fatalf("status = %d, forwarded = %v; want rejected", rec.Code, called)
			}
		})
	}
}
