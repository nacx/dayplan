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

	"github.com/nacx/dayplan/internal/domain"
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

// Push stores records in one transaction (all or nothing): each replaces its register's record
// only when its stamp is newer (domain.Stamp.Compare), taking a fresh seq; others are skipped.
// It returns the head seq after the push. Errors: ErrInvalid.
func (w *Worker) Push(_ context.Context, _ []Record) (uint64, error) {
	return 0, errNotImplemented
}

// Pull returns records with seq > afterSeq in seq order; limit 0 means DefaultPullLimit, larger
// than MaxPullLimit is clamped, negative is ErrInvalid.
func (w *Worker) Pull(_ context.Context, _ uint64, _ int) (Page, error) {
	return Page{}, errNotImplemented
}
