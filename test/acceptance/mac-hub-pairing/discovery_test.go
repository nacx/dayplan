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

package machubpairing_test

import (
	"context"
	"fmt"
	"maps"
	"net"
	"slices"
	"sync"
	"testing"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/synchub"
	"github.com/nacx/dayplan/test/acceptance/harness"
	"github.com/nacx/dayplan/test/syncfake"
)

// discoverer is a syncclient.Discoverer that answers with fixed URLs, then next's results, and
// records the fingerprints it was asked for.
type discoverer struct {
	next  syncclient.Discoverer
	first []string

	mu    sync.Mutex
	asked []string
}

func (d *discoverer) Discover(ctx context.Context, fingerprint string) ([]string, error) {
	d.mu.Lock()
	d.asked = append(d.asked, fingerprint)
	out := slices.Clone(d.first)
	d.mu.Unlock()
	if d.next != nil {
		more, err := d.next.Discover(ctx, fingerprint)
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	return out, nil
}

// fingerprints returns the fingerprints asked for so far.
func (d *discoverer) fingerprints() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.asked)
}

// requests counts every request a worker received.
func requests(st *harness.SyncStack) int {
	n := 0
	for _, p := range []string{"Push", "Pull", "Watch", "Pair", "CreatePairingCode"} {
		n += st.Calls(p)
	}
	return n
}

// AC-26: a running hub is advertised on the hub port under the Mac's name with the worker ID,
// the fingerprint and the format version in TXT and nothing secret; a stopped hub is not. (The
// real `_dayplan-sync._tcp` registration through the macOS responder is the darwin integration
// test of internal/adapter/mdns.)
func TestAC26_MDNSAdvertisement(t *testing.T) {
	bus := syncfake.NewBus()
	m := harness.NewMac(t, bus, harness.Now)
	m.Network().Set(nil, "", "Studio Mac")
	becomeHub(t, m)
	hub := status(t, m).GetHub()
	if !hub.GetAdvertising() || hub.GetDiscoveryError() != "" {
		t.Errorf("hub %v, want advertising with no discovery error", hub)
	}

	svcs := bus.Services()
	if len(svcs) != 1 {
		t.Fatalf("advertised %v, want the hub once", svcs)
	}
	s := svcs[0]
	if s.Instance != "Studio Mac" || s.Port != m.HubPort() {
		t.Errorf("advertised %q on port %d, want %q on %d", s.Instance, s.Port, "Studio Mac", m.HubPort())
	}
	if keys := slices.Sorted(maps.Keys(s.TXT)); !slices.Equal(keys, []string{synchub.TXTFingerprint, synchub.TXTWorkerID, synchub.TXTVersion}) {
		t.Errorf("TXT keys %q, want exactly the version, worker ID and fingerprint", keys)
	}
	if s.TXT[synchub.TXTVersion] != synchub.AdvertVersion || s.TXT[synchub.TXTWorkerID] == "" || s.TXT[synchub.TXTFingerprint] != hub.GetFingerprint() {
		t.Errorf("TXT %v, want version %s, a worker ID and fingerprint %s", s.TXT, synchub.AdvertVersion, hub.GetFingerprint())
	}
	_, l := pairingLink(t, m)
	wantNoSecrets(t, "the advertisement", fmt.Sprint(s), map[string][]byte{
		"sync key": syncKey(t, m.Desktop), "pairing code": []byte(l.Code), "hub's device token": []byte(syncState(t, m.Desktop).Pairing.Token),
	})

	if hub := stopHub(t, m).GetHub(); hub.GetAdvertising() {
		t.Error("a stopped hub says it is advertising")
	}
	if svcs := bus.Services(); len(svcs) != 0 {
		t.Errorf("a stopped hub is advertised: %v", svcs)
	}
	startHub(t, m)
	if svcs := bus.Services(); len(svcs) != 1 || svcs[0].Port != m.HubPort() {
		t.Errorf("a restarted hub is advertised as %v, want once on port %d", svcs, m.HubPort())
	}
}

