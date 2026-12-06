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

package notify

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

// Reminders is what the adapter needs from the core (core.Planner satisfies it).
type Reminders interface {
	WatchReminders(ctx context.Context) <-chan core.DueReminder
	Subscribe(ctx context.Context) <-chan core.ChangeEvent
	SetReminder(ctx context.Context, cmd core.SetReminder) (core.Result, error)
}

var _ Reminders = core.Planner(nil)

// Notification is one OS notification. ID is the task ID, so a newer one replaces an older one.
// The shell's Notifier attaches the "reminder" category (the snooze actions) to every one.
type Notification struct {
	ID    string
	Title string // "Untitled task" for a blank title
	Body  string // "Was due 09:00" / "Was due Mon 09:00" when late, else ""
	Day   string // the task's day, "2026-12-01", for the click (reveal)
}

// Notifier is the OS notification port, implemented by the shell.
type Notifier interface {
	// Authorize asks for permission on first use, then answers without asking.
	Authorize() (bool, error)
	// Send shows n, replacing a delivered notification with the same ID.
	Send(n Notification) error
	// Withdraw removes the delivered notification with this ID, if any.
	Withdraw(id string)
}

// Response is a user's answer to a notification: a click (Open) or a snooze choice.
type Response struct {
	TaskID string
	Open   bool
	Snooze domain.Snooze // zero when Open
}

// ShellClient is the client ID of changes the shell makes (snoozes).
const ShellClient core.ClientID = "dayplan.shell"

// untitled is the notification title of a task whose title is blank.
const untitled = "Untitled task"

// Bounds of the wait before resubscribing to a stream the core dropped.
const (
	minBackoff = 100 * time.Millisecond
	maxBackoff = 5 * time.Second
)

// Run delivers due reminders until ctx ends: Send each DueReminder, and Withdraw a delivered
// notification whose task was completed or removed. Authorize runs once (sync.Once) in its own
// goroutine, started when a change event first shows an active reminder (the user set one) or
// by the first due reminder; it never blocks the loop (the OS prompt can stay open for minutes),
// and Send doesn't wait for it. When the Subscribe or WatchReminders channel closes while ctx is
// live (the core dropped a slow consumer), Run logs at Warn and resubscribes with bounded backoff
// (100 ms doubling to 5 s, reset once a resubscribed stream delivers). Errors are logged at Warn (task
// ID only) and never retried.
func Run(ctx context.Context, r Reminders, n Notifier, clock core.Clock, log *slog.Logger) {
	d := &deliverer{n: n, clock: clock, log: log, delivered: map[domain.ID]struct{}{}}
	due := &stream[core.DueReminder]{name: "reminders", watch: r.WatchReminders, wait: minBackoff}
	changes := &stream[core.ChangeEvent]{name: "changes", watch: r.Subscribe, wait: minBackoff}
	due.ch, changes.ch = due.watch(ctx), changes.watch(ctx)
	// onDue handles a receive from the due stream; false means Run is done.
	onDue := func(rem core.DueReminder, ok bool) bool {
		if ok {
			d.deliver(rem)
		}
		return due.received(ctx, ok, log)
	}
	for {
		// Due reminders first. The core queues a reminder before it publishes any later change
		// to its task, so a completion is never handled before the delivery it withdraws.
		select {
		case rem, ok := <-due.ch:
			if !onDue(rem, ok) {
				return
			}
			continue
		default:
		}
		select {
		case <-ctx.Done():
			return
		case rem, ok := <-due.ch:
			if !onDue(rem, ok) {
				return
			}
		case ev, ok := <-changes.ch:
			if !changes.received(ctx, ok, log) {
				return
			}
			if ok {
				d.changed(ev)
			}
		case <-due.retry:
			due.resubscribe(ctx)
		case <-changes.retry:
			changes.resubscribe(ctx)
		}
	}
}

// stream is one of the core's streams Run reads, resubscribed when the core drops it.
type stream[T any] struct {
	name  string
	watch func(context.Context) <-chan T
	ch    <-chan T
	retry <-chan time.Time
	wait  time.Duration // before the next resubscribe
}

