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

// Package mdns advertises and finds dayplan sync workers on the local network through the
// system's mDNS responder (dns_sd on macOS), and reads the Mac's names
// (docs/adr/0036-hub-mode-and-sync-control.md). On other platforms every network call returns
// ErrUnsupported. It imports only the standard library: main adapts it to the ports of synchub,
// syncctl and syncclient.
package mdns

import (
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ErrUnsupported is returned where the platform has no mDNS responder this package drives.
var ErrUnsupported = errors.New("mdns: unsupported on this platform")

// ServiceType is the DNS-SD service type of dayplan sync workers.
const ServiceType = "_dayplan-sync._tcp"

// MaxNameLen bounds an instance name read from the network, in characters.
const MaxNameLen = 64

// Service is an advertisement: instance name, port and TXT record.
type Service struct {
	Instance string
	Port     int
	TXT      map[string]string
}

// Found is a worker seen on the network: its instance name (sanitised), its TXT worker ID and
// fingerprint, and the https URLs it resolved to.
type Found struct {
	Instance    string
	WorkerID    string
	Fingerprint string
	URLs        []string
}

// Responder drives the system mDNS responder.
type Responder struct {
	log *slog.Logger
}

// New returns a responder that logs to log.
func New(log *slog.Logger) *Responder {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Responder{log: log}
}

// The TXT keys a worker advertises (synchub's TXT record).
const (
	txtWorkerID    = "id"
	txtFingerprint = "fp"
)

// discoverTimeout bounds a Discover browse (syncclient.DiscoveryTimeout).
const discoverTimeout = 3 * time.Second

// maxTXTEntry is the longest "key=value" a TXT record entry holds.
const maxTXTEntry = 255

// encodeTXT encodes a TXT record: each "key=value" prefixed by its length, keys sorted.
func encodeTXT(txt map[string]string) ([]byte, error) {
	var b []byte
	for _, k := range slices.Sorted(maps.Keys(txt)) {
		e := k + "=" + txt[k]
		n := len(e)
		if k == "" || strings.Contains(k, "=") || n > maxTXTEntry {
			return nil, fmt.Errorf("mdns: bad TXT entry %q", e)
		}
		b = append(b, byte(n)) //nolint:gosec // n <= maxTXTEntry (255), checked above
		b = append(b, e...)
	}
	return b, nil
}

// decodeTXT decodes a TXT record, keeping the first value of each key; malformed entries are
// skipped.
func decodeTXT(b []byte) map[string]string {
	out := map[string]string{}
	for len(b) > 0 {
		n := int(b[0])
		if n+1 > len(b) {
			break
		}
		e := string(b[1 : n+1])
		b = b[n+1:]
		k, v, ok := strings.Cut(e, "=")
		if !ok || k == "" {
			continue
		}
		if _, seen := out[k]; !seen {
			out[k] = v
		}
	}
	return out
}

// sanitizeName makes an instance name read from the network safe to show: valid UTF-8, no
// control characters, trimmed, at most MaxNameLen characters.
func sanitizeName(s string) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s))
	if utf8.RuneCountInString(s) > MaxNameLen {
		s = strings.TrimSpace(string([]rune(s)[:MaxNameLen]))
	}
	return s
}

// matching returns the URLs of the found workers whose TXT fingerprint is fingerprint (compared
// case-insensitively), each once.
func matching(found []Found, fingerprint string) []string {
	var urls []string
	for _, f := range found {
		if fingerprint != "" && strings.EqualFold(f.Fingerprint, fingerprint) {
			for _, u := range f.URLs {
				if !slices.Contains(urls, u) {
					urls = append(urls, u)
				}
			}
		}
	}
	return urls
}
