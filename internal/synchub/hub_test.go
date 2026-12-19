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

package synchub

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"net"
	"strconv"
	"sync"
	"testing"
	"time"
)

// fakeAdvertiser records what is advertised now.
type fakeAdvertiser struct {
	mu   sync.Mutex
	live map[int]Service
	next int
	fail error
}

func (f *fakeAdvertiser) Advertise(_ context.Context, s Service) (func(), error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return nil, f.fail
	}
	if f.live == nil {
		f.live = map[int]Service{}
	}
	f.next++
	id := f.next
	f.live[id] = s
	return func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		delete(f.live, id)
	}, nil
}

func (f *fakeAdvertiser) services() []Service {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []Service
	for _, s := range f.live {
		out = append(out, s)
	}
	return out
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	return ln.Addr().(*net.TCPAddr).Port
}

func openHub(t *testing.T, opts ...Option) *Hub {
	t.Helper()
	h, err := Open(context.Background(), t.TempDir(), append([]Option{WithListenHost("127.0.0.1")}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// serves reports whether a TLS handshake on port presents the hub's certificate.
func serves(t *testing.T, h *Hub, port int) bool {
	t.Helper()
	d := tls.Dialer{Config: &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}} //nolint:gosec // the fingerprint is checked below
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return false
	}
	defer func() { _ = c.Close() }()
	certs := c.(*tls.Conn).ConnectionState().PeerCertificates
	sum := sha256.Sum256(certs[0].Raw)
	return hex.EncodeToString(sum[:]) == h.Fingerprint()
}

func TestStartServesAndAdvertises(t *testing.T) {
	ad := &fakeAdvertiser{}
	h := openHub(t, WithAdvertiser(ad), WithInstanceName("Studio Mac"))
	port := freePort(t)
	if err := h.Start(port); err != nil {
		t.Fatal(err)
	}
	if got, err := h.Running(); got != port || err != nil {
		t.Fatalf("Running = %d, %v; want %d", got, err, port)
	}
	if !serves(t, h, port) {
		t.Fatal("the hub doesn't serve its certificate on its port")
	}
	svcs := ad.services()
	want := map[string]string{TXTVersion: AdvertVersion, TXTWorkerID: h.WorkerID(), TXTFingerprint: h.Fingerprint()}
	if len(svcs) != 1 || svcs[0].Instance != "Studio Mac" || svcs[0].Port != port || len(svcs[0].TXT) != len(want) {
		t.Fatalf("advertised %+v", svcs)
	}
	for k, v := range want {
		if svcs[0].TXT[k] != v || v == "" {
			t.Errorf("TXT %s = %q, want %q", k, svcs[0].TXT[k], v)
		}
	}
	if ok, err := h.Advertising(); !ok || err != nil {
		t.Fatalf("Advertising = %v, %v", ok, err)
	}
}

func TestStartOnATakenPort(t *testing.T) {
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	taken := ln.Addr().(*net.TCPAddr).Port
	ad := &fakeAdvertiser{}
	h := openHub(t, WithAdvertiser(ad))
	if err := h.Start(taken); err == nil {
		t.Fatal("Start on a taken port succeeded")
	}
	if port, err := h.Running(); port != 0 || err == nil {
		t.Fatalf("Running = %d, %v; want 0 and the listen error", port, err)
	}
	if len(ad.services()) != 0 {
		t.Fatal("a hub that can't listen is advertised")
	}
	free := freePort(t)
	if err := h.Start(free); err != nil {
		t.Fatal(err)
	}
	if port, err := h.Running(); port != free || err != nil {
		t.Fatalf("after moving to a free port: Running = %d, %v", port, err)
	}
}

func TestStartMovesToANewPort(t *testing.T) {
	ad := &fakeAdvertiser{}
	h := openHub(t, WithAdvertiser(ad))
	first, second := freePort(t), freePort(t)
	if err := h.Start(first); err != nil {
		t.Fatal(err)
	}
	if err := h.Start(second); err != nil {
		t.Fatal(err)
	}
	if serves(t, h, first) {
		t.Error("the old port still serves")
	}
	if !serves(t, h, second) {
		t.Error("the new port doesn't serve")
	}
	if svcs := ad.services(); len(svcs) != 1 || svcs[0].Port != second {
		t.Fatalf("advertised %+v, want one service on %d", svcs, second)
	}
}

func TestStopWithdrawsAndKeepsData(t *testing.T) {
	ad := &fakeAdvertiser{}
	dir := t.TempDir()
	h, err := Open(context.Background(), dir, WithListenHost("127.0.0.1"), WithAdvertiser(ad))
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := h.RegisterDevice(context.Background(), "this Mac")
	if err != nil {
		t.Fatal(err)
	}
	port := freePort(t)
	if err := h.Start(port); err != nil {
		t.Fatal(err)
	}
	if err := h.Stop(); err != nil {
		t.Fatal(err)
	}
	if err := h.Stop(); err != nil {
		t.Fatal("a second Stop failed")
	}
	if p, err := h.Running(); p != 0 || err != nil {
		t.Fatalf("Running after Stop = %d, %v", p, err)
	}
	if serves(t, h, port) || len(ad.services()) != 0 {
		t.Fatal("a stopped hub serves or is advertised")
	}
	fp := h.Fingerprint()
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := Open(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = again.Close() })
	ds, err := again.Devices(context.Background())
	if err != nil || len(ds) != 1 || ds[0].ID != d.ID || again.Fingerprint() != fp {
		t.Fatalf("reopened: devices %+v (%v), fingerprint %s, want %s", ds, err, again.Fingerprint(), fp)
	}
}

