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
	"fmt"
	"math"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

// loadReplica reads this install's replica and clock state into s.hlc.
func (s *Store) loadReplica(ctx context.Context) error {
	var (
		replica       string
		wall, counter int64
	)
	if err := s.db.QueryRowContext(ctx, "SELECT replica, wall, counter FROM sync_replica WHERE id = 1").
		Scan(&replica, &wall, &counter); err != nil {
		return fmt.Errorf("load replica: %w", err)
	}
	if counter < 0 || counter > math.MaxUint32 {
		return fmt.Errorf("load replica: invalid clock counter %d", counter)
	}
	s.hlc = domain.NewHLC(replica, domain.Stamp{Wall: wall, Counter: uint32(counter)})
	return nil
}

// Outbox implements core.Store.
func (s *Store) Outbox(ctx context.Context, limit int) ([]core.GroupWrite, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("outbox limit %d: %w", limit, core.ErrInvalid)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT seq, entity, entity_id, grp, value, version, wall, counter, replica
		FROM sync_outbox ORDER BY seq LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("read outbox: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []core.GroupWrite
	for rows.Next() {
		var (
			w                    core.GroupWrite
			seq, counter         int64
			entity, group, value string
		)
		if err := rows.Scan(&seq, &entity, &w.ID, &group, &value, &w.Version, &w.Stamp.Wall, &counter,
			&w.Stamp.Replica); err != nil {
			return nil, fmt.Errorf("scan outbox: %w", err)
		}
		if seq < 0 || counter < 0 || counter > math.MaxUint32 {
			return nil, fmt.Errorf("outbox row %d: invalid counter %d", seq, counter)
		}
		w.Seq, w.Stamp.Counter = uint64(seq), uint32(counter)
		w.Entity, w.Group, w.Value = domain.Entity(entity), domain.Group(group), []byte(value)
		out = append(out, w)
	}
	return out, rows.Err()
}

// AckOutbox implements core.Store.
func (s *Store) AckOutbox(ctx context.Context, upTo uint64) error {
	if upTo > math.MaxInt64 {
		upTo = math.MaxInt64
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM sync_outbox WHERE seq <= ?", int64(upTo)); err != nil {
		return fmt.Errorf("ack outbox: %w", err)
	}
	return nil
}
