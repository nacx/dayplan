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
// drives a Badge, which the shell implements. macOS draws the badge only for an app allowed to
// send notifications, so Run asks for that permission through an Authorizer, also implemented
// by the shell. It depends on the standard library only, so it knows nothing about Wails.
package dockbadge

import (
	"context"
	"log/slog"
	"strconv"
)

// Badge is the app icon's badge, implemented by the shell.
type Badge interface {
	Set(label string) error
	Remove() error
}

// Authorizer asks macOS for the notification permission, which the Dock needs to draw the badge.
type Authorizer interface {
	// Authorize asks for permission on first use, then answers without asking. It can block
	// for as long as the OS prompt stays open.
	Authorize() (bool, error)
}

// Label returns the badge text for a pending count: "" (no badge) for 0 or less, else the
// exact decimal number.
func Label(n int) string {
	if n <= 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// Run keeps badge in sync with the pending counts read from counts (the channel returned by
// core.Planner.WatchPendingCount) until counts is closed or ctx is done. A failing Set/Remove
// is logged at Warn and not retried: the badge is reapplied when the count next changes.
//
// Run also asks auth for permission once, in its own goroutine, so the badge never waits for
// the OS prompt. The badge is set whatever the answer; once permission is granted, the latest
// count is applied again so the Dock draws it at once. A refusal is logged once at Info (the
// badge stays hidden), and a failed request at Warn.
func Run(ctx context.Context, counts <-chan int, badge Badge, auth Authorizer, log *slog.Logger) {
	answers := make(chan authorization, 1) // never blocks the asking goroutine
	go func() {
		allowed, err := auth.Authorize()
		answers <- authorization{allowed: allowed, err: err}
	}()
	last, seen := 0, false // the latest count, once one has been read
	for {
		select {
		case <-ctx.Done():
			return
		case a := <-answers:
			answers = nil
			switch {
			case a.err != nil:
				log.Warn("authorize dock badge", "error", a.err)
			case !a.allowed:
				log.Info("dock badge hidden: notifications are not allowed for dayplan")
			case seen:
				apply(badge, last, log)
			}
		case n, ok := <-counts:
			if !ok {
				return
			}
			last, seen = n, true
			apply(badge, n, log)
		}
	}
}

// authorization is the answer to Authorize.
type authorization struct {
	allowed bool
	err     error
}

// apply shows count n, logging a failure at Warn.
func apply(badge Badge, n int, log *slog.Logger) {
	if err := show(badge, n); err != nil {
		log.Warn("update dock badge", "count", n, "error", err)
	}
}

// show sets the badge for count n, removing it when there is nothing to show. Wails draws a dot
// for an empty label, so 0 never goes through Set.
func show(badge Badge, n int) error {
	label := Label(n)
	if label == "" {
		return badge.Remove()
	}
	return badge.Set(label)
}
