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

// Package dockbadge keeps the app icon's badge in sync with the core's pending count. It is an
// output adapter: it reads the counts from core.Planner.WatchPendingCount (handed in by main) and
// drives a Badge, which the shell implements. It depends on the standard library only, so it
// knows nothing about Wails.
package dockbadge

import (
	"context"
	"log/slog"
)

// Badge is the app icon's badge, implemented by the shell.
type Badge interface {
	Set(label string) error
	Remove() error
}

// Label returns the badge text for a pending count: "" (no badge) for 0 or less, else the
// exact decimal number.
func Label(n int) string {
	_ = n
	return ""
}

// Run keeps badge in sync with the pending counts read from counts (the channel returned by
// core.Planner.WatchPendingCount) until counts is closed or ctx is done. A failing Set/Remove
// is logged at Warn and retried on the next value.
func Run(ctx context.Context, counts <-chan int, badge Badge, log *slog.Logger) {
	_, _, _, _ = ctx, counts, badge, log
}
