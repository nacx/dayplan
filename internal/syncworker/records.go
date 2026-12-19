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
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/sqlitedb"
)

// Record is one register write as relayed; its fields map 1:1 to core.GroupWrite, plus KeyID.
type Record struct {
	// Seq is assigned when the record is stored; Push ignores it.
	Seq    uint64
	Entity domain.Entity
	// ID is the entity's ID within its kind.
	ID    string
	Group domain.Group
	Stamp domain.Stamp
	// Version is the value's schema version, 1 or more.
	Version int
	// KeyID is the key the value is sealed with; 0 means plaintext.
	KeyID uint32
	// Value is opaque to the worker.
	Value []byte
}

// Page is one Pull result.
type Page struct {
	Records []Record
	// Next is the seq of the last record, or the requested afterSeq when there is none.
	Next uint64
	// More reports whether records above Next exist.
	More bool
}

// validRecord checks a record's routing fields; the value is opaque and only its size counts.
func validRecord(r Record) error {
	for _, f := range []struct{ name, v string }{
		{"entity", string(r.Entity)}, {"entity ID", r.ID}, {"group", string(r.Group)}, {"replica", r.Stamp.Replica},
	} {
		if f.v == "" || len(f.v) > MaxNameBytes {
			return fmt.Errorf("%w: %s must be 1 to %d bytes", ErrInvalid, f.name, MaxNameBytes)
		}
	}
	switch {
	case !domain.ValidStamp(r.Stamp):
		return fmt.Errorf("%w: stamp wall time %d is out of range", ErrInvalid, r.Stamp.Wall)
	case r.Version < 1 || r.Version > math.MaxInt32:
		return fmt.Errorf("%w: schema version must be 1 or more", ErrInvalid)
	case len(r.Value) > MaxValueBytes:
		return fmt.Errorf("%w: value is over %d bytes", ErrInvalid, MaxValueBytes)
	}
	return nil
}

