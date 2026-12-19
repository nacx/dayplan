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

package syncclient

import (
	"errors"
	"fmt"
	"math"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

// codec.go is the one place values are sealed for the worker and opened from it. Until
// end-to-end encryption every record is plaintext: key ID 0, the value as the replica wrote it.

// plaintextKey is the key ID of an unencrypted value.
const plaintextKey = 0

// errEncrypted marks a record sealed with a key this replica doesn't have.
var errEncrypted = errors.New("record is encrypted")

// seal turns a pending write into the record pushed to the worker.
func seal(w core.GroupWrite) *syncv1.Record {
	return &syncv1.Record{
		Entity:   string(w.Entity),
		EntityId: w.ID,
		Group:    string(w.Group),
		Stamp: &syncv1.Stamp{
			WallMs:  w.Stamp.Wall,
			Counter: w.Stamp.Counter,
			Replica: w.Stamp.Replica,
		},
		SchemaVersion: int32(min(w.Version, math.MaxInt32)), //nolint:gosec // clamped to int32
		KeyId:         plaintextKey,
		Value:         w.Value,
	}
}

// open turns a pulled record into a write for ApplyRemote. A record it can't open (sealed with
// a key, or with no stamp) is skipped by the caller.
func open(r *syncv1.Record) (core.GroupWrite, error) {
	if r.GetKeyId() != plaintextKey {
		return core.GroupWrite{}, fmt.Errorf("%w with key %d", errEncrypted, r.GetKeyId())
	}
	st := r.GetStamp()
	if st == nil {
		return core.GroupWrite{}, errors.New("record has no stamp")
	}
	return core.GroupWrite{
		Entity:  domain.Entity(r.GetEntity()),
		ID:      r.GetEntityId(),
		Group:   domain.Group(r.GetGroup()),
		Value:   r.GetValue(),
		Version: int(r.GetSchemaVersion()),
		Stamp:   domain.Stamp{Wall: st.GetWallMs(), Counter: st.GetCounter(), Replica: st.GetReplica()},
	}, nil
}
