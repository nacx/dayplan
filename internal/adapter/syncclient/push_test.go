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
	"errors"
	"fmt"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/internal/core"
)

func TestSealOpenRoundTrip(t *testing.T) {
	w := titleWrite(testReplica, 7)
	w.Seq = 99
	r := seal(w)
	if r.GetKeyId() != 0 || r.GetSchemaVersion() != 1 {
		t.Errorf("seal = %v, want key 0 and schema 1", r)
	}
	got, err := open(r)
	w.Seq = 0
	if err != nil || fmt.Sprint(got) != fmt.Sprint(w) {
		t.Errorf("open(seal(w)) = %+v, %v; want %+v", got, err, w)
	}
	r.KeyId = 1
	if _, err := open(r); !errors.Is(err, errEncrypted) {
		t.Errorf("open(key 1) = %v, want errEncrypted", err)
	}
	if _, err := open(&syncv1.Record{Entity: "task"}); err == nil {
		t.Error("open(no stamp) succeeded")
	}
}

func TestChunk(t *testing.T) {
	small := titleWrite(testReplica, 1)
	big := small
	big.Value = []byte(`{"title":"` + strings.Repeat("x", 600<<10) + `"}`)
	size := proto.Size(seal(small)) + recordOverhead
	many := func(n int, w core.GroupWrite) []core.GroupWrite {
		out := make([]core.GroupWrite, n)
		for i := range out {
			out[i] = w
			out[i].Seq = uint64(i + 1)
		}
		return out
	}
	tests := []struct {
		name       string
		ws         []core.GroupWrite
		maxRecords int
		maxBytes   int
		want       []int // chunk lengths
	}{
		{"empty", nil, 10, 1 << 20, nil},
		{"by count", many(25, small), 10, 1 << 20, []int{10, 10, 5}},
		{"by bytes", many(5, small), 100, 2 * size, []int{2, 2, 1}},
		{"exactly at the byte limit", many(4, small), 100, 2 * size, []int{2, 2}},
		{"an oversize record goes alone", []core.GroupWrite{small, big, small}, 100, 300 << 10, []int{1, 1, 1}},
		{"production limits", many(2500, small), maxPushRecords, maxPushBytes, []int{1000, 1000, 500}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []int
			n := 0
			for _, c := range chunk(tt.ws, tt.maxRecords, tt.maxBytes) {
				got = append(got, len(c))
				for _, w := range c {
					if w.Seq != tt.ws[n].Seq || string(w.Value) != string(tt.ws[n].Value) {
						t.Fatalf("chunks reorder the writes at %d", n)
					}
					n++
				}
			}
			if fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("chunk lengths = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClassify(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want class
	}{
		{"unauthenticated", connect.NewError(connect.CodeUnauthenticated, nil), classUnauthorized},
		{"invalid argument", connect.NewError(connect.CodeInvalidArgument, nil), classRejected},
		{"unavailable", connect.NewError(connect.CodeUnavailable, nil), classOffline},
		{"deadline", connect.NewError(connect.CodeDeadlineExceeded, nil), classOffline},
		{"internal", connect.NewError(connect.CodeInternal, nil), classOffline},
		{"unknown", connect.NewError(connect.CodeUnknown, nil), classOffline},
		{"resource exhausted", connect.NewError(connect.CodeResourceExhausted, nil), classOffline},
		{"unimplemented", connect.NewError(connect.CodeUnimplemented, nil), classOffline},
		{"fingerprint", connect.NewError(connect.CodeUnavailable, ErrFingerprint), classOffline},
		{"plain transport error", errors.New("dial tcp: connection refused"), classOffline},
		{"canceled context", context.Canceled, classCanceled},
		{"canceled call", connect.NewError(connect.CodeCanceled, context.Canceled), classCanceled},
	}
	for _, tt := range tests {
		if got := classify(tt.err); got != tt.want {
			t.Errorf("%s: classify = %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestPushAcksConfirmedChunks(t *testing.T) {
	w := &fakeWorker{}
	p := serve(t, w)
	store := &fakeStore{}
	for i := range 2300 {
		store.add(titleWrite(testReplica, i))
	}
	c := New(&fakeReplica{}, store)
	if _, err := c.push(context.Background(), newSession(p, "", nil, nil)); err != nil {
		t.Fatalf("push: %v", err)
	}
	if got := len(w.stored()); got != 2300 {
		t.Errorf("worker stored %d records, want 2300", got)
	}
	if w.pushes != 3 {
		t.Errorf("%d pushes, want 3 (1000 + 1000 + 300)", w.pushes)
	}
	if n := len(store.pending()); n != 0 {
		t.Errorf("%d writes still pending after a full push", n)
	}
}

// A failure mid-way leaves the unconfirmed writes in the outbox and keeps what was acked.
func TestPushFailureKeepsTheRest(t *testing.T) {
	calls := 0
	w := &fakeWorker{push: func(*syncv1.PushRequest) error {
		calls++
		if calls == 2 {
			return connect.NewError(connect.CodeUnavailable, errors.New("down"))
		}
		return nil
	}}
	p := serve(t, w)
	store := &fakeStore{}
	for i := range 1500 {
		store.add(titleWrite(testReplica, i))
	}
	c := New(&fakeReplica{}, store)
	_, err := c.push(context.Background(), newSession(p, "", nil, nil))
	if classify(err) != classOffline {
		t.Fatalf("push = %v, want an offline error", err)
	}
	if n := len(store.pending()); n != 500 {
		t.Errorf("%d writes pending, want the 500 of the failed chunk", n)
	}
}

// Calls go to the URL that last answered first, and move on from an unreachable one.
func TestSessionFailover(t *testing.T) {
	w := &fakeWorker{}
	p := serve(t, w)
	p.URLs = []string{"https://127.0.0.1:1", p.URLs[0]}
	s := newSession(p, "", nil, nil)
	store := &fakeStore{}
	store.add(titleWrite(testReplica, 1))
	c := New(&fakeReplica{}, store)
	if _, err := c.push(context.Background(), s); err != nil {
		t.Fatalf("push: %v", err)
	}
	if s.url() != p.URLs[1] {
		t.Errorf("preferred URL = %s, want the one that answered (%s)", s.url(), p.URLs[1])
	}
	store.add(titleWrite(testReplica, 2))
	if _, err := c.push(context.Background(), s); err != nil || w.pushes != 2 {
		t.Errorf("second push = %v, %d pushes", err, w.pushes)
	}
}

// A server whose certificate isn't the pinned one is never trusted (httptest servers share one
// certificate, so the pin is changed instead).
func TestSessionPinsTheCertificate(t *testing.T) {
	w := &fakeWorker{}
	p := serve(t, w)
	p.Fingerprint = strings.Repeat("0", 64)
	store := &fakeStore{}
	store.add(titleWrite(testReplica, 1))
	_, err := New(&fakeReplica{}, store).push(context.Background(), newSession(p, "", nil, nil))
	if !errors.Is(err, ErrFingerprint) || w.pushes != 0 {
		t.Errorf("push to a server with another certificate = %v (%d pushes), want ErrFingerprint and none", err, w.pushes)
	}
	if d := describe(err); d != "certificate fingerprint mismatch" {
		t.Errorf("describe = %q", d)
	}
}
