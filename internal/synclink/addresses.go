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
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// maxAddressLen bounds a manual address, in bytes.
const maxAddressLen = 255

// tailscale is Tailscale's address range (the CGNAT range it assigns from).
var tailscale = netip.MustParsePrefix("100.64.0.0/10")

// Addresses builds a hub's address list in the order devices try them: the IPv4 LAN addresses
// (not loopback, link-local, unspecified, multicast or Tailscale) with the port,
// "<localHost>.local:<port>" when localHost isn't empty, the manual addresses (a bare host given the
// port, so readers never assume their own default), then the
// Tailscale (100.64.0.0/10) addresses with the port. Duplicates are dropped. The list holds at
// most MaxAddresses: LAN addresses give way first.
func Addresses(addrs []netip.Addr, localHost string, port int, manual []string) []string {
	p := strconv.Itoa(port)
	var lan, tail []string
	for _, a := range addrs {
		a = a.Unmap()
		switch {
		case IsLAN(a):
			lan = append(lan, joinHostPort(a.String(), p))
		case a.Is4() && IsTailscale(a):
			tail = append(tail, joinHostPort(a.String(), p))
		}
	}
	var rest []string
	if localHost != "" {
		rest = append(rest, joinHostPort(localHost+".local", p))
	}
	for _, m := range manual {
		rest = append(rest, withPort(m, p))
	}
	rest = append(rest, tail...)
	seen := map[string]bool{}
	dedupe := func(in []string) []string {
		var out []string
		for _, a := range in {
			if !seen[a] {
				seen[a] = true
				out = append(out, a)
			}
		}
		return out
	}
	lan, rest = dedupe(lan), dedupe(rest)
	if room := MaxAddresses - len(rest); len(lan) > room {
		lan = lan[:max(room, 0)]
	}
	return slices.Concat(lan, rest)[:min(len(lan)+len(rest), MaxAddresses)]
}

// withPort gives a host without a port the issuer's port, so a reader never falls back to its own
// default: "host" → "host:port", "[v6]" → "[v6]:port". Addresses with a port and https URLs
// stay as given.
func withPort(addr, port string) string {
	if strings.HasPrefix(addr, "https://") {
		return addr
	}
	host, p, err := splitHostPort(addr)
	if err != nil || p != "" {
		return addr
	}
	return joinHostPort(host, port)
}

// IsLAN reports whether a is an address Addresses lists as a LAN address: IPv4, not loopback,
// link-local, unspecified, multicast or Tailscale.
func IsLAN(a netip.Addr) bool {
	a = a.Unmap()
	return a.Is4() && !a.IsLoopback() && !a.IsLinkLocalUnicast() && !a.IsUnspecified() && !a.IsMulticast() && !IsTailscale(a)
}

// IsTailscale reports whether a is in Tailscale's range, 100.64.0.0/10.
func IsTailscale(a netip.Addr) bool { return tailscale.Contains(a.Unmap()) }

// CheckAddress validates a manual address: a host, host:port (port 1-65535; an IPv6 host in
// brackets) or an https URL
// without user info, query or fragment, at most 255 bytes, with no spaces or control
// characters. Errors wrap ErrInvalid.
func CheckAddress(s string) error {
	bad := func(why string) error { return fmt.Errorf("%w: address %q: %s", ErrInvalid, s, why) }
	switch {
	case s == "":
		return bad("empty")
	case len(s) > maxAddressLen:
		return bad("too long")
	case strings.ContainsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }):
		return bad("spaces or control characters")
	}
	hostport := s
	if strings.Contains(s, "://") {
		u, err := url.Parse(s)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
			return bad("use a host, host:port or an https URL")
		}
		hostport = u.Host
	}
	host, port, err := splitHostPort(hostport)
	if err != nil {
		return bad(err.Error())
	}
	if port != "" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return bad("the port must be 1 to 65535")
		}
	}
	if _, err := netip.ParseAddr(host); err == nil {
		return nil
	}
	if !validHostName(host) {
		return bad("not a host name")
	}
	return nil
}

// validHostName reports whether h is a DNS host name: dot-separated labels of letters, digits
// and hyphens.
func validHostName(h string) bool {
	if h == "" || len(h) > 253 {
		return false
	}
	for _, label := range strings.Split(strings.TrimSuffix(h, "."), ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		if strings.ContainsFunc(label, func(r rune) bool { return !isHostRune(r) }) {
			return false
		}
	}
	return true
}

// isHostRune reports whether r may appear in a host name label: an ASCII letter, digit or hyphen.
func isHostRune(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-'
}

// splitHostPort splits host[:port] (an IPv6 literal in brackets); port is "" when absent.
func splitHostPort(s string) (host, port string, err error) {
	if h, p, err := net.SplitHostPort(s); err == nil {
		return h, p, nil
	}
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		return s[1 : len(s)-1], "", nil
	}
	if strings.Contains(s, ":") {
		return "", "", fmt.Errorf("malformed host:port")
	}
	return s, "", nil
}

// joinHostPort is net.JoinHostPort.
func joinHostPort(host, port string) string { return net.JoinHostPort(host, port) }

// InterfaceAddrs lists this machine's interface addresses.
func InterfaceAddrs() ([]netip.Addr, error) {
	ifs, err := net.InterfaceAddrs()
	if err != nil {
		return nil, fmt.Errorf("interface addresses: %w", err)
	}
	out := make([]netip.Addr, 0, len(ifs))
	for _, a := range ifs {
		var ip net.IP
		switch v := a.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}
		if addr, ok := netip.AddrFromSlice(ip); ok {
			out = append(out, addr.Unmap())
		}
	}
	return out, nil
}
