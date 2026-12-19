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

package sqlite

import (
	"context"
	"errors"
	"fmt"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

// Merge merges other replicas' group writes, last-writer-wins per register
// (docs/adr/0033-remote-merge-and-effective-state.md).
func (*Store) Merge(_ context.Context, _ []core.GroupWrite) (core.Merged, error) {
	return core.Merged{}, fmt.Errorf("merge: %w", errors.ErrUnsupported)
}

// LoadStamps returns the stored stamp of group g of every entity of kind e that has one.
func (*Store) LoadStamps(_ context.Context, _ domain.Entity, _ domain.Group) (map[string]domain.Stamp, error) {
	return nil, fmt.Errorf("load stamps: %w", errors.ErrUnsupported)
}

// Registers returns every stored register (Seq 0), enumerated from sync_stamps: its value (the
// held row when one exists, else the value read from the entity's row), version and stamp, sorted
// by (entity, ID, group). Groups with no stamp (defaults) are not registers. Tests compare
// replicas with it.
func (*Store) Registers(_ context.Context) ([]core.GroupWrite, error) {
	return nil, fmt.Errorf("registers: %w", errors.ErrUnsupported)
}

// LastStamp returns the clock's latest stamp, issued or received.
func (s *Store) LastStamp() domain.Stamp {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hlc.Last()
}
