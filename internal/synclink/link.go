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

// Package synclink is the pairing link: the content of the QR code a paired device shows so a new
// device can join its sync worker, and the setup link a fresh standalone worker prints for its
// first device (docs/adr/0036-hub-mode-and-sync-control.md). It is a leaf (the standard library
// only), so the Mac app, cmd/dayplan-sync and the Android core share it.
package synclink

import (
	"errors"
	"net/netip"
)

// Kind tells a pairing link (an existing device invites a new one) from a setup link (a fresh
// standalone worker invites its first device, which then creates the sync key).
type Kind int

// The link kinds.
const (
	KindPair Kind = iota + 1
	KindSetup
)

// Version is the link format version. Parse refuses any other.
const Version = 1

// MaxAddresses caps the addresses a link carries (LAN, .local, up to 10 manual, Tailscale).
const MaxAddresses = 16

// MaxLen is the longest link String produces and JoinWorker accepts, in bytes.
const MaxLen = 4096

// KeyLen is the length of a sync key, in bytes.
const KeyLen = 32

// ErrInvalid wraps every reason a text is not a usable link.
var ErrInvalid = errors.New("not a dayplan pairing link")

// Link is the content of a pairing QR code. Addresses are tried in order; each is host[:port]
// or an https URL.
type Link struct {
	Kind        Kind
	Addresses   []string
	Fingerprint string // lowercase hex SHA-256 of the worker's DER certificate (64 characters)
	Code        string // the pairing or setup code, normalised: base32, upper case, no separators
	Key         []byte // KeyLen bytes on a pairing link from a device holding a key; nil otherwise
}

// Encode encodes the link as one line:
//
//	dayplan://pair?v=1&f=<fingerprint, base64url>&c=<code>&k=<key, base64url>&a=<address>&a=…
//	dayplan://setup?v=1&f=<fingerprint, base64url>&c=<code>&a=<address>&a=…
//
// It fails (ErrInvalid) when the link has no address, a malformed field, or would be longer
// than MaxLen.
func (l Link) Encode() (string, error) {
	return "", ErrInvalid
}

// Parse trims surrounding white space and decodes a link. Every failure wraps ErrInvalid: a
// wrong scheme or kind, a version other than Version, a missing or malformed field, a key on a
// setup link, more than MaxAddresses addresses, or more than MaxLen bytes.
func Parse(_ string) (Link, error) {
	return Link{}, ErrInvalid
}

// URLs returns the https URLs to try, in order; an address without a port gets defaultPort.
func (l Link) URLs(_ int) []string {
	return nil
}

// Addresses builds a hub's address list in the order devices try them: the IPv4 LAN addresses
// (not loopback, link-local or Tailscale) with the port, "<localHost>.local:<port>", the manual
// addresses as given, then the Tailscale (100.64.0.0/10) addresses with the port. Duplicates are
// dropped and the list is capped at MaxAddresses, keeping the Tailscale addresses.
func Addresses(_ []netip.Addr, _ string, _ int, _ []string) []string {
	return nil
}

// IsTailscale reports whether a is in Tailscale's range, 100.64.0.0/10.
func IsTailscale(_ netip.Addr) bool {
	return false
}

// CheckAddress validates a manual address: a host, host:port (port 1-65535) or an https URL
// without user info, query or fragment, with no spaces or control characters. Errors wrap
// ErrInvalid.
func CheckAddress(_ string) error {
	return ErrInvalid
}

// InterfaceAddrs lists this machine's interface addresses.
func InterfaceAddrs() ([]netip.Addr, error) {
	return nil, errors.ErrUnsupported
}
