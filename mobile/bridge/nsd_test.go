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

package bridge

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/synclink"
)

type fakeNsd struct {
	lines string
	err   error
	delay time.Duration
	got   chan int64
}

func (f *fakeNsd) Discover(_ string, timeoutMs int64) (string, error) {
	if f.got != nil {
		f.got <- timeoutMs
	}
	time.Sleep(f.delay)
	return f.lines, f.err
}

func TestNsdURLs(t *testing.T) {
	got := nsdURLs("192.168.1.20:7443\n\n[fe80::1]:7443\nmac.local:7443\njunk\nhost:0\nhost:99999\nh/x:1\n  10.0.0.2:8000  \n")
	want := []string{"https://192.168.1.20:7443", "https://[fe80::1]:7443", "https://mac.local:7443", "https://10.0.0.2:8000"}
	if !slices.Equal(got, want) {
		t.Errorf("nsdURLs = %v, want %v", got, want)
	}
	if got := nsdURLs(""); got != nil {
		t.Errorf("nsdURLs(\"\") = %v, want none", got)
	}
}

func TestNsdAdapterTimeoutAndCancel(t *testing.T) {
	f := &fakeNsd{lines: "192.168.1.20:7443", got: make(chan int64, 1)}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	urls, err := nsdAdapter{k: f}.Discover(ctx, "ab")
	if err != nil || !slices.Equal(urls, []string{"https://192.168.1.20:7443"}) {
		t.Fatalf("Discover = %v, %v", urls, err)
	}
	if ms := <-f.got; ms <= 2000 || ms > 3000 {
		t.Errorf("Kotlin timeout = %d ms, want the ctx's ~3000", ms)
	}

	slow := &fakeNsd{lines: "192.168.1.20:7443", delay: 2 * time.Second}
	ctx, cancel = context.WithCancel(context.Background())
	go func() { time.Sleep(20 * time.Millisecond); cancel() }()
	start := time.Now()
	if _, err := (nsdAdapter{k: slow}).Discover(ctx, "ab"); !errors.Is(err, context.Canceled) {
		t.Errorf("Discover cancelled = %v, want context.Canceled", err)
	}
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Errorf("a cancelled Discover returned after %v", d)
	}

	failing := &fakeNsd{err: errors.New("no permission")}
	if _, err := (nsdAdapter{k: failing}).Discover(context.Background(), "ab"); err == nil {
		t.Error("a failing Kotlin discoverer returned no error")
	}
}

func TestParseLink(t *testing.T) {
	fp := strings.Repeat("ab", 32)
	pair, err := synclink.Link{Kind: synclink.KindPair, Addresses: []string{"192.168.1.20", "mac.local:8000", "https://h.example:9000"}, Fingerprint: fp, Code: "K7QF2M7XRTA4VB3HJ6PCWN5DZA", Key: make([]byte, synclink.KeyLen)}.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	info, err := ParseLink("  " + pair[:20] + "\n" + pair[20:] + "  ")
	if err != nil {
		t.Fatalf("ParseLink: %v", err)
	}
	if info.Kind != "pair" || info.Addresses != "192.168.1.20:7443\nmac.local:8000\nh.example:9000" {
		t.Errorf("ParseLink = %+v", info)
	}
	if strings.Contains(info.Addresses, "K7QF2M") {
		t.Error("ParseLink leaked the code")
	}
	setup, err := synclink.Link{Kind: synclink.KindSetup, Addresses: []string{"10.0.0.2"}, Fingerprint: fp, Code: "K7QF2M7XRTA4VB3HJ6PCWN5DZA"}.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if info, err := ParseLink(setup); err != nil || info.Kind != "setup" {
		t.Errorf("ParseLink(setup) = %+v, %v", info, err)
	}
	for _, bad := range []string{"", "https://example.com", "dayplan://pair?v=1", strings.Repeat("a", synclink.MaxLen+1)} {
		if _, err := ParseLink(bad); err == nil || err.Error() != ErrNotALinkMessage {
			t.Errorf("ParseLink(%.20q) = %v, want %q", bad, err, ErrNotALinkMessage)
		}
	}
}
