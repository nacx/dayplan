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
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/nacx/dayplan/internal/domain"
)

// Reminders: a task's one reminder is stored beside it (like a link), not in domain.Task, so
// task undo steps never carry it and only SetReminder and ClearReminder are reminder steps. It
// is active while its task is live and unfinished: completing or deleting the task cancels it by
// derivation and undoing that restores it.

// SetReminder implements Planner.
func (s *Service) SetReminder(ctx context.Context, cmd SetReminder) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	if !canonicalUUID(cmd.ID) {
		return Result{}, fmt.Errorf("%w: task id %q is not a UUID", ErrInvalid, cmd.ID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	if t.Done() {
		return Result{}, fmt.Errorf("%w: task %q is done", ErrPrecondition, t.ID)
	}
	at, ok := domain.ReminderAt(cmd.At, s.clock.Now())
	if !ok {
		return Result{}, fmt.Errorf("%w: reminder time %s is not after the current minute", ErrInvalid, cmd.At)
	}
	var before *domain.Reminder
	if old, ok := s.reminders[t.ID]; ok {
		if old.At.Equal(at) {
			return s.result(t, s.revision), nil
		}
		before = &old
	}
	r := domain.Reminder{Task: t.ID, At: at}
	ev, err := s.apply(ctx, cmd.Client, reminderChange(t.ID, before, &r), true)
	if err != nil {
		return Result{}, fmt.Errorf("set reminder: %w", err)
	}
	return s.result(t, ev.Revision), nil
}

// ClearReminder implements Planner.
func (s *Service) ClearReminder(ctx context.Context, cmd ClearReminder) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	if !canonicalUUID(cmd.ID) {
		return Result{}, fmt.Errorf("%w: task id %q is not a UUID", ErrInvalid, cmd.ID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	// The stored reminder, active or not: on a done task this drops the inactive one.
	old, ok := s.reminders[t.ID]
	if !ok {
		return s.result(t, s.revision), nil
	}
	ev, err := s.apply(ctx, cmd.Client, reminderChange(t.ID, &old, nil), true)
	if err != nil {
		return Result{}, fmt.Errorf("clear reminder: %w", err)
	}
	return s.result(t, ev.Revision), nil
}

// reminderBuffer is how many due reminders a watcher may hold before the scheduler waits for it.
const reminderBuffer = 64

// reminderDrain is how long the scheduler gives its watchers to make room when due reminders
// don't fit their buffers; a watcher still full after it is dropped.
const reminderDrain = 100 * time.Millisecond

// UseSyncer binds the sync client the late-reminder hold asks; nil means no hold, as on an
// unpaired device. Main calls it once the client exists: the client needs the Service, so it
// can't be a New option.
func (s *Service) UseSyncer(y Syncer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.syncer = y
}

// WatchReminders implements Planner. Registration is synchronous: reminders that come due from
// the return on reach the watcher. The first watcher starts the scheduler (which at once
// consumes the reminders that came due while nobody watched) and the last one stops it, so the
// core does no background work while unwatched (docs/adr/0016-pending-count-and-background-lifetime.md).
func (s *Service) WatchReminders(ctx context.Context) <-chan DueReminder {
	ch := make(chan DueReminder, reminderBuffer)
	s.mu.Lock()
	s.reminderSubs[ch] = struct{}{}
	if s.stopReminders == nil {
		// A kick channel per run, so a stopping scheduler never takes its successor's kick.
		schedCtx, stop := context.WithCancel(context.Background())
		kick, done := make(chan struct{}, 1), make(chan struct{})
		s.stopReminders, s.reminderKick, s.remindersDone = stop, kick, done
		go func() {
			defer close(done)
			s.watchReminders(schedCtx, kick)
		}()
	}
	s.mu.Unlock()
	go func() {
		<-ctx.Done()
		s.mu.Lock()
		defer s.mu.Unlock()
		s.dropReminderWatcher(ch)
	}()
	return ch
}

// dropReminderWatcher closes and forgets a reminder watcher, and stops the scheduler when it
// was the last one. Must be called with mu held; safe to call twice.
func (s *Service) dropReminderWatcher(ch chan DueReminder) {
	if _, ok := s.reminderSubs[ch]; !ok {
		return
	}
	delete(s.reminderSubs, ch)
	close(ch)
	if len(s.reminderSubs) == 0 && s.stopReminders != nil {
		s.stopReminders()
		s.stopReminders, s.reminderKick, s.remindersDone = nil, nil, nil
	}
}

// watchReminders is the scheduler: until ctx is done it consumes the due reminders that fit
// the watchers, then sleeps until the next one comes due, at most reminderCheck (so sleep/wake
// and clock changes are noticed), or until apply kicks it. While due reminders are left over it
// sleeps reminderDrain instead, unkicked, so the watchers can make room.
func (s *Service) watchReminders(ctx context.Context, kick chan struct{}) {
	for {
		s.mu.Lock()
		if ctx.Err() != nil {
			s.mu.Unlock()
			return
		}
		wait, wake := s.reminderCheck, kick
		switch stored, left := s.fireDue(ctx); {
		case left:
			wait, wake = reminderDrain, nil
		case stored:
			if next, ok := s.nextReminder(); ok {
				wait = min(next.Sub(s.clock.Now()), wait)
			}
		}
		// The wait accounts for every change so far (including fireDue's own); later ones kick
		// again.
		select {
		case <-kick:
		default:
		}
		s.mu.Unlock()
		if !waitFor(ctx, wait, wake) {
			return
		}
	}
}

// fireDue consumes the active reminders whose time has come, in (At, task id) order and one
// unrecorded apply, and sends them to every watcher. It consumes only as many as every watcher
// has room for, so none is consumed without reaching them all, and drops the watchers with no
// room at all first (they fell behind). It reports whether the store succeeded (on failure the
// reminders are kept and retried at the next wake) and whether due reminders are left over for
// lack of room. Must be called with mu held.
func (s *Service) fireDue(ctx context.Context) (ok, left bool) {
	now := s.clock.Now()
	var due []DueReminder
	for id := range s.reminders {
		if at := s.reminderOf(id); !at.IsZero() && !at.After(now) {
			t := s.tasks[id]
			due = append(due, DueReminder{TaskID: id, Title: t.Title, Day: t.Day, At: at, Late: now.Sub(at) >= LateAfter})
		}
	}
	if len(due) == 0 {
		return true, false
	}
	room := len(due)
	for ch := range s.reminderSubs {
		if free := cap(ch) - len(ch); free == 0 {
			s.dropReminderWatcher(ch)
		} else {
			room = min(room, free)
		}
	}
	if len(s.reminderSubs) == 0 {
		// The last watcher was dropped: the scheduler is stopping and the reminders wait for
		// the next watcher.
		return true, false
	}
	slices.SortFunc(due, func(a, b DueReminder) int {
		return cmp.Or(a.At.Compare(b.At), cmp.Compare(a.TaskID, b.TaskID))
	})
	left = room < len(due)
	due = due[:room]
	st := step{
		remindersBefore: make(map[domain.ID]*domain.Reminder, len(due)),
		remindersAfter:  make(map[domain.ID]*domain.Reminder, len(due)),
	}
	for _, d := range due {
		r := s.reminders[d.TaskID]
		st.remindersBefore[d.TaskID] = &r
		st.remindersAfter[d.TaskID] = nil
	}
	if _, err := s.apply(ctx, ReminderClient, st, false); err != nil {
		return false, false
	}
	for _, d := range due {
		for ch := range s.reminderSubs {
			ch <- d // never blocks: each watcher has room for all of due, and mu is held
		}
	}
	return true, left
}

// nextReminder returns the earliest active reminder, if any. Must be called with mu held.
func (s *Service) nextReminder() (time.Time, bool) {
	var next time.Time
	for id := range s.reminders {
		if at := s.reminderOf(id); !at.IsZero() && (next.IsZero() || at.Before(next)) {
			next = at
		}
	}
	return next, !next.IsZero()
}

// reminderOf returns the active reminder of task id: its stored reminder while the task is live
// and unfinished, the zero time otherwise. Must be called with mu held.
func (s *Service) reminderOf(id domain.ID) time.Time {
	r, ok := s.reminders[id]
	if !ok {
		return time.Time{}
	}
	if t, live := s.tasks[id]; !live || t.Done() {
		return time.Time{}
	}
	return r.At
}

// kickReminders tells the scheduler that reminders or tasks changed, so it re-arms: a new
// earlier reminder, or one restored after its time, comes due without waiting for the cap. It
// never blocks; a kick already pending covers this one. Must be called with mu held.
func (s *Service) kickReminders() {
	if s.reminderKick == nil {
		return
	}
	select {
	case s.reminderKick <- struct{}{}:
	default:
	}
}