// Push stores records in one transaction (all or nothing), in order: each replaces its
// register's record only when its stamp is newer (domain.Stamp.Compare), taking a fresh seq;
// an equal or older one is skipped. It returns the head seq after the push. Errors: ErrInvalid.
func (w *Worker) Push(ctx context.Context, rs []Record) (uint64, error) {
	if len(rs) == 0 || len(rs) > MaxPushRecords {
		return 0, fmt.Errorf("%w: a push holds 1 to %d records", ErrInvalid, MaxPushRecords)
	}
	for i, r := range rs {
		if err := validRecord(r); err != nil {
			return 0, fmt.Errorf("record %d: %w", i, err)
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	var (
		head            uint64
		stored, skipped int
	)
	err := sqlitedb.InTx(ctx, w.db, func(tx *sql.Tx) error {
		for _, r := range rs {
			ok, err := storeRecord(ctx, tx, r)
			if err != nil {
				return err
			}
			if ok {
				stored++
			} else {
				skipped++
			}
		}
		var err error
		head, err = headSeq(ctx, tx)
		return err
	})
	if err != nil {
		return 0, err
	}
	if stored > 0 {
		w.heads.publish(head)
	}
	w.opts.log.Debug("records pushed", "stored", stored, "skipped", skipped, "head", head)
	return head, nil
}

// storeRecord stores r unless its register holds a record with an equal or newer stamp, and
// reports whether it did. A replaced record is deleted first, so r takes a fresh seq.
func storeRecord(ctx context.Context, tx *sql.Tx, r Record) (bool, error) {
	var (
		cur     domain.Stamp
		counter int64
	)
	err := tx.QueryRowContext(ctx, "SELECT wall, counter, replica FROM records WHERE entity = ? AND entity_id = ? AND grp = ?",
		string(r.Entity), r.ID, string(r.Group)).Scan(&cur.Wall, &counter, &cur.Replica)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return false, fmt.Errorf("read register: %w", err)
	default:
		if counter < 0 || counter > math.MaxUint32 {
			return false, fmt.Errorf("read register: counter %d out of range", counter)
		}
		cur.Counter = uint32(counter)
		if r.Stamp.Compare(cur) <= 0 {
			return false, nil
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM records WHERE entity = ? AND entity_id = ? AND grp = ?",
			string(r.Entity), r.ID, string(r.Group)); err != nil {
			return false, fmt.Errorf("replace register: %w", err)
		}
	}
	value := r.Value
	if value == nil {
		value = []byte{}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO records
		(entity, entity_id, grp, wall, counter, replica, schema_version, key_id, value)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		string(r.Entity), r.ID, string(r.Group), r.Stamp.Wall, int64(r.Stamp.Counter), r.Stamp.Replica,
		r.Version, int64(r.KeyID), value); err != nil {
		return false, fmt.Errorf("store record: %w", err)
	}
	return true, nil
}

// querier is what headSeq needs from a *sql.DB or a *sql.Tx.
type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// headSeq returns the highest stored seq, 0 when none is stored.
func headSeq(ctx context.Context, q querier) (uint64, error) {
	var head int64
	if err := q.QueryRowContext(ctx, "SELECT coalesce(max(seq), 0) FROM records").Scan(&head); err != nil {
		return 0, fmt.Errorf("read head: %w", err)
	}
	if head < 0 {
		return 0, fmt.Errorf("read head: seq %d out of range", head)
	}
	return uint64(head), nil
}

// Pull returns records with seq > afterSeq in seq order; limit 0 means DefaultPullLimit, larger
// than MaxPullLimit is clamped, negative is ErrInvalid. A page also ends, with More set, before
// its values exceed MaxPullBytes; it always holds at least one record.
func (w *Worker) Pull(ctx context.Context, afterSeq uint64, limit int) (Page, error) {
	switch {
	case limit < 0:
		return Page{}, fmt.Errorf("%w: negative page size", ErrInvalid)
	case limit == 0:
		limit = DefaultPullLimit
	case limit > MaxPullLimit:
		limit = MaxPullLimit
	}
	page := Page{Next: afterSeq}
	if afterSeq > math.MaxInt64 {
		return page, nil // above any seq SQLite can assign
	}
	rows, err := w.db.QueryContext(ctx, `SELECT seq, entity, entity_id, grp, wall, counter, replica, schema_version, key_id, value
		FROM records WHERE seq > ? ORDER BY seq LIMIT ?`, int64(afterSeq), limit+1)
	if err != nil {
		return Page{}, fmt.Errorf("pull: %w", err)
	}
	defer func() { _ = rows.Close() }()
	size := 0
	for rows.Next() {
		if len(page.Records) == limit {
			page.More = true
			break
		}
		r, err := scanRecord(rows)
		if err != nil {
			return Page{}, err
		}
		if len(page.Records) > 0 && size+len(r.Value) > MaxPullBytes {
			page.More = true
			break
		}
		size += len(r.Value)
		page.Records = append(page.Records, r)
		page.Next = r.Seq
	}
	if err := rows.Err(); err != nil {
		return Page{}, fmt.Errorf("pull: %w", err)
	}
	return page, nil
}

// scanRecord scans one records row, range-checking every column before narrowing it.
func scanRecord(rows *sql.Rows) (Record, error) {
	var (
		r                            Record
		seq, counter, version, keyID int64
		entity, group                string
	)
	if err := rows.Scan(&seq, &entity, &r.ID, &group, &r.Stamp.Wall, &counter, &r.Stamp.Replica, &version, &keyID, &r.Value); err != nil {
		return Record{}, fmt.Errorf("pull: %w", err)
	}
	if seq < 1 || counter < 0 || counter > math.MaxUint32 || version < 1 || version > math.MaxInt32 || keyID < 0 || keyID > math.MaxUint32 {
		return Record{}, fmt.Errorf("pull: record %d has an out-of-range column", seq)
	}
	r.Seq, r.Stamp.Counter, r.Version, r.KeyID = uint64(seq), uint32(counter), int(version), uint32(keyID)
	r.Entity, r.Group = domain.Entity(entity), domain.Group(group)
	return r, nil
}