// AC-27: a device whose pairing addresses no longer answer finds its hub through mDNS by
// fingerprint, syncs, and remembers the working address (used first after a restart, without
// browsing); a discovered worker whose certificate doesn't match is never sent a request.
func TestAC27_ClientFindsAMovedWorker(t *testing.T) {
	bus := syncfake.NewBus()
	a := newHub(t, bus)
	fp := status(t, a).GetHub().GetFingerprint()
	disc := &discoverer{next: bus}
	d := harness.NewDesktop(t, harness.Now, syncclient.WithDiscovery(disc))
	pairDesktop(t, a, d)
	d.Start()
	add(t, a.Desktop, "before the move")
	waitTitles(t, d, "the device syncs", "before the move")
	if asked := disc.fingerprints(); len(asked) != 0 {
		t.Errorf("the device browsed %d times while its address answered", len(asked))
	}

	p := freePort(t)
	setPort(t, a, p)
	add(t, a.Desktop, "after the move")
	waitTitles(t, d, "the device finds the moved hub", "after the move")
	asked := disc.fingerprints()
	if len(asked) == 0 || slices.ContainsFunc(asked, func(f string) bool { return f != fp }) {
		t.Errorf("the device looked for fingerprints %q, want only the hub's %s", asked, fp)
	}
	if got := syncState(t, d).Progress.LastURL; got != hubURL(p) {
		t.Errorf("the device's last working URL is %q, want %q", got, hubURL(p))
	}

	d.Restart(t)
	n := len(disc.fingerprints())
	add(t, a.Desktop, "after a restart")
	waitTitles(t, d, "the device syncs after a restart", "after a restart")
	if got := len(disc.fingerprints()); got != n {
		t.Errorf("the device browsed %d times after a restart, want none: it remembers the address", got-n)
	}

	t.Run("a worker with another certificate is never used", func(t *testing.T) {
		decoy := harness.NewSyncStack(t)
		spoof := &discoverer{first: []string{decoy.URL()}}
		e := harness.NewDesktop(t, harness.Now, syncclient.WithDiscovery(spoof))
		pairDesktop(t, a, e)
		e.Start()
		eventually(t, soon, "the device syncs", func() bool { return e.Status().LastSuccessMs != 0 })
		setPort(t, a, freePort(t))
		eventually(t, soon, "the device looks for its hub", func() bool { return len(spoof.fingerprints()) >= 2 })
		if n := requests(decoy); n != 0 {
			t.Errorf("the device sent %d requests to a worker with another certificate", n)
		}
		if got := syncState(t, e).Progress.LastURL; got == decoy.URL() {
			t.Errorf("the device remembers the decoy %s as its working address", got)
		}
	})
}

// recorder logs, in order, the connections its listeners accept, closing each at once (an
// address that doesn't answer).
type recorder struct {
	mu  sync.Mutex
	log []string
}

// listen returns the https URL of a new loopback listener named name.
func (r *recorder) listen(t testing.TB, name string) string {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			r.mu.Lock()
			r.log = append(r.log, name)
			r.mu.Unlock()
			_ = c.Close()
		}
	}()
	return "https://" + ln.Addr().String()
}

// tried returns the names of the listeners tried so far, in order, with repeats in a row
// (the HTTP transport's own retry of a dropped connection) counted once.
func (r *recorder) tried() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Compact(slices.Clone(r.log))
}

// AC-28: when a device's last working address fails, it tries the mDNS matches, then the
// pairing's addresses in their order (LAN, .local, manual), then the Tailscale address (the last
// one a link carries).
func TestAC28_AddressOrder(t *testing.T) {
	st := harness.NewSyncStack(t)
	rec := &recorder{}
	lan, local, manual, tailscale := rec.listen(t, "lan"), rec.listen(t, ".local"), rec.listen(t, "manual"), rec.listen(t, "tailscale")
	disc := &discoverer{first: []string{rec.listen(t, "mdns")}}
	d := harness.NewDesktop(t, harness.Now, syncclient.WithDiscovery(disc))
	code, err := st.Worker().SetupCode(context.Background())
	if err != nil {
		t.Fatalf("SetupCode: %v", err)
	}
	r := harness.RunSync(t, d.Path(), "", "pair", "--url", st.URL(), "--url", lan, "--url", local, "--url", manual, "--url", tailscale,
		"--fingerprint", st.Worker().Fingerprint(), "--code", code)
	if r.Code != 0 {
		t.Fatalf("dayplan sync pair: exit %d\nstderr: %s", r.Code, r.Stderr)
	}
	d.Start()
	eventually(t, soon, "the device syncs", func() bool { return d.Status().LastSuccessMs != 0 })
	if got := syncState(t, d).Progress.LastURL; got != st.URL() {
		t.Errorf("last working URL %q, want %q", got, st.URL())
	}
	if tried := rec.tried(); len(tried) != 0 || len(disc.fingerprints()) != 0 {
		t.Errorf("while the last working address answered the device tried %v and browsed %d times", tried, len(disc.fingerprints()))
	}

	st.Proxy().Cut()
	eventually(t, soon, "the device tries every other address", func() bool { return len(rec.tried()) >= 5 })
	if got, want := rec.tried()[:5], []string{"mdns", "lan", ".local", "manual", "tailscale"}; !slices.Equal(got, want) {
		t.Errorf("tried %v after the last working address failed, want %v", got, want)
	}
}
