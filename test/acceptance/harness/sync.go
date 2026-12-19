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

package harness

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"

	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/syncworker"
)

// SyncStack is a real sync worker on its own data directory, served over HTTPS with the
// worker's own certificate, as cmd/dayplan-sync serves it. Restart closes it and reopens it on
// the same directory.
type SyncStack struct {
	dir    string
	opts   []syncworker.Option
	worker *syncworker.Worker
	srv    *httptest.Server
}

// NewSyncStack opens a sync worker on a new data directory with the given options (a clock,
// a short heartbeat, a logger) and serves it on an HTTPS test server.
func NewSyncStack(t testing.TB, opts ...syncworker.Option) *SyncStack {
	t.Helper()
	s := &SyncStack{dir: t.TempDir(), opts: opts}
	t.Cleanup(s.close)
	s.open(t)
	return s
}

// Dir is the worker's data directory.
func (s *SyncStack) Dir() string { return s.dir }

// Worker returns the current worker (a new one after Restart), for its Go API (hub mode).
func (s *SyncStack) Worker() *syncworker.Worker { return s.worker }

// URL is the current server's base URL.
func (s *SyncStack) URL() string { return s.srv.URL }

// Client returns a generated client for the current server that pins the worker's certificate
// and sends token as a Bearer token (no header when token is empty).
func (s *SyncStack) Client(token string) syncv1connect.SyncServiceClient {
	return SyncClient(s.URL(), s.worker.Fingerprint(), token)
}

// Restart closes the server and worker and reopens them on the same directory with the same
// options.
func (s *SyncStack) Restart(t testing.TB) {
	t.Helper()
	s.close()
	s.open(t)
}

func (s *SyncStack) open(t testing.TB) {
	t.Helper()
	w, err := syncworker.Open(context.Background(), s.dir, s.opts...)
	if err != nil {
		t.Fatal(err)
	}
	s.worker = w
	mux := http.NewServeMux()
	mux.Handle(w.Handler())
	s.srv = httptest.NewUnstartedServer(mux)
	s.srv.EnableHTTP2 = true
	s.srv.TLS = w.TLSConfig()
	s.srv.StartTLS()
}

// close drops the client connections first, so open Watch streams end, then closes the worker.
func (s *SyncStack) close() {
	if s.srv != nil {
		s.srv.CloseClientConnections()
		s.srv.Close()
		s.srv = nil
	}
	if s.worker != nil {
		_ = s.worker.Close()
		s.worker = nil
	}
}

// SyncClient returns a generated sync client for baseURL that pins the certificate fingerprint
// and sends token as a Bearer token (none when empty).
func SyncClient(baseURL, fingerprint, token string) syncv1connect.SyncServiceClient {
	var opts []connect.ClientOption
	if token != "" {
		opts = append(opts, connect.WithInterceptors(Bearer(token)))
	}
	return syncv1connect.NewSyncServiceClient(PinnedHTTPClient(fingerprint), baseURL, opts...)
}

// PinnedHTTPClient returns an HTTP/2 client that accepts only the certificate whose DER SHA-256
// is fingerprint (lowercase hex), whatever its name or issuer, as devices pin the worker.
func PinnedHTTPClient(fingerprint string) *http.Client {
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: true, //nolint:gosec // verified by pin below, like a device pinning the QR fingerprint
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return errors.New("no certificate")
			}
			sum := sha256.Sum256(cs.PeerCertificates[0].Raw)
			if hex.EncodeToString(sum[:]) != fingerprint {
				return errors.New("certificate fingerprint mismatch")
			}
			return nil
		},
	}
	return &http.Client{Transport: &http.Transport{TLSClientConfig: cfg, ForceAttemptHTTP2: true}}
}

// Bearer is a client interceptor that sends token in the Authorization header, on unary calls
// and streams.
func Bearer(token string) connect.Interceptor { return bearer(token) }

type bearer string

func (b bearer) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		req.Header().Set("Authorization", "Bearer "+string(b))
		return next(ctx, req)
	}
}

func (b bearer) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return func(ctx context.Context, spec connect.Spec) connect.StreamingClientConn {
		conn := next(ctx, spec)
		conn.RequestHeader().Set("Authorization", "Bearer "+string(b))
		return conn
	}
}

func (b bearer) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return next
}
