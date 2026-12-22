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
	"testing"
	"time"
)

// TestBackoffDefaultSchedule pins the default retry schedule that AC-19 of sync-client relies on
// (its acceptance test runs it sped up): 1 s, doubling, capped at 5 min, ±20 % jitter, and back
// to 1 s after a reset.
func TestBackoffDefaultSchedule(t *testing.T) {
	if DefaultBackoffFloor != time.Second || DefaultBackoffCeiling != 5*time.Minute {
		t.Fatalf("default backoff %s..%s, want 1s..5m", DefaultBackoffFloor, DefaultBackoffCeiling)
	}
	want := []time.Duration{
		1 * time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second,
		32 * time.Second, 64 * time.Second, 128 * time.Second, 256 * time.Second,
		5 * time.Minute, 5 * time.Minute,
	}
	for _, tc := range []struct {
		name   string
		rand   float64
		factor float64
	}{
		{"no jitter", 0.5, 1},
		{"least jitter", 0, 0.8},
		{"most jitter", 1, 1.2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newBackoff(DefaultBackoffFloor, DefaultBackoffCeiling)
			b.rand = func() float64 { return tc.rand }
			for i, w := range want {
				if got, w := b.delay(), time.Duration(float64(w)*tc.factor); got != w {
					t.Fatalf("delay %d = %s, want %s", i, got, w)
				}
			}
			b.reset()
			if got, w := b.delay(), time.Duration(float64(time.Second)*tc.factor); got != w {
				t.Errorf("delay after reset = %s, want %s", got, w)
			}
		})
	}
}
