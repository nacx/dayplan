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

package domain

import "time"

// ID identifies a task. IDs are opaque strings (UUIDv7, so they sort by creation time).
type ID string

// Priority of a task. The zero value means no priority.
type Priority int8

// Priorities, from lowest to highest.
const (
	PriorityNone Priority = iota
	PriorityLow
	PriorityMedium
	PriorityHigh
)

// Valid reports whether p is one of the defined priorities.
func (p Priority) Valid() bool { return p >= PriorityNone && p <= PriorityHigh }

// Phase is the status of a task. The zero value is PhaseTodo. Every phase except PhaseDone is
// open (unfinished).
type Phase int8

// Phases. New values are appended: the store keeps the integer.
const (
	PhaseTodo Phase = iota
	PhaseDoing
	PhaseDone
	PhaseWaitingFeedback // waiting for feedback
	PhaseWaitingReview   // waiting for review
	PhaseFollowUp        // needs follow-up
	PhaseBlocked         // blocked by something outside the app; open (not done)
)

// Valid reports whether p is one of the defined phases.
func (p Phase) Valid() bool { return p >= PhaseTodo && p <= PhaseBlocked }

// MaxTitleLen is the maximum length of a task title, in characters (Unicode code points).
const MaxTitleLen = 1000

// MaxNotesLen is the maximum length of a task's notes, in characters (Unicode code points).
const MaxNotesLen = 100_000

// MaxStatusNoteLen is the maximum length of a status note, in characters (Unicode code points).
const MaxStatusNoteLen = 200

// Task is a unit of work planned for a day. It is a plain value: consumers get copies and
// change tasks only through commands.
type Task struct {
	ID       ID
	ParentID ID // empty for top-level tasks
	// Day the task is planned for. Subtasks always carry their parent's day.
	Day Day
	// Rank orders tasks within (Day, ParentID) by plain string comparison. See Rank.
	Rank          string
	Title         string
	Notes         string
	Priority      Priority
	Phase         Phase
	PostponeCount int
	CreatedAt     time.Time
	UpdatedAt     time.Time
	// CompletedAt is set while the task is done; zero otherwise.
	CompletedAt time.Time
	// Collapsed hides the task's subtasks in views. A view preference: commands never change
	// it except SetCollapsed and NestTask (which expands the new parent); undo and redo keep it.
	Collapsed bool
	// CompletedWithParent is set on a subtask that its parent's completion completed, so
	// reopening the parent reopens exactly those. Any other phase change clears it.
	CompletedWithParent bool
	// SeriesID is the series the task is an occurrence of; "" for none. Kept after the series
	// stops (its row is gone, so the task reads as plain).
	SeriesID ID
	// StatusNote is a one-line note on the task's status (at most MaxStatusNoteLen characters,
	// trimmed, no line breaks); empty when there is none. An explicit status change clears it;
	// completing and reopening keep it.
	StatusNote string
	// ReopenPhase is the phase a reopen restores: the phase the task had when it was completed.
	// It is PhaseTodo (the zero value, "none recorded") whenever the task isn't done.
	ReopenPhase Phase
}

// Done reports whether the task is completed.
func (t Task) Done() bool { return t.Phase == PhaseDone }

// Pending reports whether t counts as pending work on today: a top-level task that isn't done,
// planned for today or an earlier day (carried over).
func (t Task) Pending(today Day) bool {
	return t.ParentID == "" && !t.Done() && !t.Day.After(today)
}

// ShownOn reports whether a top-level task belongs in the view of day when the local date is
// today: on today it is InRange(day, day), carry-over included; on any other day it is the day's
// own tasks plus the tasks completed that day, since nothing carries into another day (ADR 0043).
func (t Task) ShownOn(day, today Day) bool {
	if day == today {
		return t.InRange(day, day)
	}
	if t.Day == day {
		return true
	}
	return t.Done() && !t.CompletedAt.IsZero() && DayOf(t.CompletedAt) == day
}

// InRange reports whether the task belongs in a view of the days [from, to]: either it is
// planned within the range, or it is unfinished work from before the range, which carries
// over until it is completed, or it was completed within the range (so a carried-over task
// completed today is part of today's view). The completion day is taken in CompletedAt's
// location.
func (t Task) InRange(from, to Day) bool {
	if t.Done() && !t.CompletedAt.IsZero() {
		if c := DayOf(t.CompletedAt); !c.Before(from) && !c.After(to) {
			return true
		}
	}
	if t.Day.After(to) {
		return false
	}
	return !t.Day.Before(from) || !t.Done()
}