func TestAdvertisingFailureDoesNotStopServing(t *testing.T) {
	denied := errors.New("local network access denied")
	h := openHub(t, WithAdvertiser(&fakeAdvertiser{fail: denied}))
	port := freePort(t)
	if err := h.Start(port); err != nil {
		t.Fatal(err)
	}
	if ok, err := h.Advertising(); ok || !errors.Is(err, denied) {
		t.Fatalf("Advertising = %v, %v; want false and the error", ok, err)
	}
	if !serves(t, h, port) {
		t.Fatal("an advertising failure stopped the listener")
	}
}

func TestDevicesAndRevoke(t *testing.T) {
	ctx := context.Background()
	h := openHub(t)
	me, token, err := h.RegisterDevice(ctx, "Studio Mac")
	if err != nil || token == "" || me.Name != "Studio Mac" || me.PairedAt.IsZero() {
		t.Fatalf("RegisterDevice = %+v, %q, %v", me, token, err)
	}
	code, expires, err := h.CreatePairingCode(ctx)
	if err != nil || code == "" || !expires.After(time.Now()) {
		t.Fatalf("CreatePairingCode = %q, %v, %v", code, expires, err)
	}
	ds, err := h.Devices(ctx)
	if err != nil || len(ds) != 1 || ds[0].ID != me.ID {
		t.Fatalf("Devices = %+v, %v", ds, err)
	}
	if err := h.Revoke(ctx, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Revoke(unknown) = %v, want ErrNotFound", err)
	}
	if err := h.Revoke(ctx, me.ID); err != nil {
		t.Fatal(err)
	}
}

func TestClosedHubRefusesStart(t *testing.T) {
	h := openHub(t)
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	if err := h.Start(freePort(t)); !errors.Is(err, errClosed) {
		t.Fatalf("Start after Close = %v", err)
	}
}

func TestRemove(t *testing.T) {
	dir := t.TempDir()
	h, err := Open(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Remove(dir); err != nil {
		t.Fatal(err)
	}
	if err := Remove(dir); err != nil {
		t.Fatalf("removing a missing directory: %v", err)
	}
	if err := Remove(t.TempDir()); err == nil {
		t.Fatal("Remove deleted a directory that isn't a hub's")
	}
	if err := Remove(""); err == nil {
		t.Fatal("Remove accepted no directory")
	}
}
