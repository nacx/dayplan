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

package harness

import (
	"context"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
)

// Replica is one install of the app: a Stack on its own SQLite file, with its own replica ID,
// and the settable clock it runs on.
type Replica struct {
	*Stack
	Clock *SettableClock
}

// NewReplica returns a replica on a settable clock set to start.
func NewReplica(t testing.TB, start time.Time) *Replica {
	t.Helper()
	return NewReplicaWith(t, start)
}

// NewReplicaWith is NewReplica with core options, e.g. core.WithReminderCheck(time.Millisecond)
// for reminder delivery after a Clock.Set.
func NewReplicaWith(t testing.TB, start time.Time, opts ...core.Option) *Replica {
	t.Helper()
	clock := NewSettableClock(start)
	return &Replica{Stack: NewStack(t, clock, opts...), Clock: clock}
}

// ID returns the replica's ID.
func (r *Replica) ID() string { return r.Store().LastStamp().Replica }

// Exchange applies every pending group write of from's outbox to to, as one batch from from, and
// returns the result. It leaves from's outbox as it is, so the same writes can go to another
// replica (or again, as a duplicate).
func Exchange(t testing.TB, from, to *Replica) core.RemoteResult {
	t.Helper()
	res, err := to.Planner().ApplyRemote(context.Background(), core.RemoteBatch{
		Source: from.ID(), Writes: Outbox(t, from.Store()),
	})
	if err != nil {
		t.Fatalf("apply %s's outbox to %s: %v", from.ID(), to.ID(), err)
	}
	return res
}

// Registers returns every stored register of s's store, sorted by (entity, ID, group).
func Registers(t testing.TB, s *Stack) []core.GroupWrite {
	t.Helper()
	rs, err := s.Store().Registers(context.Background())
	if err != nil {
		t.Fatalf("read registers: %v", err)
	}
	return rs
}
