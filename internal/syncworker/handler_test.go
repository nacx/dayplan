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

package syncworker

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
)

// Pair needs no token, so its request is capped at maxPairBytes on the wire and once decoded:
// a gzip body far smaller than the cap must not inflate past it.
func TestPairRequestSizeCap(t *testing.T) {
	w := openWorker(t, t.TempDir())
	mux := http.NewServeMux()
	mux.Handle(w.Handler())
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	plain := syncv1connect.NewSyncServiceClient(srv.Client(), srv.URL)
	gzip := syncv1connect.NewSyncServiceClient(srv.Client(), srv.URL, connect.WithSendGzip())
	unknownCode := strings.Repeat("A", 26)

	tests := []struct {
		name   string
		client syncv1connect.SyncServiceClient
		req    *syncv1.PairRequest
		want   connect.Code
	}{
		{
			name:   "under the cap reaches Pair",
			client: plain,
			req:    &syncv1.PairRequest{Code: unknownCode, DeviceName: "phone"},
			want:   connect.CodePermissionDenied,
		},
		{
			name:   "over the cap",
			client: plain,
			req:    &syncv1.PairRequest{Code: unknownCode, DeviceName: strings.Repeat("x", maxPairBytes)},
			want:   connect.CodeResourceExhausted,
		},
		{
			name:   "gzip under the cap on the wire, over it decoded",
			client: gzip,
			req:    &syncv1.PairRequest{Code: unknownCode, DeviceName: strings.Repeat("x", 64*maxPairBytes)},
			want:   connect.CodeResourceExhausted,
		},
		{
			name:   "gzip under the cap reaches Pair",
			client: gzip,
			req:    &syncv1.PairRequest{Code: unknownCode, DeviceName: "phone"},
			want:   connect.CodePermissionDenied,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.client.Pair(context.Background(), connect.NewRequest(tt.req))
			if got := connect.CodeOf(err); got != tt.want {
				t.Fatalf("Pair() = %v (%v), want %v", got, err, tt.want)
			}
		})
	}
}

func TestNewServerServesTheWorker(t *testing.T) {
	w := openWorker(t, t.TempDir())
	srv := w.NewServer(slog.New(slog.DiscardHandler))
	if srv.TLSConfig == nil || srv.Handler == nil || srv.ReadHeaderTimeout == 0 || srv.ErrorLog == nil {
		t.Fatalf("server not fully configured: %+v", srv)
	}
	path, _ := w.Handler()
	req := httptest.NewRequest(http.MethodPost, path+"Pull", nil)
	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, req)
	if rec.Code == http.StatusNotFound {
		t.Fatalf("worker handler not mounted at %s", path)
	}
}
