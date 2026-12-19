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
	"bytes"
	"context"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/test/acceptance/harness"
	"github.com/nacx/dayplan/test/syncfake"
)

// AC-5: Pair a device on a hub returns a one-line pairing link (the QR's content) holding the
// addresses, the fingerprint, a valid one-time code (10 minutes) and the sync key; each call makes
// a fresh code, and nothing secret is logged. (The QR rendering and Copy are tested in vitest and
// e2e.)
func TestAC5_PairADeviceShowsAQRAndLink(t *testing.T) {
	m := newHub(t, syncfake.NewBus())
	fp := status(t, m).GetHub().GetFingerprint()
	res, l := pairingLink(t, m)
	text := res.GetLink()

	if l.Kind != synclink.KindPair {
		t.Errorf("link kind %v, want a pairing link", l.Kind)
	}
	if len(text) > synclink.MaxLen || strings.ContainsAny(text, " \t\r\n") {
		t.Errorf("link %q is not one line of at most %d bytes", text, synclink.MaxLen)
	}
	if !slices.Equal(l.Addresses, res.GetAddresses()) || !slices.Contains(l.Addresses, m.LoopbackAddress()) {
		t.Errorf("link addresses %q, response addresses %q; want the same, with the manual %s", l.Addresses, res.GetAddresses(), m.LoopbackAddress())
	}
	if l.Fingerprint != fp {
		t.Errorf("link fingerprint %s, want the hub's %s", l.Fingerprint, fp)
	}
	key := syncKey(t, m.Desktop)
	if !bytes.Equal(l.Key, key) {
		t.Error("the link doesn't carry the hub's sync key")
	}
	if got, want := res.GetExpiresAt().AsTime(), harness.Now.Add(10*time.Minute); !got.Equal(want) {
		t.Errorf("expires at %s, want %s (10 minutes)", got, want)
	}

	device := harness.SyncClient(hubURL(m.HubPort()), l.Fingerprint, "")
	paired := harness.SyncPair(t, device, l.Code, "phone")
	harness.SyncPull(t, harness.SyncClient(hubURL(m.HubPort()), l.Fingerprint, paired.GetDeviceToken()), 0, 0)
	_, err := device.Pair(context.Background(), connect.NewRequest(&syncv1.PairRequest{Code: l.Code, DeviceName: "again"}))
	harness.WantCode(t, "Pair with the link's code again", err, connect.CodePermissionDenied)

	again, l2 := pairingLink(t, m)
	if l2.Code == l.Code || again.GetLink() == text {
		t.Error("opening Pair a device again showed the same code")
	}

	wantNoSecrets(t, "the Mac's logs", m.Logs(), map[string][]byte{
		"pairing link": []byte(text), "pairing code": []byte(l.Code), "second pairing code": []byte(l2.Code),
		"sync key": key, "device token": []byte(paired.GetDeviceToken()),
	})
}

// AC-6: a hub's link carries its IPv4 LAN addresses with the port, the .local name, the manual
// addresses, then the Tailscale address, in that order, and never a loopback, link-local or IPv6
// address; links are computed when shown, and without a LAN address the response says so.
func TestAC6_HubLinkAddressesAndOrder(t *testing.T) {
	m := harness.NewMac(t, syncfake.NewBus(), harness.Now)
	m.Network().Set(addrs(t, "192.168.1.20", "127.0.0.1", "10.0.0.7", "169.254.10.1", "100.100.1.2", "::1", "fe80::1", "2001:db8::5"), "Studio-Mac", "Studio Mac")
	becomeHub(t, m)
	manual := []string{"studio.tail1234.ts.net", "home.example.com:8443", "https://sync.example.com"}
	setAddresses(t, m, manual...)
	p := m.HubPort()
	at := func(host string) string { return net.JoinHostPort(host, fmt.Sprint(p)) }
	// In links a manual address without a port carries the hub's port (settled, review r1 FX-2);
	// one with a port, or an https URL, stays as typed.
	inLinks := []string{at("studio.tail1234.ts.net"), "home.example.com:8443", "https://sync.example.com"}

	res, l := pairingLink(t, m)
	want := append(append([]string{at("192.168.1.20"), at("10.0.0.7"), at("Studio-Mac.local")}, inLinks...), at("100.100.1.2"))
	if !slices.Equal(res.GetAddresses(), want) || !slices.Equal(l.Addresses, want) {
		t.Errorf("addresses %q (link %q), want %q", res.GetAddresses(), l.Addresses, want)
	}
	if !res.GetLanAddressFound() {
		t.Error("lan_address_found is false with two LAN addresses")
	}

	t.Run("computed when shown", func(t *testing.T) {
		m.Network().Set(addrs(t, "192.168.7.7"), "Studio-Mac", "Studio Mac")
		res, _ := pairingLink(t, m)
		want := append([]string{at("192.168.7.7"), at("Studio-Mac.local")}, inLinks...)
		if !slices.Equal(res.GetAddresses(), want) {
			t.Errorf("addresses after the LAN address changed %q, want %q", res.GetAddresses(), want)
		}
	})

	t.Run("no LAN address", func(t *testing.T) {
		m.Network().Set(addrs(t, "127.0.0.1", "100.100.1.2"), "Studio-Mac", "Studio Mac")
		res, _ := pairingLink(t, m)
		want := append(append([]string{at("Studio-Mac.local")}, inLinks...), at("100.100.1.2"))
		if !slices.Equal(res.GetAddresses(), want) {
			t.Errorf("addresses without a LAN address %q, want %q", res.GetAddresses(), want)
		}
		if res.GetLanAddressFound() {
			t.Error("lan_address_found is true without a LAN address")
		}
	})
}

