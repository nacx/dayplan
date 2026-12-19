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

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/internal/core"
)

// codec.go is the one place values are sealed for the worker and opened from it. Until
// end-to-end encryption every record is plaintext, key ID 0.

// seal turns a pending write into the record pushed to the worker.
//
//nolint:unused // contract stub
func seal(_ core.GroupWrite) *syncv1.Record { return nil }

// open turns a pulled record into a write for ApplyRemote; a record it can't open is skipped.
//
//nolint:unused // contract stub
func open(_ *syncv1.Record) (core.GroupWrite, error) {
	return core.GroupWrite{}, errors.ErrUnsupported
}
