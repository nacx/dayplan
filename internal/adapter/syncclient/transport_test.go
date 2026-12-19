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

package syncclient

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
)

// recordingWorker is a SyncService that records the Authorization header of each call.
type recordingWorker struct {
	syncv1connect.UnimplementedSyncServiceHandler
	mu    sync.Mutex
	calls int
	auth  []string
}

func (w *recordingWorker) record(h http.Header) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls++
	w.auth = append(w.auth, h.Get("Authorization"))
}

func (w *recordingWorker) Pull(_ context.Context, req *connect.Request[syncv1.PullRequest]) (*connect.Response[syncv1.PullResponse], error) {
	w.record(req.Header())
	return connect.NewResponse(&syncv1.PullResponse{}), nil
}

func (w *recordingWorker) Watch(_ context.Context, req *connect.Request[syncv1.WatchRequest], s *connect.ServerStream[syncv1.WatchResponse]) error {
	w.record(req.Header())
	return s.Send(&syncv1.WatchResponse{HeadSeq: 1})
}

// newTLSWorker serves w over HTTP/2 TLS with httptest's certificate and returns the server and
// that certificate's fingerprint.
func newTLSWorker(t *testing.T, w *recordingWorker) (*httptest.Server, string) {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(syncv1connect.NewSyncServiceHandler(w))
	srv := httptest.NewUnstartedServer(mux)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)
	sum := sha256.Sum256(srv.Certificate().Raw)
	return srv, hex.EncodeToString(sum[:])
}

func TestPinnedHTTPClient(t *testing.T) {
	w := &recordingWorker{}
	srv, fp := newTLSWorker(t, w)
	tests := []struct {
		name string
		fp   string
		ok   bool
	}{
		{"lowercase pin", fp, true},
		{"uppercase pin", strings.ToUpper(fp), true},
		{"other pin", strings.Repeat("0", 64), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := w.calls
			c := syncv1connect.NewSyncServiceClient(PinnedHTTPClient(tt.fp), srv.URL)
			_, err := c.Pull(context.Background(), connect.NewRequest(&syncv1.PullRequest{}))
			if tt.ok && err != nil {
				t.Fatalf("Pull = %v, want success", err)
			}
			if !tt.ok {
				if !errors.Is(err, ErrFingerprint) {
					t.Fatalf("Pull = %v, want ErrFingerprint", err)
				}
				if w.calls != before {
					t.Error("the worker saw a request despite the pin mismatch")
				}
			}
		})
	}
}

func TestBearer(t *testing.T) {
	tests := []struct {
		token string
		want  string
	}{
		{"t0k3n", "Bearer t0k3n"},
		{"", ""},
	}
	for _, tt := range tests {
		t.Run("token="+tt.token, func(t *testing.T) {
			w := &recordingWorker{}
			srv, fp := newTLSWorker(t, w)
			c := syncv1connect.NewSyncServiceClient(PinnedHTTPClient(fp), srv.URL, connect.WithInterceptors(Bearer(tt.token)))
			if _, err := c.Pull(context.Background(), connect.NewRequest(&syncv1.PullRequest{})); err != nil {
				t.Fatalf("Pull: %v", err)
			}
			stream, err := c.Watch(context.Background(), connect.NewRequest(&syncv1.WatchRequest{}))
			if err != nil {
				t.Fatalf("Watch: %v", err)
			}
			if !stream.Receive() {
				t.Fatalf("Watch receive: %v", stream.Err())
			}
			_ = stream.Close()
			if len(w.auth) != 2 || w.auth[0] != tt.want || w.auth[1] != tt.want {
				t.Errorf("Authorization headers (unary, stream) = %q, want %q", w.auth, tt.want)
			}
		})
	}
}

// The pinned client refuses a request that isn't https before dialling: an http URL would skip
// TLS, and with it the pin.
func TestPinnedHTTPClientRefusesHTTP(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer srv.Close()
	c := syncv1connect.NewSyncServiceClient(PinnedHTTPClient(strings.Repeat("0", 64)), srv.URL)
	_, err := c.Pull(context.Background(), connect.NewRequest(&syncv1.PullRequest{}))
	if !errors.Is(err, errNotHTTPS) || hits.Load() != 0 {
		t.Errorf("Pull over http = %v (%d hits), want errNotHTTPS and no request", err, hits.Load())
	}
}
