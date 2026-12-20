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
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

const (
	testReplica = "00000000-0000-4000-8000-0000000000a1"
	otherA      = "00000000-0000-4000-8000-0000000000b1"
	otherB      = "00000000-0000-4000-8000-0000000000b2"
)

// fakeStore is an in-memory Store.
type fakeStore struct {
	mu       sync.Mutex
	outbox   []core.GroupWrite
	seq      uint64
	st       core.SyncState
	saved    []core.SyncProgress
	failSave error
}

func (f *fakeStore) add(ws ...core.GroupWrite) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, w := range ws {
		f.seq++
		w.Seq = f.seq
		f.outbox = append(f.outbox, w)
	}
}

func (f *fakeStore) Outbox(_ context.Context, limit int) ([]core.GroupWrite, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.outbox[:min(limit, len(f.outbox))]), nil
}

func (f *fakeStore) AckOutbox(_ context.Context, upTo uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.outbox = slices.DeleteFunc(f.outbox, func(w core.GroupWrite) bool { return w.Seq <= upTo })
	return nil
}

func (f *fakeStore) PendingWrites(context.Context) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.outbox), nil
}

func (f *fakeStore) SyncState(context.Context) (core.SyncState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.st, nil
}

func (f *fakeStore) SaveProgress(_ context.Context, deviceID string, p core.SyncProgress) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failSave != nil {
		return f.failSave
	}
	if f.st.Paired && f.st.Pairing.DeviceID == deviceID {
		f.st.Progress = p
		f.saved = append(f.saved, p)
	}
	return nil
}

func (f *fakeStore) pending() []core.GroupWrite {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.outbox)
}

// fakeReplica records the batches applied to it.
type fakeReplica struct {
	mu      sync.Mutex
	batches []core.RemoteBatch
	fail    error
	events  chan core.ChangeEvent
}

func (f *fakeReplica) ApplyRemote(_ context.Context, b core.RemoteBatch) (core.RemoteResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return core.RemoteResult{}, f.fail
	}
	f.batches = append(f.batches, b)
	return core.RemoteResult{Received: len(b.Writes)}, nil
}

func (f *fakeReplica) Subscribe(context.Context) <-chan core.ChangeEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.events == nil {
		f.events = make(chan core.ChangeEvent, 16)
	}
	return f.events
}

func (f *fakeReplica) applied() []core.RemoteBatch {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.batches)
}

// fakeWorker is a programmable SyncService: it stores pushed records in arrival order (with
// seqs) and serves them to Pull; push, if set, answers each Push instead.
type fakeWorker struct {
	syncv1connect.UnimplementedSyncServiceHandler
	mu      sync.Mutex
	records []*syncv1.Record
	pushes  int
	watches int
	pulls   []*syncv1.PullRequest
	block   chan struct{} // when set, Push and Pull wait on it (or the call's end)
	// entered counts Push calls that arrived (before block); inPush and peak track how many
	// were in flight at once.
	entered, inPush, peak int
	push                  func(*syncv1.PushRequest) error
	pull                  func(*syncv1.PullRequest) (*syncv1.PullResponse, error)
}

func (w *fakeWorker) Push(ctx context.Context, req *connect.Request[syncv1.PushRequest]) (*connect.Response[syncv1.PushResponse], error) {
	w.mu.Lock()
	w.entered++
	w.inPush++
	w.peak = max(w.peak, w.inPush)
	w.mu.Unlock()
	w.wait(ctx)
	w.mu.Lock()
	defer w.mu.Unlock()
	w.inPush--
	w.pushes++
	if w.push != nil {
		if err := w.push(req.Msg); err != nil {
			return nil, err
		}
	}
	for _, r := range req.Msg.GetRecords() {
		r.Seq = uint64(len(w.records) + 1)
		w.records = append(w.records, r)
	}
	return connect.NewResponse(&syncv1.PushResponse{HeadSeq: uint64(len(w.records))}), nil
}

func (w *fakeWorker) Pull(_ context.Context, req *connect.Request[syncv1.PullRequest]) (*connect.Response[syncv1.PullResponse], error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.pulls = append(w.pulls, req.Msg)
	if w.pull != nil {
		res, err := w.pull(req.Msg)
		if err != nil {
			return nil, err
		}
		return connect.NewResponse(res), nil
	}
	after, size := req.Msg.GetAfterSeq(), int(req.Msg.GetPageSize())
	if size == 0 {
		size = 500
	}
	res := &syncv1.PullResponse{NextSeq: after}
	for _, r := range w.records {
		if r.GetSeq() > after && len(res.Records) < size {
			res.Records = append(res.Records, r)
			res.NextSeq = r.GetSeq()
		}
	}
	res.More = res.NextSeq < uint64(len(w.records))
	return connect.NewResponse(res), nil
}

// arrivals returns how many Pushes arrived and the most in flight at once.
func (w *fakeWorker) arrivals() (entered, peak int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.entered, w.peak
}

// wait blocks on w.block, if set, until it closes or ctx ends.
func (w *fakeWorker) wait(ctx context.Context) {
	w.mu.Lock()
	b := w.block
	w.mu.Unlock()
	if b != nil {
		select {
		case <-b:
		case <-ctx.Done():
		}
	}
}

// Watch sends the head, then a head after every push, until the call ends.
func (w *fakeWorker) Watch(ctx context.Context, _ *connect.Request[syncv1.WatchRequest], s *connect.ServerStream[syncv1.WatchResponse]) error {
	w.mu.Lock()
	w.watches++
	w.mu.Unlock()
	var sent uint64 = 1<<64 - 1
	for {
		w.mu.Lock()
		head := uint64(len(w.records))
		w.mu.Unlock()
		if head != sent {
			if err := s.Send(&syncv1.WatchResponse{HeadSeq: head}); err != nil {
				return err
			}
			sent = head
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func (w *fakeWorker) counts() (pushes, pulls, watches int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.pushes, len(w.pulls), w.watches
}

func (w *fakeWorker) stored() []*syncv1.Record {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.records)
}

// serve runs w over HTTP/2 TLS and returns a pairing for it.
func serve(t *testing.T, w *fakeWorker) core.Pairing {
	t.Helper()
	return serveHandler(t, w)
}

// serveHandler runs any SyncService over HTTP/2 TLS and returns a pairing for it.
func serveHandler(t *testing.T, w syncv1connect.SyncServiceHandler) core.Pairing {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(syncv1connect.NewSyncServiceHandler(w))
	srv := httptest.NewUnstartedServer(mux)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)
	sum := sha256.Sum256(srv.Certificate().Raw)
	return core.Pairing{DeviceID: "dev", Token: "tok", Fingerprint: hex.EncodeToString(sum[:]), URLs: []string{srv.URL}}
}

// titleWrite is a valid write of task id's title group by replica.
func titleWrite(replica string, n int) core.GroupWrite {
	id := fmt.Sprintf("00000000-0000-4000-8000-%012d", n)
	return core.GroupWrite{
		Entity: domain.EntityTask, ID: id, Group: domain.GroupTitle,
		Value: []byte(fmt.Sprintf(`{"title":"t%d"}`, n)), Version: 1,
		Stamp: domain.Stamp{Wall: 1_000 + int64(n), Replica: replica},
	}
}
