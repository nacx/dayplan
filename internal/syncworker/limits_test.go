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

package syncworker

import (
	"testing"

	"github.com/nacx/dayplan/internal/domain"
)

// The proto's Stamp.wall_ms bound (sync.proto) must equal the domain's stamp limit, so both
// validation layers accept the same stamps.
func TestStampBoundMatchesProto(t *testing.T) {
	const protoMaxWallMs = 253402300799999
	if domain.MaxStampWall != protoMaxWallMs {
		t.Fatalf("domain.MaxStampWall = %d, proto bound = %d", domain.MaxStampWall, protoMaxWallMs)
	}
}

// The value bound matches the proto's (buf.validate bytes.max_len on Record.value), and holds a
// replica's largest group value.
func TestValueBoundMatchesProto(t *testing.T) {
	const protoMaxValue = 608204
	if MaxValueBytes != protoMaxValue {
		t.Fatalf("MaxValueBytes = %d, proto bound = %d", MaxValueBytes, protoMaxValue)
	}
	if MaxValueBytes <= domain.MaxGroupValue {
		t.Fatalf("MaxValueBytes = %d leaves no headroom over domain.MaxGroupValue = %d", MaxValueBytes, domain.MaxGroupValue)
	}
}
