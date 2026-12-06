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

package recurringtasks_test

import (
	"testing"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
)

// AC-16: the Task message has no snoozed_until field, and field number 9 and the name are
// reserved. (`make breaking` against main is the CI half of this AC.)
func TestAC16_SnoozeIsGoneFromTheAPI(t *testing.T) {
	md := (&dayplanv1.Task{}).ProtoReflect().Descriptor()
	if f := md.Fields().ByNumber(9); f != nil {
		t.Errorf("Task has field 9 (%s), want it removed", f.Name())
	}
	if f := md.Fields().ByName("snoozed_until"); f != nil {
		t.Errorf("Task has field snoozed_until (%d), want it removed", f.Number())
	}
	if !md.ReservedRanges().Has(9) {
		t.Error("Task does not reserve field number 9")
	}
	if !md.ReservedNames().Has("snoozed_until") {
		t.Error(`Task does not reserve the name "snoozed_until"`)
	}
}
