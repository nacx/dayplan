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

package core

import (
	"context"
	"errors"
	"fmt"

	"github.com/nacx/dayplan/internal/domain"
)

// EntityRef names a synced entity.
type EntityRef struct {
	Entity domain.Entity
	// ID is the task or series ID, the task ID for a reminder, or domain.PairID for a link.
	ID string
}

// RemoteBatch is a batch of other replicas' group writes (docs/adr/0029-sync-model.md).
type RemoteBatch struct {
	// Source is the replica the batch came from, a canonical UUID. Change events carry
	// SyncClient(Source) as their origin.
	Source string
	// Writes are merged in any order; their Seq is ignored.
	Writes []GroupWrite
}

// RemoteResult reports what ApplyRemote changed, so per-device undo can drop the steps that
// touch those entities.
type RemoteResult struct {
	// Changed lists every entity with a changed register, materialised or held.
	Changed []EntityRef
	// Received, Won, Ignored and Held count the batch's writes (see Merged).
	Received, Won, Ignored, Held int
}

// SyncClient is the origin of the changes merged from replica.
func SyncClient(replica string) ClientID { return ClientID("sync:" + replica) }

// ApplyRemote merges a batch of other replicas' group writes
// (docs/adr/0033-remote-merge-and-effective-state.md). It validates every write first and fails
// with an error wrapping ErrInvalid, changing nothing, when any is malformed. It records no undo
// step, runs no command logic and never writes the outbox. When the effective state changed, it
// bumps the revision once and publishes one ChangeEvent with SyncClient(b.Source) as origin.
func (s *Service) ApplyRemote(_ context.Context, _ RemoteBatch) (RemoteResult, error) {
	return RemoteResult{}, fmt.Errorf("apply remote: %w", errors.ErrUnsupported)
}