// addrs parses IP addresses.
func addrs(t testing.TB, ss ...string) []netip.Addr {
	t.Helper()
	out := make([]netip.Addr, 0, len(ss))
	for _, s := range ss {
		out = append(out, netip.MustParseAddr(s))
	}
	return out
}

// AC-8: a Mac joined to a worker shows a pairing link with that worker's addresses from its
// pairing, its fingerprint, a fresh code from it and the same sync key. A Mac paired through the
// CLI (no key) shows links without a key, and a Mac joining with one holds none.
func TestAC8_JoinedMacCanPairOthers(t *testing.T) {
	bus := syncfake.NewBus()
	a := newHub(t, bus)
	b := harness.NewMac(t, bus, harness.Now)
	resA, la := pairingLink(t, a)
	join(t, b, resA.GetLink())

	resB, lb := pairingLink(t, b)
	if lb.Kind != synclink.KindPair || lb.Fingerprint != la.Fingerprint {
		t.Errorf("B's link: kind %v, fingerprint %s; want a pairing link for %s", lb.Kind, lb.Fingerprint, la.Fingerprint)
	}
	if got, want := lb.URLs(core.DefaultHubPort), la.URLs(core.DefaultHubPort); !slices.Equal(got, want) {
		t.Errorf("B's link URLs %q, want those of its pairing %q", got, want)
	}
	if !slices.Equal(resB.GetAddresses(), lb.Addresses) {
		t.Errorf("response addresses %q, link addresses %q; want the same", resB.GetAddresses(), lb.Addresses)
	}
	if !bytes.Equal(lb.Key, syncKey(t, a.Desktop)) || !bytes.Equal(lb.Key, syncKey(t, b.Desktop)) {
		t.Error("B's link doesn't carry the hub's sync key")
	}
	if lb.Code == la.Code {
		t.Error("B's link reuses the code B joined with")
	}
	paired := harness.SyncPair(t, harness.SyncClient(hubURL(a.HubPort()), la.Fingerprint, ""), lb.Code, "phone")
	if !slices.Contains(deviceIDs(listDevices(t, a, 0)), paired.GetDeviceId()) {
		t.Error("the device paired with B's code is not on the hub")
	}

	t.Run("a Mac paired through the CLI has no key", func(t *testing.T) {
		c := harness.NewMac(t, bus, harness.Now)
		pairDesktop(t, a, c.Desktop)
		s := waitStatus(t, c, "C shows joined", func(s *dayplanv1.SyncStatus) bool {
			return s.GetRole() == dayplanv1.SyncRole_SYNC_ROLE_JOINED
		})
		if s.GetHasKey() {
			t.Error("a Mac paired through the CLI says it has a key")
		}
		resC, lc := pairingLink(t, c)
		if lc.Key != nil || lc.Fingerprint != la.Fingerprint {
			t.Errorf("C's link: key %d bytes, fingerprint %s; want no key and %s", len(lc.Key), lc.Fingerprint, la.Fingerprint)
		}
		d := harness.NewMac(t, bus, harness.Now)
		if s := join(t, d, resC.GetLink()); s.GetHasKey() {
			t.Error("a Mac joining with a keyless link says it has a key")
		}
		if st := syncState(t, d.Desktop); st.Pairing.Key != nil {
			t.Error("a Mac joining with a keyless link stores a key")
		}
	})
}
