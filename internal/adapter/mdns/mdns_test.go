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

package mdns

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestTXTRoundTrip(t *testing.T) {
	txt := map[string]string{"v": "1", "id": "6f1c0e0e-6a0d-4b8e-9f43-2b5d8d0d6c11", "fp": strings.Repeat("ab", 32)}
	b, err := encodeTXT(txt)
	if err != nil {
		t.Fatal(err)
	}
	if got := decodeTXT(b); !maps.Equal(got, txt) {
		t.Fatalf("decode(encode) = %v, want %v", got, txt)
	}
}

func TestEncodeTXTRefusesBadEntries(t *testing.T) {
	for _, txt := range []map[string]string{{"": "x"}, {"a=b": "c"}, {"k": strings.Repeat("x", 300)}} {
		if _, err := encodeTXT(txt); err == nil {
			t.Errorf("encodeTXT(%v) succeeded", txt)
		}
	}
}

func TestDecodeTXTSkipsMalformed(t *testing.T) {
	b := []byte{3, 'a', '=', '1', 2, 'n', 'o', 3, 'a', '=', '2', 4, '=', 'x', 'y', 'z', 9, 'b'}
	if got, want := decodeTXT(b), map[string]string{"a": "1"}; !maps.Equal(got, want) {
		t.Fatalf("decodeTXT = %v, want %v", got, want)
	}
}

func TestSanitizeName(t *testing.T) {
	tests := map[string]string{
		"Studio Mac":                      "Studio Mac",
		"  Evil\x07\nName\x1b[31m  ":      "EvilName[31m",
		"bad\xffutf8":                     "badutf8",
		strings.Repeat("é", MaxNameLen+5): strings.Repeat("é", MaxNameLen),
	}
	for in, want := range tests {
		if got := sanitizeName(in); got != want {
			t.Errorf("sanitizeName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMatchingFiltersByFingerprint(t *testing.T) {
	found := []Found{
		{Instance: "a", Fingerprint: "AB12", URLs: []string{"https://10.0.0.1:7443"}},
		{Instance: "b", Fingerprint: "cd34", URLs: []string{"https://10.0.0.2:7443"}},
		{Instance: "c", Fingerprint: "", URLs: []string{"https://10.0.0.3:7443"}},
	}
	if got := matching(found, "ab12"); !slices.Equal(got, []string{"https://10.0.0.1:7443"}) {
		t.Fatalf("matching = %v", got)
	}
	if got := matching(found, ""); got != nil {
		t.Fatalf("an empty fingerprint matched %v", got)
	}
}
