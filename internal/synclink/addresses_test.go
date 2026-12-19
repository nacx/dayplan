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

package synclink

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"testing"
)

func addrs(s ...string) []netip.Addr {
	out := make([]netip.Addr, len(s))
	for i, a := range s {
		out[i] = netip.MustParseAddr(a)
	}
	return out
}

func TestAddresses(t *testing.T) {
	tests := []struct {
		name      string
		addrs     []netip.Addr
		localHost string
		manual    []string
		want      []string
	}{
		{
			name:      "spec order: LAN, .local, manual, Tailscale",
			addrs:     addrs("100.101.2.3", "192.168.1.20", "10.0.0.5"),
			localHost: "Studio-Mac",
			manual:    []string{"studio.tail1234.ts.net"},
			want:      []string{"192.168.1.20:7443", "10.0.0.5:7443", "Studio-Mac.local:7443", "studio.tail1234.ts.net:7443", "100.101.2.3:7443"},
		},
		{
			name:  "loopback, link-local, IPv6, unspecified and multicast are left out",
			addrs: addrs("127.0.0.1", "169.254.3.4", "::1", "fe80::1", "fd00::1", "2001:db8::1", "0.0.0.0", "224.0.0.251", "192.168.1.20"),
			want:  []string{"192.168.1.20:7443"},
		},
		{
			name:  "IPv4-mapped IPv6 counts as IPv4",
			addrs: addrs("::ffff:192.168.1.20"),
			want:  []string{"192.168.1.20:7443"},
		},
		{
			name:   "duplicates are dropped",
			addrs:  addrs("192.168.1.20", "192.168.1.20"),
			manual: []string{"192.168.1.20:7443", "a.example", "a.example"},
			want:   []string{"192.168.1.20:7443", "a.example:7443"},
		},
		{
			name: "no host name: no .local address",
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Addresses(tt.addrs, tt.localHost, 7443, tt.manual); !slices.Equal(got, tt.want) {
				t.Fatalf("Addresses = %q, want %q", got, tt.want)
			}
		})
	}
}

// A manual address without a port gets the hub's port, whatever it is; one with a port, or an https
// URL, stays as given (review r1 PRAC-2).
func TestManualAddressesGetTheHubsPort(t *testing.T) {
	manual := []string{"studio.tail1234.ts.net", "home.example.com:8443", "https://sync.example.com", "[fd00::1]"}
	want := []string{"studio.tail1234.ts.net:9443", "home.example.com:8443", "https://sync.example.com", "[fd00::1]:9443"}
	if got := Addresses(nil, "", 9443, manual); !slices.Equal(got, want) {
		t.Fatalf("Addresses = %q, want %q", got, want)
	}
	l := Link{Addresses: want}
	if got := l.URLs(7443); got[0] != "https://studio.tail1234.ts.net:9443" {
		t.Fatalf("a reader with another default dials %q", got[0])
	}
}

func TestAddressesCapKeepsManualAndTailscale(t *testing.T) {
	var lan []netip.Addr
	for i := range 20 {
		lan = append(lan, netip.MustParseAddr(fmt.Sprintf("10.0.0.%d", i+1)))
	}
	lan = append(lan, netip.MustParseAddr("100.64.0.9"))
	var manual []string
	for i := range 10 {
		manual = append(manual, fmt.Sprintf("m%d.example", i))
	}
	got := Addresses(lan, "mac", 7443, manual)
	if len(got) != MaxAddresses {
		t.Fatalf("%d addresses, want %d: %q", len(got), MaxAddresses, got)
	}
	if got[len(got)-1] != "100.64.0.9:7443" || !slices.Contains(got, "m9.example:7443") || !slices.Contains(got, "mac.local:7443") {
		t.Fatalf("lost a non-LAN address: %q", got)
	}
}

func TestIsTailscale(t *testing.T) {
	for a, want := range map[string]bool{
		"100.64.0.0": true, "100.127.255.255": true, "100.63.255.255": false, "100.128.0.0": false,
		"192.168.1.1": false, "::ffff:100.100.1.1": true,
	} {
		if got := IsTailscale(netip.MustParseAddr(a)); got != want {
			t.Errorf("IsTailscale(%s) = %v, want %v", a, got, want)
		}
	}
}

func TestCheckAddress(t *testing.T) {
	good := []string{
		"studio.local", "studio.local:7443", "192.168.1.20:7443", "[fd00::1]:7443", "[fd00::1]",
		"https://sync.example.com", "https://sync.example.com:8443/", "studio.tail1234.ts.net", "a-b.c",
	}
	for _, s := range good {
		if err := CheckAddress(s); err != nil {
			t.Errorf("CheckAddress(%q) = %v, want ok", s, err)
		}
	}
	bad := []string{
		"", "two words", "tab\there", "ctl\x01", "http://sync.example.com", "https://", "https://u@h",
		"https://h?q", "https://h#f", "h:0", "h:65536", "h:port", "-bad.example", "bad-.example", "a..b",
		"under_score", strings.Repeat("a", 256), "ftp://h", "fd00::1",
	}
	for _, s := range bad {
		if err := CheckAddress(s); !errors.Is(err, ErrInvalid) {
			t.Errorf("CheckAddress(%q) = %v, want ErrInvalid", s, err)
		}
	}
}

func TestInterfaceAddrs(t *testing.T) {
	got, err := InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(got, netip.Addr.IsLoopback) {
		t.Fatalf("no loopback address among %v", got)
	}
}
