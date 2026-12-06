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

// Package testutil holds test doubles shared by the unit, acceptance and e2e tests. It imports
// nothing from dayplan, so any package's tests can use it; production code must not.
package testutil

import (
	"sync"
	"time"
)

// Fixed is a clock that always returns the same time.
type Fixed time.Time

// Now returns the fixed time.
func (c Fixed) Now() time.Time { return time.Time(c) }

// Settable is a clock whose time a test can move, e.g. past midnight. It is safe for
// concurrent use.
type Settable struct {
	mu  sync.Mutex
	now time.Time
}

// NewSettable returns a Settable set to now.
func NewSettable(now time.Time) *Settable { return &Settable{now: now} }

// Now returns the current time of the clock.
func (c *Settable) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Set moves the clock to now.
func (c *Settable) Set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}
