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
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path"
	"sync"
	"testing"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/syncworker"
)

// SyncStack is a real sync worker on its own data directory, served over HTTPS with the
// worker's own certificate, as cmd/dayplan-sync serves it. Restart closes it and reopens it on
// the same directory.
//
// Clients reach it through a Proxy on a fixed address (URL), so a restarted worker keeps its
// URL and a test can cut the network (Proxy().Cut). Calls counts the requests per procedure.
type SyncStack struct {
	dir    string
	opts   []syncworker.Option
	worker *syncworker.Worker
	srv    *httptest.Server
	proxy  *Proxy

	mu    sync.Mutex
	calls map[string]int
}

// NewSyncStack opens a sync worker on a new data directory with the given options (a clock,
// a short heartbeat, a logger) and serves it on an HTTPS test server.
func NewSyncStack(t testing.TB, opts ...syncworker.Option) *SyncStack {
	t.Helper()
	s := &SyncStack{dir: t.TempDir(), opts: opts, calls: map[string]int{}}
	t.Cleanup(s.close)
	s.open(t)
	s.proxy = newProxy(t, s.srv.Listener.Addr().String())
	return s
}

// Dir is the worker's data directory.
func (s *SyncStack) Dir() string { return s.dir }

// Worker returns the current worker (a new one after Restart), for its Go API (hub mode).
func (s *SyncStack) Worker() *syncworker.Worker { return s.worker }

// URL is the worker's base URL through the proxy: the same across Restart.
func (s *SyncStack) URL() string { return "https://" + s.proxy.Addr() }

// DirectURL is the current server's own base URL, bypassing the proxy (a new one after
// Restart).
func (s *SyncStack) DirectURL() string { return s.srv.URL }

// Proxy is the forwarder in front of the worker, to cut the network.
func (s *SyncStack) Proxy() *Proxy { return s.proxy }

// Calls counts the requests the worker received for procedure ("Push", "Pull", "Watch",
// "Pair", "CreatePairingCode"), across restarts, whatever their outcome.
func (s *SyncStack) Calls(procedure string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls[procedure]
}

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
	s.proxy.retarget(s.srv.Listener.Addr().String())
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
	count := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.calls[path.Base(r.URL.Path)]++
		s.mu.Unlock()
		mux.ServeHTTP(rw, r)
	})
	s.srv = httptest.NewUnstartedServer(count)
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
// is fingerprint, as devices pin the worker: the sync client's own (syncclient.PinnedHTTPClient).
func PinnedHTTPClient(fingerprint string) *http.Client {
	return syncclient.PinnedHTTPClient(fingerprint)
}

// Bearer is a client interceptor that sends token in the Authorization header, on unary calls
// and streams: the sync client's own (syncclient.Bearer).
func Bearer(token string) connect.Interceptor { return syncclient.Bearer(token) }

// Register registers a device on the stack's worker through its Go API (hub mode, no code) and
// returns it with its token.
func (s *SyncStack) Register(t testing.TB, name string) (syncworker.Device, string) {
	t.Helper()
	d, token, err := s.worker.RegisterDevice(context.Background(), name)
	if err != nil {
		t.Fatalf("RegisterDevice(%q): %v", name, err)
	}
	return d, token
}

// SyncStamp builds a record stamp.
func SyncStamp(wall int64, counter uint32, replica string) *syncv1.Stamp {
	return &syncv1.Stamp{WallMs: wall, Counter: counter, Replica: replica}
}

// SyncRecord builds a plaintext (key ID 0), schema-1 record of register (entity, id, group).
func SyncRecord(entity, id, group string, stamp *syncv1.Stamp, value []byte) *syncv1.Record {
	return &syncv1.Record{Entity: entity, EntityId: id, Group: group, Stamp: stamp, SchemaVersion: 1, Value: value}
}