// Complete returns t marked done at the given instant, CompletedWithParent cleared (a parent's
// completion sets it afterwards). ReopenPhase records the phase it leaves (unless t is already
// done, which keeps the recorded one), so a reopen restores it; StatusNote is kept. Its Day and
// CreatedAt never change.
func (t Task) Complete(at time.Time) Task {
	if !t.Done() {
		t.ReopenPhase = t.Phase
	}
	t.Phase = PhaseDone
	t.CompletedAt = at
	t.CompletedWithParent = false
	t.UpdatedAt = at
	return t
}

// Start returns t marked in progress, updated at the given instant: WithPhase(PhaseDoing, at).
// It is an explicit status, so a done task is reopened as in progress (not restored) and the
// status note is cleared.
func (t Task) Start(at time.Time) Task {
	return t.WithPhase(PhaseDoing, at)
}

// Reopen returns t marked not done, updated at the given instant: its phase is ReopenPhase (the
// phase it had when completed; PhaseTodo when none was recorded), ReopenPhase is reset, there is
// no CompletedAt and CompletedWithParent is cleared. StatusNote is kept. Used by UncompleteTask
// and by the reopen cascades. Its Day and CreatedAt never change.
func (t Task) Reopen(at time.Time) Task {
	t.Phase = t.ReopenPhase
	t.ReopenPhase = PhaseTodo
	t.CompletedAt = time.Time{}
	t.CompletedWithParent = false
	t.UpdatedAt = at
	return t
}

// WithPhase returns t set to phase p (an explicit status) at the given instant. PhaseDone is
// Complete(at). Any other phase clears CompletedAt (reopening a done task without restoring),
// CompletedWithParent and StatusNote, and resets ReopenPhase. Day and CreatedAt never change.
// The caller rejects !p.Valid() and handles p == t.Phase (a no-op, which keeps the note).
func (t Task) WithPhase(p Phase, at time.Time) Task {
	if p == PhaseDone {
		return t.Complete(at)
	}
	t.Phase = p
	t.ReopenPhase = PhaseTodo
	t.StatusNote = ""
	t.CompletedAt = time.Time{}
	t.CompletedWithParent = false
	t.UpdatedAt = at
	return t
}

// WithStatusNote returns t with the status note set to note (already validated and trimmed),
// updated at the given instant. Nothing else changes.
func (t Task) WithStatusNote(note string, at time.Time) Task {
	t.StatusNote = note
	t.UpdatedAt = at
	return t
}

// WithPriority returns t with priority p, updated at the given instant. Nothing else changes.
func (t Task) WithPriority(p Priority, at time.Time) Task {
	t.Priority = p
	t.UpdatedAt = at
	return t
}

// MoveTo returns t placed at rank on day, updated at now. Creation and completion times and the
// phase never change (ADR 0015): a carried-over task adopted into a later day keeps its history.
func (t Task) MoveTo(day Day, rank string, now time.Time) Task {
	t.Day = day
	t.Rank = rank
	t.UpdatedAt = now
	return t
}

// NestUnder returns t as a subtask of parent at rank, updated at the given instant: it takes the
// parent's day, and CompletedWithParent is cleared. Creation and completion times and the phase
// never change. See docs/adr/0019-subtasks.md.
func (t Task) NestUnder(parent Task, rank string, at time.Time) Task {
	t.ParentID = parent.ID
	t.Day = parent.Day
	t.Rank = rank
	t.CompletedWithParent = false
	t.UpdatedAt = at
	return t
}

// Unnest returns t as a top-level task at rank, updated at the given instant, keeping its day;
// CompletedWithParent is cleared. Creation and completion times and the phase never change.
func (t Task) Unnest(rank string, at time.Time) Task {
	t.ParentID = ""
	t.Rank = rank
	t.CompletedWithParent = false
	t.UpdatedAt = at
	return t
}

// Occurrence returns the next occurrence from template t: new id, parent, day and rank; title,
// notes and priority copied, and the series for a top-level occurrence (a subtask copy, parent
// set, carries none: only top-level tasks repeat); phase todo, postpone count 0, created and
// updated at now, no completion. Used for the top-level occurrence and for each copied subtask.
func (t Task) Occurrence(id, parent ID, day Day, rank string, now time.Time) Task {
	series := t.SeriesID
	if parent != "" {
		series = ""
	}
	return Task{
		ID:        id,
		ParentID:  parent,
		Day:       day,
		Rank:      rank,
		Title:     t.Title,
		Notes:     t.Notes,
		Priority:  t.Priority,
		SeriesID:  series,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
