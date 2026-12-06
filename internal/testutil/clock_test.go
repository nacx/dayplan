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

package testutil_test

import (
	"sync"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/testutil"
)

var now = time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)

func TestFixed(t *testing.T) {
	c := testutil.Fixed(now)
	if got := c.Now(); !got.Equal(now) {
		t.Fatalf("Now() = %v, want %v", got, now)
	}
}

func TestSettable(t *testing.T) {
	c := testutil.NewSettable(now)
	if got := c.Now(); !got.Equal(now) {
		t.Fatalf("Now() = %v, want %v", got, now)
	}
	later := now.Add(25 * time.Hour)
	c.Set(later)
	if got := c.Now(); !got.Equal(later) {
		t.Fatalf("after Set: Now() = %v, want %v", got, later)
	}
}

// TestSettableConcurrent runs Set and Now together; -race reports a missing lock.
func TestSettableConcurrent(t *testing.T) {
	c := testutil.NewSettable(now)
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			c.Set(now.Add(time.Duration(i) * time.Minute))
		}()
		go func() {
			defer wg.Done()
			_ = c.Now()
		}()
	}
	wg.Wait()
	if got := c.Now(); got.Before(now) || got.After(now.Add(9*time.Minute)) {
		t.Fatalf("Now() = %v, want one of the times set", got)
	}
}
