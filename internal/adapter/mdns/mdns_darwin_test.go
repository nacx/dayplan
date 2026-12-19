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

//go:build darwin && cgo

package mdns

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"slices"
	"testing"
	"time"
)

// The system responder round trip: advertise a service, browse it back with its TXT record and
// a URL on its port, discover it by fingerprint, and find it gone once stopped. It needs a
// running mDNS responder and local network access, so -short skips it.
func TestAdvertiseBrowseDiscover(t *testing.T) {
	if testing.Short() {
		t.Skip("talks to the system mDNS responder")
	}
	r := New(nil)
	fpb := make([]byte, 32)
	_, _ = rand.Read(fpb)
	fp := hex.EncodeToString(fpb)
	instance := "dayplan test " + fp[:8]
	ctx := context.Background()
	stop, err := r.Advertise(ctx, Service{Instance: instance, Port: 47443, TXT: map[string]string{"v": "1", "id": "worker-" + fp[:8], "fp": fp}})
	if errors.Is(err, dnsError(-65570)) || errors.Is(err, dnsError(-65563)) {
		t.Skipf("no usable mDNS responder: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	var got *Found
	for range 5 {
		found, err := r.Browse(ctx, 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		if i := slices.IndexFunc(found, func(f Found) bool { return f.Instance == instance }); i >= 0 {
			got = &found[i]
			break
		}
	}
	if got == nil {
		t.Fatalf("%q not found by Browse", instance)
	}
	if got.WorkerID != "worker-"+fp[:8] || got.Fingerprint != fp || len(got.URLs) == 0 {
		t.Fatalf("found %+v", *got)
	}
	urls, err := r.Discover(ctx, fp)
	if err != nil || len(urls) == 0 || urls[0] != got.URLs[0] {
		t.Fatalf("Discover = %v, %v; want %v", urls, err, got.URLs)
	}
	stop()
	stop() // idempotent
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		found, err := r.Browse(ctx, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(found, func(f Found) bool { return f.Instance == instance }) {
			return
		}
	}
	t.Fatalf("%q still advertised after stop", instance)
}

func TestNames(t *testing.T) {
	r := New(nil)
	if r.ComputerName() == "" || r.LocalHostName() == "" {
		t.Fatalf("names: computer %q, local host %q", r.ComputerName(), r.LocalHostName())
	}
}

// The sync client calls Discover under a deadline of syncclient.DiscoveryTimeout (3 s, mdns can't
// import it): the browse must leave time to resolve, or it finds nothing (review r1 PRAC-1).
func TestDiscoverUnderTheClientsDeadline(t *testing.T) {
	if testing.Short() {
		t.Skip("talks to the system mDNS responder")
	}
	r := New(nil)
	fpb := make([]byte, 32)
	_, _ = rand.Read(fpb)
	fp := hex.EncodeToString(fpb)
	stop, err := r.Advertise(context.Background(), Service{Instance: "dayplan deadline " + fp[:8], Port: 47445, TXT: map[string]string{"v": "1", "id": "w", "fp": fp}})
	if err != nil {
		t.Skipf("no usable mDNS responder: %v", err)
	}
	defer stop()
	for i := range 3 {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		start := time.Now()
		urls, err := r.Discover(ctx, fp)
		cancel()
		if err != nil || len(urls) == 0 {
			t.Fatalf("call %d: Discover under a 3 s deadline = %v, %v after %s; want the advertised URL", i, urls, err, time.Since(start))
		}
		if took := time.Since(start); took > 3*time.Second+200*time.Millisecond {
			t.Fatalf("call %d: Discover took %s, past its deadline", i, took)
		}
	}
}