// SyncPush pushes records and returns the head seq; it fails the test on an error.
func SyncPush(t testing.TB, c syncv1connect.SyncServiceClient, records ...*syncv1.Record) uint64 {
	t.Helper()
	res, err := c.Push(context.Background(), connect.NewRequest(&syncv1.PushRequest{Records: records}))
	if err != nil {
		t.Fatalf("Push: %v", err)
	}
	return res.Msg.GetHeadSeq()
}

// SyncPull pulls one page above after; it fails the test on an error.
func SyncPull(t testing.TB, c syncv1connect.SyncServiceClient, after uint64, pageSize int32) *syncv1.PullResponse {
	t.Helper()
	res, err := c.Pull(context.Background(), connect.NewRequest(&syncv1.PullRequest{AfterSeq: after, PageSize: pageSize}))
	if err != nil {
		t.Fatalf("Pull(%d, %d): %v", after, pageSize, err)
	}
	return res.Msg
}

// SyncPullAll pulls every record above after, page by page with pageSize, until more is false,
// and returns them with the final cursor.
func SyncPullAll(t testing.TB, c syncv1connect.SyncServiceClient, after uint64, pageSize int32) ([]*syncv1.Record, uint64) {
	t.Helper()
	var all []*syncv1.Record
	for range 100_000 {
		page := SyncPull(t, c, after, pageSize)
		all = append(all, page.GetRecords()...)
		after = page.GetNextSeq()
		if !page.GetMore() {
			return all, after
		}
	}
	t.Fatalf("Pull never reported more = false")
	return nil, 0
}

// SyncCreatePairingCode creates a pairing code with c; it fails the test on an error.
func SyncCreatePairingCode(t testing.TB, c syncv1connect.SyncServiceClient) *syncv1.CreatePairingCodeResponse {
	t.Helper()
	res, err := c.CreatePairingCode(context.Background(), connect.NewRequest(&syncv1.CreatePairingCodeRequest{}))
	if err != nil {
		t.Fatalf("CreatePairingCode: %v", err)
	}
	return res.Msg
}

// SyncPair pairs a device named name with code; it fails the test on an error.
func SyncPair(t testing.TB, c syncv1connect.SyncServiceClient, code, name string) *syncv1.PairResponse {
	t.Helper()
	res, err := c.Pair(context.Background(), connect.NewRequest(&syncv1.PairRequest{Code: code, DeviceName: name}))
	if err != nil {
		t.Fatalf("Pair(%q): %v", name, err)
	}
	return res.Msg
}

// SyncWatch opens a Watch stream that lives as long as ctx; it fails the test on an error.
func SyncWatch(ctx context.Context, t testing.TB, c syncv1connect.SyncServiceClient) *connect.ServerStreamForClient[syncv1.WatchResponse] {
	t.Helper()
	s, err := c.Watch(ctx, connect.NewRequest(&syncv1.WatchRequest{}))
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// SyncRecv returns the next Watch message, failing the test when the stream ends. It also fails
// on a message carrying fields the API doesn't define (Watch messages never carry records).
func SyncRecv(t testing.TB, s *connect.ServerStreamForClient[syncv1.WatchResponse]) *syncv1.WatchResponse {
	t.Helper()
	if !s.Receive() {
		t.Fatalf("Watch ended: %v", s.Err())
	}
	m := s.Msg()
	if u := m.ProtoReflect().GetUnknown(); len(u) != 0 {
		t.Errorf("Watch message carries %d bytes of unknown fields", len(u))
	}
	return m
}

// SyncWatchEnd receives Watch messages until the stream ends and returns its error.
func SyncWatchEnd(s *connect.ServerStreamForClient[syncv1.WatchResponse]) error {
	for s.Receive() {
	}
	return s.Err()
}

// LogBuffer is a concurrency-safe buffer for a test logger (slog.NewTextHandler(buf, …)).
type LogBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *LogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// String returns everything written so far.
func (b *LogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
