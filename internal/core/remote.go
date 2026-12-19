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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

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

// maxForeignID bounds the ID of an entity kind this app doesn't know (kept, never interpreted),
// and maxName the name of an entity kind or group.
const (
	maxForeignID = 256
	maxName      = 64
)

// ApplyRemote merges a batch of other replicas' group writes
// (docs/adr/0033-remote-merge-and-effective-state.md). It validates every write first and fails
// with an error wrapping ErrInvalid, changing nothing, when any is malformed. It records no undo
// step, runs no command logic and never writes the outbox, but drops every undo and redo step on
// this replica that holds an entity the batch changed (histories.drop, ADR 0013). When the
// effective state changed, it bumps the revision once and publishes one ChangeEvent with
// SyncClient(b.Source) as origin.
func (s *Service) ApplyRemote(ctx context.Context, b RemoteBatch) (RemoteResult, error) {
	if !canonicalUUID(domain.ID(b.Source)) {
		return RemoteResult{}, fmt.Errorf("%w: source replica must be a canonical UUID", ErrInvalid)
	}
	for i, w := range b.Writes {
		if err := checkWrite(w); err != nil {
			return RemoteResult{}, fmt.Errorf("%w: write %d (%.64s %.256s %.64s): %w", ErrInvalid, i, w.Entity, w.ID, w.Group, err)
		}
	}
	if len(b.Writes) == 0 {
		return RemoteResult{}, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	candidates := remoteTasks(b.Writes)
	before := make(map[domain.ID]view, len(candidates))
	for _, id := range candidates {
		if t, ok := s.tasks[id]; ok {
			before[id] = view{t, s.relations(id)}
		}
	}
	rel0 := s.neighbourRelations(candidates)
	merged, err := s.store.Merge(ctx, b.Writes)
	if err != nil {
		return RemoteResult{}, err
	}
	m := merged.Mutation
	changedSeries, removedSeries := s.seriesDiff(m)
	var removed []domain.ID
	for _, id := range m.Remove {
		if s.isLive(id) {
			removed = append(removed, id)
		}
	}
	s.commit(m, merged.Stamps)
	s.history.drop(merged.Changed)
	for id, t := range merged.DeletedTasks {
		s.deleted[id] = t.CreatedAt
	}
	for id, v := range s.normalize() {
		if _, ok := before[id]; !ok {
			before[id] = v
		}
		candidates = append(candidates, id)
	}
	slices.Sort(candidates)
	candidates = slices.Compact(candidates)
	s.kickReminders()
	s.notifyNext()

	res := RemoteResult{
		Changed: merged.Changed, Received: merged.Received, Won: merged.Won, Ignored: merged.Ignored, Held: merged.Held,
	}
	upserted, rel := s.affected(candidates, rel0)
	ev := ChangeEvent{Origin: SyncClient(b.Source), Removed: removed, RemovedSeries: removedSeries}
	for _, t := range upserted {
		r := rel[t.ID]
		if old, ok := before[t.ID]; ok && sameTask(old.task, t) && equalRelations(old.rel, r) {
			continue // a winning write that set the same value: nothing visible changed
		}
		ev.Upserted = append(ev.Upserted, t)
		if ev.Relations == nil {
			ev.Relations = make(map[domain.ID]Relations, len(upserted))
		}
		ev.Relations[t.ID] = r
	}
	if len(ev.Upserted) == 0 && len(ev.Removed) == 0 && len(changedSeries) == 0 && len(ev.RemovedSeries) == 0 {
		return res, nil
	}
	ev.Series = s.seriesOf(ev.Upserted, changedSeries...)
	s.publish(ev)
	return res, nil
}

// view is a live task as reads show it.
type view struct {
	task domain.Task
	rel  Relations
}

// sameTask reports whether a and b hold the same synced values (UpdatedAt is replica-local).
func sameTask(a, b domain.Task) bool {
	return maps.EqualFunc(domain.TaskGroupsV1(a, true), domain.TaskGroupsV1(b, true), bytes.Equal)
}

// remoteTasks returns the tasks the writes may change, sorted, each once: the tasks written, the
// tasks whose reminders are written and both tasks of each written link.
func remoteTasks(ws []GroupWrite) []domain.ID {
	var ids []domain.ID
	for _, w := range ws {
		switch w.Entity {
		case domain.EntityTask, domain.EntityReminder:
			ids = append(ids, domain.ID(w.ID))
		case domain.EntityLink:
			lo, hi, _ := strings.Cut(w.ID, "/")
			ids = append(ids, domain.ID(lo), domain.ID(hi))
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// CheckRemoteWrite reports whether ApplyRemote would accept w: the same predicate it runs on
// every write of a batch, so a sync client can skip an invalid record on its own instead of
// failing its whole batch (docs/adr/0035-sync-client.md). Errors wrap ErrInvalid and name the
// register and the rule, never the value.
func CheckRemoteWrite(w GroupWrite) error {
	if err := checkWrite(w); err != nil {
		return fmt.Errorf("%w: %.64s %.256s %.64s: %w", ErrInvalid, w.Entity, w.ID, w.Group, err)
	}
	return nil
}

// checkWrite checks that w is a write another replica could have made: a canonical stamp replica,
// a schema version, an ID of its entity's form and a JSON object of at most
// domain.MaxGroupValue bytes; and, for a group of schema 1, a value the domain decoders accept,
// whose task references are canonical UUIDs. Errors name the rule, never the value.
func checkWrite(w GroupWrite) error {
	switch {
	case !canonicalUUID(domain.ID(w.Stamp.Replica)):
		return fmt.Errorf("stamp replica must be a canonical UUID")
	case !domain.ValidStamp(w.Stamp):
		return fmt.Errorf("stamp wall time must be in 1..%d ms", domain.MaxStampWall)
	case w.Version < 1:
		return fmt.Errorf("schema version %d", w.Version)
	case w.Entity == "" || w.Group == "" || len(w.Entity) > maxName || len(w.Group) > maxName:
		return fmt.Errorf("entity and group names must have 1..%d bytes", maxName)
	case len(w.Value) > domain.MaxGroupValue:
		return fmt.Errorf("value larger than %d bytes", domain.MaxGroupValue)
	case !json.Valid(w.Value) || !bytes.HasPrefix(w.Value, []byte("{")):
		return fmt.Errorf("value is not a JSON object")
	}
	known := domain.KnownGroup(w.Entity, w.Group)
	switch w.Entity {
	case domain.EntityLink:
		lo, hi, ok := strings.Cut(w.ID, "/")
		if !ok || !canonicalUUID(domain.ID(lo)) || !canonicalUUID(domain.ID(hi)) || lo >= hi {
			return fmt.Errorf("link ID must be two canonical UUIDs, lower first")
		}
	case domain.EntityTask, domain.EntitySeries, domain.EntityReminder:
		if !canonicalUUID(domain.ID(w.ID)) {
			return fmt.Errorf("ID must be a canonical UUID")
		}
	default:
		if w.ID == "" || len(w.ID) > maxForeignID {
			return fmt.Errorf("ID must have 1..%d bytes", maxForeignID)
		}
	}
	if !known || w.Version != domain.GroupSchemaV1 {
		return nil // kept and merged, never interpreted
	}
	refs, err := decodeV1(w)
	if err != nil {
		return err
	}
	for _, id := range refs {
		if id != "" && !canonicalUUID(id) {
			return fmt.Errorf("referenced task or series must be a canonical UUID")
		}
	}
	return nil
}

// decodeV1 decodes a schema-1 value of a known group and returns the task and series IDs it
// refers to.
func decodeV1(w GroupWrite) ([]domain.ID, error) {
	switch w.Entity {
	case domain.EntityTask:
		if w.Group == domain.GroupAlive {
			_, _, err := domain.DecodeAliveV1(w.Value)
			return nil, err
		}
		t, err := domain.ApplyTaskGroupV1(domain.Task{ID: domain.ID(w.ID)}, w.Group, w.Value)
		return []domain.ID{t.ParentID, t.SeriesID}, err
	case domain.EntityLink:
		_, _, err := domain.DecodeLinkV1(w.ID, w.Value)
		return nil, err
	case domain.EntitySeries:
		if w.Group == domain.GroupPresent {
			_, err := domain.DecodePresentV1(w.Value)
			return nil, err
		}
		sr, err := domain.ApplySeriesGroupV1(domain.Series{ID: domain.ID(w.ID)}, w.Group, w.Value)
		return []domain.ID{sr.Open}, err
	case domain.EntityReminder:
		_, _, err := domain.DecodeReminderV1(domain.ID(w.ID), w.Value)
		return nil, err
	}
	return nil, nil
}
