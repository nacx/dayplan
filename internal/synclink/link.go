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
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode"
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

// MaxLen is the longest link Encode produces and JoinWorker accepts, in bytes.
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

// scheme is the links' URL scheme; kindHosts the "host" naming each kind.
const scheme = "dayplan"

var kindHosts = map[Kind]string{KindPair: "pair", KindSetup: "setup"}

// Query parameter names.
const (
	paramVersion     = "v"
	paramFingerprint = "f"
	paramCode        = "c"
	paramKey         = "k"
	paramAddress     = "a"
)

// fingerprintLen is a SHA-256's length in bytes; codeLen a code's (128 bits).
const (
	fingerprintLen = 32
	codeLen        = 16
)

var codeEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// Encode encodes the link as one line:
//
//	dayplan://pair?v=1&f=<fingerprint, base64url>&c=<code>&k=<key, base64url>&a=<address>&a=…
//	dayplan://setup?v=1&f=<fingerprint, base64url>&c=<code>&a=<address>&a=…
//
// It fails (ErrInvalid) when the link has no address, a malformed field, or would be longer
// than MaxLen.
func (l Link) Encode() (string, error) {
	if err := l.check(); err != nil {
		return "", err
	}
	fp, _ := hex.DecodeString(l.Fingerprint) // checked
	var b strings.Builder
	b.WriteString(scheme + "://" + kindHosts[l.Kind] + "?")
	b.WriteString(paramVersion + "=" + strconv.Itoa(Version))
	b.WriteString("&" + paramFingerprint + "=" + base64.RawURLEncoding.EncodeToString(fp))
	b.WriteString("&" + paramCode + "=" + normalizeCode(l.Code))
	if l.Key != nil {
		b.WriteString("&" + paramKey + "=" + base64.RawURLEncoding.EncodeToString(l.Key))
	}
	for _, a := range l.Addresses {
		b.WriteString("&" + paramAddress + "=" + url.QueryEscape(a))
	}
	if b.Len() > MaxLen {
		return "", fmt.Errorf("%w: longer than %d bytes", ErrInvalid, MaxLen)
	}
	return b.String(), nil
}

// check validates every field of l.
func (l Link) check() error {
	if _, ok := kindHosts[l.Kind]; !ok {
		return fmt.Errorf("%w: unknown kind", ErrInvalid)
	}
	if b, err := hex.DecodeString(l.Fingerprint); err != nil || len(b) != fingerprintLen || l.Fingerprint != hex.EncodeToString(b) {
		return fmt.Errorf("%w: the fingerprint must be 64 lowercase hex digits", ErrInvalid)
	}
	if !validCode(normalizeCode(l.Code)) {
		return fmt.Errorf("%w: malformed code", ErrInvalid)
	}
	switch {
	case l.Kind == KindSetup && l.Key != nil:
		return fmt.Errorf("%w: a setup link carries no key", ErrInvalid)
	case l.Key != nil && len(l.Key) != KeyLen:
		return fmt.Errorf("%w: the key must be %d bytes", ErrInvalid, KeyLen)
	case len(l.Addresses) == 0:
		return fmt.Errorf("%w: no address", ErrInvalid)
	case len(l.Addresses) > MaxAddresses:
		return fmt.Errorf("%w: more than %d addresses", ErrInvalid, MaxAddresses)
	}
	for _, a := range l.Addresses {
		if err := CheckAddress(a); err != nil {
			return err
		}
	}
	return nil
}

// Parse decodes a link, ignoring every white space character in s (a link pasted with
// surrounding spaces or wrapped over lines). Every failure wraps ErrInvalid: a wrong scheme or
// kind, a version other than Version, a missing, repeated or malformed field, a key on a setup
// link, more than MaxAddresses addresses, or more than MaxLen bytes.
func Parse(s string) (Link, error) {
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
	if len(s) > MaxLen {
		return Link{}, fmt.Errorf("%w: longer than %d bytes", ErrInvalid, MaxLen)
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != scheme || u.User != nil || (u.Path != "" && u.Path != "/") || u.Fragment != "" {
		return Link{}, ErrInvalid
	}
	var l Link
	for k, host := range kindHosts {
		if u.Host == host {
			l.Kind = k
		}
	}
	if l.Kind == 0 {
		return Link{}, fmt.Errorf("%w: unknown kind %q", ErrInvalid, u.Host)
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return Link{}, ErrInvalid
	}
	one := func(name string, required bool) (string, error) {
		v := q[name]
		switch {
		case len(v) > 1:
			return "", fmt.Errorf("%w: %s given twice", ErrInvalid, name)
		case len(v) == 0 && required:
			return "", fmt.Errorf("%w: %s missing", ErrInvalid, name)
		case len(v) == 0:
			return "", nil
		}
		return v[0], nil
	}
	version, err := one(paramVersion, true)
	if err != nil {
		return Link{}, err
	}
	if version != strconv.Itoa(Version) {
		return Link{}, fmt.Errorf("%w: unsupported version %q", ErrInvalid, version)
	}
	fp, err := one(paramFingerprint, true)
	if err != nil {
		return Link{}, err
	}
	fpb, err := base64.RawURLEncoding.DecodeString(fp)
	if err != nil || len(fpb) != fingerprintLen {
		return Link{}, fmt.Errorf("%w: malformed fingerprint", ErrInvalid)
	}
	l.Fingerprint = hex.EncodeToString(fpb)
	if l.Code, err = one(paramCode, true); err != nil {
		return Link{}, err
	}
	l.Code = normalizeCode(l.Code)
	key, err := one(paramKey, false)
	if err != nil {
		return Link{}, err
	}
	if key != "" {
		if l.Key, err = base64.RawURLEncoding.DecodeString(key); err != nil {
			return Link{}, fmt.Errorf("%w: malformed key", ErrInvalid)
		}
	}
	l.Addresses = q[paramAddress]
	if err := l.check(); err != nil {
		return Link{}, err
	}
	return l, nil
}

// URLs returns the https URLs to try, in order; an address without a port gets defaultPort.
func (l Link) URLs(defaultPort int) []string {
	urls := make([]string, 0, len(l.Addresses))
	for _, a := range l.Addresses {
		if strings.HasPrefix(a, "https://") {
			urls = append(urls, strings.TrimRight(a, "/"))
			continue
		}
		host, port, err := splitHostPort(a)
		if err != nil {
			continue // Parse and Encode refuse it
		}
		if port == "" {
			port = strconv.Itoa(defaultPort)
		}
		urls = append(urls, "https://"+joinHostPort(host, port))
	}
	return urls
}

// normalizeCode turns a code as a person may type it (lowercase, in hyphen- or space-separated
// groups) into the form it was issued in, as the worker does.
func normalizeCode(code string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToUpper(r)
	}, code)
}

// validCode reports whether code is a normalised 128-bit base32 code.
func validCode(code string) bool {
	b, err := codeEncoding.DecodeString(code)
	return err == nil && len(b) == codeLen
}
