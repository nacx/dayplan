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

package connectapi

import (
	"errors"
	"testing"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
)

func TestPriorityFromProto(t *testing.T) {
	for d, p := range priorityToProto {
		got, err := priorityFromProto(p)
		if err != nil || got != d {
			t.Errorf("priorityFromProto(%v) = %v, %v; want %v", p, got, err, d)
		}
	}
	if _, err := priorityFromProto(dayplanv1.Priority(7)); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("priorityFromProto(7) error = %v, want ErrInvalid", err)
	}
}