// received accounts for a receive from ch: a value resets the backoff; a closed channel arms
// the resubscribe, unless ctx ended, in which case it reports false (Run is done).
func (s *stream[T]) received(ctx context.Context, ok bool, log *slog.Logger) bool {
	if ok {
		s.wait = minBackoff
		return true
	}
	if ctx.Err() != nil {
		return false
	}
	log.Warn("notifications: stream dropped, watching again", "stream", s.name, "after", s.wait)
	s.ch = nil
	s.retry = time.After(s.wait)
	s.wait = min(2*s.wait, maxBackoff)
	return true
}

// resubscribe watches the stream again after a drop.
func (s *stream[T]) resubscribe(ctx context.Context) {
	s.retry = nil
	s.ch = s.watch(ctx)
}

// deliverer turns due reminders into notifications and withdraws them when their task is
// done or gone. It is used by Run's goroutine only.
type deliverer struct {
	n         Notifier
	clock     core.Clock
	log       *slog.Logger
	once      sync.Once
	delivered map[domain.ID]struct{} // notifications sent and not withdrawn
}

// deliver sends the notification of a due reminder.
func (d *deliverer) deliver(rem core.DueReminder) {
	d.authorize()
	title := rem.Title
	if strings.TrimSpace(title) == "" {
		title = untitled
	}
	err := d.n.Send(Notification{
		ID:    string(rem.TaskID),
		Title: title,
		Body:  Body(rem, d.clock.Now()),
		Day:   rem.Day.String(),
	})
	if err != nil {
		d.log.Warn("send notification", "task", rem.TaskID, "error", err)
		return
	}
	d.delivered[rem.TaskID] = struct{}{}
}

// changed withdraws the notifications of tasks completed or removed by ev, and asks for
// permission the first time a task shows an active reminder.
func (d *deliverer) changed(ev core.ChangeEvent) {
	for _, id := range ev.Removed {
		d.withdraw(id)
	}
	for _, t := range ev.Upserted {
		if t.Done() {
			d.withdraw(t.ID)
		}
		if !ev.Relations[t.ID].Reminder.IsZero() {
			d.authorize()
		}
	}
}

// withdraw removes the delivered notification of a task, if Run sent one.
func (d *deliverer) withdraw(id domain.ID) {
	if _, ok := d.delivered[id]; !ok {
		return
	}
	delete(d.delivered, id)
	d.n.Withdraw(string(id))
}

// authorize asks for permission once, in its own goroutine: the OS prompt can stay open for
// minutes and nothing waits for it.
func (d *deliverer) authorize() {
	d.once.Do(func() {
		go func() {
			allowed, err := d.n.Authorize()
			if err != nil {
				d.log.Warn("authorize notifications", "error", err)
				return
			}
			d.log.Debug("authorize notifications", "allowed", allowed)
		}()
	})
}

// Respond applies a snooze through SetReminder at domain.SnoozeAt(clock.Now(), resp.Snooze)
// (errors logged at Debug and dropped: the task is done or gone). Open is the shell's to handle
// (reveal); Respond ignores it.
func Respond(ctx context.Context, r Reminders, clock core.Clock, resp Response, log *slog.Logger) {
	if resp.Open {
		return
	}
	_, err := r.SetReminder(ctx, core.SetReminder{
		Client: ShellClient,
		ID:     domain.ID(resp.TaskID),
		At:     domain.SnoozeAt(clock.Now(), resp.Snooze),
	})
	if err != nil {
		log.Debug("snooze reminder", "task", resp.TaskID, "error", err)
	}
}

// Body is the notification body for a due reminder at now: "Was due 09:00" when it is late
// and was due today, "Was due Mon 09:00" when late from another day, else empty.
func Body(d core.DueReminder, now time.Time) string {
	if !d.Late {
		return ""
	}
	at := d.At.In(now.Location())
	ay, am, ad := at.Date()
	ny, nm, nd := now.Date()
	if ay == ny && am == nm && ad == nd {
		return "Was due " + at.Format("15:04")
	}
	return "Was due " + at.Format("Mon 15:04")
}
