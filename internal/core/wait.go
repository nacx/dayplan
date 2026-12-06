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
	"context"
	"time"
)

// minWait is the shortest wait between two checks of a watcher loop, so a due or past
// deadline never spins.
const minWait = time.Millisecond

// waitFor sleeps for d, but at least minWait, or until kick receives. It returns false when
// ctx ends first and true otherwise. A nil kick never fires. Callers cap d themselves, so a
// sleeping Mac or a clock jump is noticed at the next wake.
func waitFor(ctx context.Context, d time.Duration, kick <-chan struct{}) bool {
	timer := time.NewTimer(max(d, minWait))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	case <-kick:
		return true
	}
}
