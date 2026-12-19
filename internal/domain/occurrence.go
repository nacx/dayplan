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

package domain

import (
	"crypto/sha1" //nolint:gosec // UUIDv5 is defined over SHA-1 (RFC 9562); not used for security
	"encoding/hex"
)

// The IDs of generated recurring occurrences are derived, not random, so that two replicas that
// generate the same occurrence while offline create the same task and their writes merge
// (docs/adr/0029-sync-model.md). The derivation is a contract between replicas and app versions:
// it never changes.

// occurrenceNamespace is the name-space UUID of dayplan's derived occurrence IDs,
// 1a98b967-57f6-4df1-b6b2-bd93aab4e351. Unexported so nothing can reassign it; golden tests pin
// it.
var occurrenceNamespace = [16]byte{
	0x1a, 0x98, 0xb9, 0x67, 0x57, 0xf6, 0x4d, 0xf1,
	0xb6, 0xb2, 0xbd, 0x93, 0xaa, 0xb4, 0xe3, 0x51,
}

// OccurrenceID returns the ID of the occurrence generated from occurrence, the open occurrence of
// series: the RFC 9562 version-5 UUID, in canonical lower-case form, of the name
// "occurrence/" + series + "/" + occurrence under dayplan's occurrence namespace. The IDs enter
// the name as stored, unparsed. Frozen.
func OccurrenceID(series, occurrence ID) ID {
	return uuidV5("occurrence/" + string(series) + "/" + string(occurrence))
}

// SubtaskOccurrenceID returns the ID of the copy of template, a subtask of the occurrence a
// generated occurrence was generated from, under that generated occurrence successor: the
// version-5 UUID of the name "subtask/" + successor + "/" + template under dayplan's occurrence
// namespace. Frozen.
func SubtaskOccurrenceID(successor, template ID) ID {
	return uuidV5("subtask/" + string(successor) + "/" + string(template))
}

// uuidV5 returns the version-5 UUID of name under occurrenceNamespace, in canonical lower-case
// form (RFC 9562, section 5.5).
func uuidV5(name string) ID {
	h := sha1.New() //nolint:gosec // see the import
	h.Write(occurrenceNamespace[:])
	h.Write([]byte(name))
	var u [16]byte
	copy(u[:], h.Sum(nil))
	u[6] = u[6]&0x0f | 0x50 // version 5
	u[8] = u[8]&0x3f | 0x80 // RFC 9562 variant
	var b [36]byte
	hex.Encode(b[0:8], u[0:4])
	b[8] = '-'
	hex.Encode(b[9:13], u[4:6])
	b[13] = '-'
	hex.Encode(b[14:18], u[6:8])
	b[18] = '-'
	hex.Encode(b[19:23], u[8:10])
	b[23] = '-'
	hex.Encode(b[24:], u[10:])
	return ID(b[:])
}
