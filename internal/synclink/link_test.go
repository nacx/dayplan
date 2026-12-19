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
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

const (
	testFP   = "0f1e2d3c4b5a69788796a5b4c3d2e1f00f1e2d3c4b5a69788796a5b4c3d2e1f0"
	testCode = "GEZDGNBVGY3TQOJQGEZDGNBVGY"
)

var testKey = bytes.Repeat([]byte{7}, KeyLen)

func TestLinkRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		link Link
	}{
		{"pairing link with a key", Link{Kind: KindPair, Addresses: []string{"192.168.1.20:7443", "studio.local:7443", "https://sync.example.com", "100.101.2.3:7443"}, Fingerprint: testFP, Code: testCode, Key: testKey}},
		{"pairing link without a key", Link{Kind: KindPair, Addresses: []string{"10.0.0.2:7443"}, Fingerprint: testFP, Code: testCode}},
		{"setup link", Link{Kind: KindSetup, Addresses: []string{"server.lan:7443", "[fd00::1]:7443"}, Fingerprint: testFP, Code: testCode}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := tt.link.Encode()
			if err != nil {
				t.Fatal(err)
			}
			if strings.ContainsAny(s, " \n") || len(s) > MaxLen {
				t.Fatalf("not one short line: %q", s)
			}
			got, err := Parse("  " + s[:20] + "\n" + s[20:] + "\n")
			if err != nil {
				t.Fatalf("Parse(%q): %v", s, err)
			}
			if got.Kind != tt.link.Kind || got.Fingerprint != tt.link.Fingerprint || got.Code != tt.link.Code ||
				!bytes.Equal(got.Key, tt.link.Key) || !slices.Equal(got.Addresses, tt.link.Addresses) {
				t.Fatalf("round trip: got %+v, want %+v", got, tt.link)
			}
		})
	}
}

func TestEncodeNormalisesTheCode(t *testing.T) {
	l := Link{Kind: KindPair, Addresses: []string{"h:1"}, Fingerprint: testFP, Code: "gezd-gnbv-gy3t-qojq-gezd-gnbv-gy"}
	s, err := l.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := Parse(s); got.Code != testCode {
		t.Fatalf("code %q, want %q", got.Code, testCode)
	}
}

func TestParseRefuses(t *testing.T) {
	good, err := Link{Kind: KindPair, Addresses: []string{"h:7443"}, Fingerprint: testFP, Code: testCode, Key: testKey}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	fp := good[strings.Index(good, "f=")+2 : strings.Index(good, "&c=")]
	key := good[strings.Index(good, "k=")+2 : strings.Index(good, "&a=")]
	tests := map[string]string{
		"empty":             "",
		"plain text":        "abc",
		"other scheme":      strings.Replace(good, "dayplan://", "https://", 1),
		"unknown kind":      strings.Replace(good, "//pair", "//join", 1),
		"version 2":         strings.Replace(good, "v=1", "v=2", 1),
		"no version":        strings.Replace(good, "v=1&", "", 1),
		"no fingerprint":    strings.Replace(good, "f="+fp+"&", "", 1),
		"short fingerprint": strings.Replace(good, "f="+fp, "f=AAAA", 1),
		"no code":           strings.Replace(good, "&c="+testCode, "", 1),
		"bad code":          strings.Replace(good, "c="+testCode, "c=NOTACODE", 1),
		"short key":         strings.Replace(good, "k="+key, "k=AAAA", 1),
		"no address":        strings.Replace(good, "&a=h%3A7443", "", 1),
		"bad address":       strings.Replace(good, "a=h%3A7443", "a=h%3A99999", 1),
		"twice the code":    good + "&c=" + testCode,
		"key on setup":      strings.Replace(good, "//pair", "//setup", 1),
		"too long":          good + strings.Repeat("&a=h", MaxLen),
		"too many":          good + strings.Repeat("&a=h", MaxAddresses),
		"fragment":          good + "#x",
	}
	for name, s := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(s); !errors.Is(err, ErrInvalid) {
				t.Fatalf("Parse(%q) = %v, want ErrInvalid", s, err)
			}
		})
	}
}

func TestEncodeRefuses(t *testing.T) {
	ok := Link{Kind: KindPair, Addresses: []string{"h:1"}, Fingerprint: testFP, Code: testCode}
	long := ok
	long.Addresses = []string{"https://" + strings.Repeat("a", 240) + ".example"}
	for range MaxAddresses - 1 {
		long.Addresses = append(long.Addresses, long.Addresses[0])
	}
	tests := map[string]func(l *Link){
		"no kind":         func(l *Link) { l.Kind = 0 },
		"upper-case fp":   func(l *Link) { l.Fingerprint = strings.ToUpper(testFP) },
		"no addresses":    func(l *Link) { l.Addresses = nil },
		"short key":       func(l *Link) { l.Key = []byte{1} },
		"key on setup":    func(l *Link) { l.Kind, l.Key = KindSetup, testKey },
		"bad code":        func(l *Link) { l.Code = "x" },
		"longer than max": func(l *Link) { *l = long },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			l := ok
			mutate(&l)
			if _, err := l.Encode(); !errors.Is(err, ErrInvalid) {
				t.Fatalf("Encode = %v, want ErrInvalid", err)
			}
		})
	}
}

func TestURLs(t *testing.T) {
	l := Link{Addresses: []string{"192.168.1.20:7443", "studio.local", "https://sync.example.com/", "[fd00::1]:9000", "[fd00::2]"}}
	want := []string{
		"https://192.168.1.20:7443", "https://studio.local:7443", "https://sync.example.com",
		"https://[fd00::1]:9000", "https://[fd00::2]:7443",
	}
	if got := l.URLs(7443); !slices.Equal(got, want) {
		t.Fatalf("URLs = %q, want %q", got, want)
	}
}
