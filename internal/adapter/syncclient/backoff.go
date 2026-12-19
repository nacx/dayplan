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
	"math/rand/v2"
	"time"
)

// jitter is the ±fraction applied to each backoff delay, so devices don't retry in step.
const jitter = 0.2

// backoff is an exponential retry delay: floor, doubling, capped at ceiling, each with ±20 %
// jitter; reset starts over after a success.
type backoff struct {
	floor, ceiling time.Duration
	next           time.Duration
	rand           func() float64 // in [0, 1)
}

func newBackoff(floor, ceiling time.Duration) *backoff {
	return &backoff{floor: floor, ceiling: ceiling, next: floor, rand: rand.Float64} //nolint:gosec // retry jitter, not a secret
}

// delay returns the next delay and doubles the one after it, up to the ceiling.
func (b *backoff) delay() time.Duration {
	d := b.next
	b.next = min(2*b.next, b.ceiling)
	return time.Duration(float64(d) * (1 - jitter + 2*jitter*b.rand()))
}

// reset starts over from the floor.
func (b *backoff) reset() { b.next = b.floor }
