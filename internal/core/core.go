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

// Package core is the headless application: every rule, command and change notification of
// dayplan lives here, behind the Planner interface. It knows nothing about UIs, transports or
// databases; consumers reach it through an adapter and it reaches storage through Store.
// See docs/adr/0003-headless-core-and-seams.md.
package core

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/nacx/dayplan/internal/domain"
)

// ClientID identifies the consumer that issued a command. It scopes undo history and lets
// clients recognise their own changes when they come back as ChangeEvents.
type ClientID string

// Planner is the application API. Every consumer (through its adapter) uses only this.
//
// Every command validates its Client (1..64 characters) and returns an error wrapping ErrInvalid
// for bad input, ErrNotFound for an unknown or deleted task, ErrConflict for an ID that was
// already used, and ErrPrecondition for a valid command that doesn't fit the current state (such
// as a cycle of Blocks links). A failed command changes nothing.
type Planner interface {
	// Snapshot returns one page of the tasks in [q.From, q.To] (see domain.Task.InRange), in
	// (day, rank, id) order, and the revision it corresponds to.
	Snapshot(ctx context.Context, q SnapshotQuery) (Snapshot, error)
	// AddTask creates a task right after After when given (first of the day if that task is
	// carried over), otherwise at the end of its day's list; with Parent, a subtask of Parent
	// (see AddTask).
	AddTask(ctx context.Context, cmd AddTask) (Result, error)
	// UpdateTask changes the title and/or notes of a task.
	UpdateTask(ctx context.Context, cmd UpdateTask) (Result, error)
	// CompleteTask marks a task done now, keeping its day and creation time. Completing a done
	// task changes nothing: no undo step, and the revision stays the same. Completing the open
	// occurrence of an active series also creates the next occurrence (with copies of its
	// subtasks and of the links it is blocked by or depends on) in the same undo step; see
	// Service.generate.
	CompleteTask(ctx context.Context, cmd CompleteTask) (Result, error)
	// UncompleteTask marks a done task as not done. On a task that isn't done it changes
	// nothing.
	UncompleteTask(ctx context.Context, cmd UncompleteTask) (Result, error)
	// StartTask marks a task in progress, reopening it if it was done. Starting a task in
	// progress changes nothing and records no undo step.
	StartTask(ctx context.Context, cmd StartTask) (Result, error)
	// StopTask marks a task in progress as not started. On a task that isn't in progress it
	// changes nothing and records no undo step.
	StopTask(ctx context.Context, cmd StopTask) (Result, error)
	// SetPriority sets a task's priority. Setting the priority it already has is a no-op: it
	// records no undo step and returns the current revision. Consecutive priority changes to the
	// same task by the same client, with no other step, undo or redo in between, are one undo step.
	SetPriority(ctx context.Context, cmd SetPriority) (Result, error)
	// SetPhase sets the task's phase. PhaseDone completes the task as CompleteTask does (a series'
	// open occurrence generates the next one); any other phase never generates. Setting the phase
	// it already has is a no-op (no undo step, no event, unchanged revision). Errors: ErrInvalid
	// (client, undefined phase), ErrNotFound.
	SetPhase(ctx context.Context, cmd SetPhase) (Result, error)
	// SetStatusNote sets or clears the task's status note. Setting the note it already has is a
	// no-op (no undo step, unchanged revision). Errors: ErrInvalid, ErrNotFound.
	SetStatusNote(ctx context.Context, cmd SetStatusNote) (Result, error)
	// MoveTask places a task between two adjacent siblings under a parent on Day (see
	// MoveTask). Placing a task where it already is changes nothing: no undo step, and the
	// revision stays the same. Placing a task of an active series under a parent is
	// ErrPrecondition.
	MoveTask(ctx context.Context, cmd MoveTask) (Result, error)
	// DropTask places a task where a person dropped it in the view of cmd.Day (see DropTask): the
	// landing rule of that view picks the day, parent and neighbours, and the task moves as with
	// MoveTask, in one undo step. Dropping a task where it already is changes nothing: no undo
	// step, and the revision stays the same.
	DropTask(ctx context.Context, cmd DropTask) (Result, error)
	// NestTask makes a top-level task without subtasks the last subtask of another top-level
	// task that isn't done, on the parent's day, and expands a collapsed parent. One undo step.
	// A task of an active series is ErrPrecondition.
	NestTask(ctx context.Context, cmd NestTask) (Result, error)
	// UnnestTask makes a subtask top-level, directly after its former parent, on the same day.
	// One undo step.
	UnnestTask(ctx context.Context, cmd UnnestTask) (Result, error)
	// SetCollapsed shows or hides a task's subtasks in views. A view preference: it is stored
	// and published but records no undo step and doesn't end a move or edit session run.
	// Setting the current value changes nothing and returns the current revision.
	SetCollapsed(ctx context.Context, cmd SetCollapsed) (Result, error)
	// SetRecurrence makes a top-level task repeat by cmd.Rule, or changes the rule of the active
	// series it belongs to (anchored on the day of the series' open occurrence). The task's day
	// never changes. Setting the current rule changes nothing and records no undo step. A subtask,
	// or a done task outside an active series, is ErrPrecondition.
	SetRecurrence(ctx context.Context, cmd SetRecurrence) (Result, error)
	// StopRecurrence ends the active series of a task: its row is removed and its tasks keep
	// their SeriesID, reading as plain tasks. On a task without an active series it changes
	// nothing and records no undo step.
	StopRecurrence(ctx context.Context, cmd StopRecurrence) (Result, error)
	// DeleteTask removes a task and its subtasks (a soft delete, so it can be undone). Deleting
	// the open occurrence of an active series also creates the next occurrence, as CompleteTask
	// does. It returns the published event, whose Upserted carries that occurrence.
	DeleteTask(ctx context.Context, cmd DeleteTask) (ChangeEvent, error)
	// Undo reverts the most recent undoable command of client. With nothing to undo it returns
	// ChangeEvent{Revision: <current>} and publishes nothing. Reverting a step that no longer
	// fits the current state (a link cycle, a broken subtask tree, a task of an active series
	// made a subtask, a series brought back while one of its tasks is a subtask, or a series
	// whose open occurrence is deleted or a subtask) is ErrPrecondition and keeps the step.
	Undo(ctx context.Context, client ClientID) (ChangeEvent, error)
	// UndoAt reverts client's most recent undoable command like Undo, but only when that step
	// was committed at revision: the Revision returned by the command that recorded it, by the
	// latest command merged into it, or by the Redo that restored it. When client has no step, or
	// its newest step has another revision (a later command, or the step was dropped by a remote
	// change, ADR 0013 as amended by 0029), it returns ErrPrecondition and changes nothing. See
	// docs/adr/0041-android-editing-and-targeted-undo.md.
	UndoAt(ctx context.Context, client ClientID, revision uint64) (ChangeEvent, error)
	// Redo re-applies the most recently undone command of client. With nothing to redo it
	// returns ChangeEvent{Revision: <current>} and publishes nothing. It fails like Undo when the
	// step no longer fits.
	Redo(ctx context.Context, client ClientID) (ChangeEvent, error)
	// Subscribe streams every change made after the call. The first event is a baseline with
	// only the current revision: once it arrives, no later change can be missed, so a client
	// subscribes, then takes a Snapshot, then applies the events newer than the snapshot.
	// The channel is closed when ctx is done, or when the subscriber falls behind; it should
	// then reload with Snapshot.
	Subscribe(ctx context.Context) <-chan ChangeEvent
	// PendingCount returns the number of pending tasks on the clock's current day
	// (see domain.Task.Pending).
	PendingCount(ctx context.Context) (int, error)
	// WatchPendingCount streams the pending count: the current value first, then each new value
	// whenever it changes, after a change is applied or when the local day rolls over. A slow
	// reader is never dropped: it gets the latest value. The channel is closed when ctx is done.
	WatchPendingCount(ctx context.Context) <-chan int
	// WatchDay streams the view of day (see DayView), or of the local today when day is the zero
	// Day (following the local day rollover): the current one first, then the latest whenever a
	// commit or the local day rollover changes it (apart from Revision); the rollover rebuilds a
	// fixed day's view too, since today decides what carries over. A slow reader is never
	// dropped: it gets the latest view. The channel is closed when ctx is done.
	WatchDay(ctx context.Context, day domain.Day) <-chan DayView
	// WatchDays streams the views of n consecutive days from from (see DaysView), 1 ≤ n ≤
	// MaxDaysViewDays, with WatchDay's semantics: the current views first, then the latest
	// whenever a commit or the local day rollover changes any of them (apart from revisions), in
	// one value so a move between two of the days is never seen half applied. ErrInvalid for a
	// zero from, n out of range, or a last day after 9999-12-31. The channel is closed when ctx
	// is done.
	WatchDays(ctx context.Context, from domain.Day, n int) (<-chan DaysView, error)
	// WatchDayCounts streams the counts of n consecutive days from from (see DayCountsView), 1 ≤
	// n ≤ MaxDayCountsDays, with the same semantics and errors as WatchDays.
	WatchDayCounts(ctx context.Context, from domain.Day, n int) (<-chan DayCountsView, error)
	// WatchTask streams the view of task id (see TaskView) with WatchDay's semantics: the current
	// view first, then the latest whenever a commit changes it (apart from Revision). A slow reader
	// is never dropped: it gets the latest view. A task that doesn't exist or is deleted is the
	// Deleted view, from the first value on, and a revive (undo, sync merge) sends it again.
	// ErrInvalid for a malformed id. The channel is closed when ctx is done.
	WatchTask(ctx context.Context, id string) (<-chan TaskView, error)
	// LinkTasks links cmd.Dependent to cmd.Prereq with cmd.Kind, replacing any link between
	// the two. The same link again changes nothing: no undo step, and the revision stays the
	// same. A Blocks link that would create a cycle is ErrPrecondition.
	LinkTasks(ctx context.Context, cmd LinkTasks) (ChangeEvent, error)
	// UnlinkTasks removes the link between cmd.A and cmd.B, whatever its kind or direction.
	// Without a link it changes nothing and records no undo step.
	UnlinkTasks(ctx context.Context, cmd UnlinkTasks) (ChangeEvent, error)
	// SearchLinkCandidates returns at most q.Limit (clamped to MaxCandidates) live, top-level,
	// unfinished tasks other than q.For that it can be linked to: those whose title contains
	// q.Query (case-insensitive), closest to q.Near first, or, for an empty query, the tasks of
	// q.Near (carried-over ones included) in list order.
	SearchLinkCandidates(ctx context.Context, q CandidateQuery) ([]Candidate, error)
	// SearchTasks finds the live tasks and subtasks whose title or notes contain q.Query (trimmed,
	// case-insensitive), on every day and in every phase: open tasks first, nearest day to today
	// first (the later day on a tie; within a day in the day view's order), then done tasks, most
	// recently completed first. A blank query matches nothing. It returns one page and the total
	// number of matches. ErrInvalid for a query over maxQueryLen runes, a negative limit, or a page
	// token that doesn't parse or was issued for another query.
	SearchTasks(ctx context.Context, q SearchQuery) (SearchPage, error)
	// SetReminder sets (or replaces) the reminder of an unfinished task. Setting the instant it
	// already has is a no-op: no undo step, and the revision stays the same.
	SetReminder(ctx context.Context, cmd SetReminder) (Result, error)
	// ClearReminder removes a task's reminder, whatever the task's phase. A task without a stored
	// reminder changes nothing and records no undo step.
	ClearReminder(ctx context.Context, cmd ClearReminder) (Result, error)
	// WatchReminders streams due reminders. While at least one watcher exists the core
	// consumes every active reminder whose time has come (at most once) and sends it to every
	// watcher, only as many at a time as every watcher has room for (64 each), so none is
	// consumed unsent. The channel closes when ctx ends, or earlier when the watcher stays full
	// while reminders wait (it is dropped, and misses those delivered to others until it watches
	// again).
	WatchReminders(ctx context.Context) <-chan DueReminder
	// WatchNextReminder streams the instant of the earliest active reminder, the zero time when
	// there is none: the current value first, then each new value when it changes, because of a
	// local or a remote write or a consumption. A slow reader gets the latest value; the channel
	// is never closed for falling behind, only when ctx ends. An overdue reminder nobody consumed
	// yet (or a held one) keeps its instant, in the past.
	WatchNextReminder(ctx context.Context) <-chan time.Time
}

// Syncer is the device's sync client as the reminder scheduler sees it, for the late-reminder
// hold (docs/adr/0037-late-reminder-hold.md).
//
// Lock order: the core calls Paired and Attempt with its lock held, and the client's pass calls
// ApplyRemote, which takes that lock. Implementations take only a leaf lock, never held across a
// call into the core, and never wait on a pass.
type Syncer interface {
	// Paired reports whether the device has a sync pairing (joined to a worker, or the Mac hub).
	// A failed read reports false.
	Paired(ctx context.Context) bool
	// Attempt starts a sync attempt now and returns a channel that is closed once an attempt
	// that started after the call has finished, with any outcome (success, offline, worker
	// error, unauthorized). A cancelled attempt doesn't count, and stopping the client leaves
	// the channel open (the caller's HoldMax applies). It is closed at once, or as soon as it
	// becomes true, only when no attempt can ever follow: unpaired or unauthorized.
	Attempt(ctx context.Context) <-chan struct{}
}

// HoldMax is the longest a late reminder waits for a sync attempt before it is delivered.
const HoldMax = 10 * time.Second

// Option configures a Service.
type Option func(*Service)

// DefaultDayCheck is how often the day is re-checked while the pending count is watched, on
// top of the timer to the next local midnight (catches sleep/wake and wall-clock changes).
const DefaultDayCheck = 30 * time.Second

// WithDayCheck sets the day-check interval. A non-positive d is ignored and keeps
// DefaultDayCheck.
func WithDayCheck(d time.Duration) Option {
	return func(s *Service) {
		if d > 0 {
			s.dayCheck = d
		}
	}
}

// WithLogger sets the core's logger, used only for the reminder scheduler's debug lines (the
// late-reminder hold). A nil logger keeps the default, which discards.
func WithLogger(l *slog.Logger) Option {
	return func(s *Service) {
		if l != nil {
			s.log = l
		}
	}
}

// DefaultReminderCheck caps the scheduler's sleep, so sleep/wake and clock changes are noticed.
const DefaultReminderCheck = 30 * time.Second

// WithReminderCheck sets the scheduler's cap; non-positive values are ignored and keep
// DefaultReminderCheck.
func WithReminderCheck(d time.Duration) Option {
	return func(s *Service) {
		if d > 0 {
			s.reminderCheck = d
		}
	}
}

// Snapshot page sizes.
const (
	// DefaultPageSize is the page size used when a SnapshotQuery asks for none.
	DefaultPageSize = 500
	// MaxPageSize is the largest page size; larger requests are clamped to it.
	MaxPageSize = 1000
)

// SnapshotQuery selects a page of the tasks in [From, To] (see domain.Task.InRange).
type SnapshotQuery struct {
	From, To domain.Day
	// PageSize is the maximum number of tasks in the page: 0 means DefaultPageSize, and
	// values above MaxPageSize are clamped.
	PageSize int
	// PageToken is the opaque NextPageToken of a previous Snapshot; "" asks for the first page.
	PageToken string
}

// Snapshot is a consistent view of (a page of) the tasks at a revision.
type Snapshot struct {
	Tasks    []domain.Task
	Revision uint64
	// NextPageToken fetches the next page; "" on the last page.
	NextPageToken string
	// Related are the live tasks at the other end of a link of a task in Tasks that aren't in
	// Tasks (any day), each once.
	Related []domain.Task
	// Relations are the derived per-task state (links, blocked, active reminder) of every task in
	// Tasks and Related.
	Relations map[domain.ID]Relations
	// Series are the active series of every task in Tasks and Related, each once.
	Series []domain.Series
}

// Result is the outcome of a command on one task: the task after it and the revision after
// it (unchanged when the command changed nothing).
type Result struct {
	Task     domain.Task
	Revision uint64
	// Relations are the derived per-task state (links, blocked, active reminder) of Task.
	Relations Relations
	// Series are the active series of Task and of every task in Change.Upserted, plus every
	// series the command created or changed, each once (Change.Series with Task's added, so a
	// no-op still carries the series of its task).
	Series []domain.Series
	// Change is the event the command applied: Upserted holds Task plus every subtask or parent
	// the command changed with it, with their Relations. Zero on a no-op. It reuses ChangeEvent
	// so the changed tasks are never copied into a second shape.
	Change ChangeEvent
}

// AddTask is the command to create a task.
type AddTask struct {
	Client ClientID
	// ID is an optional client-chosen ID (a UUID); empty means one is generated. An ID that
	// isn't a UUID is ErrInvalid; one that was ever used, even by a deleted task, ErrConflict.
	// A live task's ID is checked before Parent, so a retried add that went through gets
	// ErrConflict while the task is live, whatever happened to its parent; once it is deleted
	// (e.g. with its parent) the parent and After checks come first (ErrPrecondition,
	// ErrNotFound).
	ID    domain.ID
	Title string
	// Day to plan the task for; the zero Day means today.
	Day domain.Day
	// After is an optional task to insert right after in Day's order; empty means at the end.
	// If its day is earlier than Day (carried over) the task goes first in Day, if later, last.
	// An unknown task is ErrNotFound.
	After domain.ID
	// Parent, when set, creates the task as a subtask of Parent, on its day: after After (which
	// must then be a subtask of Parent) or as its last subtask. Parent equal to ID or After is
	// ErrInvalid; a Parent that is unknown, deleted, a subtask or done, a Day that differs from
	// the parent's, or an After that isn't its subtask is ErrPrecondition. Empty: a top-level
	// task, and an After that is a subtask is ErrPrecondition. A collapsed parent stays
	// collapsed (only NestTask expands).
	Parent domain.ID
	// Priority is the new task's priority; the zero value is no priority. An undefined value is
	// ErrInvalid.
	Priority domain.Priority
}

// UpdateTask is the command to change the free-text fields of a task.
type UpdateTask struct {
	Client ClientID
	ID     domain.ID
	// Title is the new title (trimmed, must not be blank); nil leaves it unchanged.
	Title *string
	// Notes are the new notes (at most domain.MaxNotesLen characters); nil leaves them unchanged.
	Notes *string
	// Session, when non-empty, coalesces consecutive updates of the same task by the same
	// client with the same session into one undo step (a notes-editing session). At most 64
	// characters.
	Session string
}

// CompleteTask is the command to mark a task done.
type CompleteTask struct {
	Client ClientID
	ID     domain.ID
}

// UncompleteTask is the command to mark a done task as not done.
type UncompleteTask struct {
	Client ClientID
	ID     domain.ID
}

// StartTask is the command to mark a task in progress.
type StartTask struct {
	Client ClientID
	ID     domain.ID
}

// StopTask is the command to mark a task in progress as not started.
type StopTask struct {
	Client ClientID
	ID     domain.ID
}

// SetPriority is the command to set a task's priority.
type SetPriority struct {
	Client   ClientID
	ID       domain.ID
	Priority domain.Priority
}

// SetPhase is the command to set a task's phase (status) to any defined value, optionally with
// the note for that status.
type SetPhase struct {
	Client ClientID
	ID     domain.ID
	Phase  domain.Phase
	// Note, when set, becomes the task's status note after the phase change (trimmed; "" clears
	// it). Nil applies the default rule: a phase change clears the note; completing keeps it.
	Note *string
}

// SetStatusNote is the command to set or clear (empty Note) a task's status note without
// changing its status.
type SetStatusNote struct {
	Client ClientID
	ID     domain.ID
	Note   string
}

// DropTask is the command to place a task at a drop point of the view of Day (ADRs 0043, 0044):
// between the visible rows Above and Below (either empty at an end of the list), in the subtask
// list of Parent ("" is the top level), as the Mac's order.ts Drop; with no row and no Parent, at
// the end of Day (order.ts planAppend; a subtask leaves its parent). A task the view of Day shows
// lands with order.ts planMove; one it doesn't show (dragged from another day's view) with
// planCellDrop: an open task takes Day. Stateless checks are ErrInvalid: a zero Day, a
// non-canonical UUID, a row or Parent equal to ID, a row equal to Parent, or Above == Below (both
// set). Checks against stored state are ErrPrecondition: a completed task not in the view of Day,
// or appended to a day other than its own; a row or Parent unknown, deleted, not in that view or
// not in the drop's list (top-level rows at the top level, Parent's subtasks under Parent); Parent
// a subtask, done (unless ID is already its subtask) or ID's own subtask; ID with subtasks or in an
// active series going under a parent; equal neighbour ranks. An unknown or deleted ID is
// ErrNotFound.
type DropTask struct {
	Client ClientID
	ID     domain.ID
	// Day is the day of the view the drop happened in; it decides carry-over and the day an
	// open task adopts. Required.
	Day    domain.Day
	Above  domain.ID
	Below  domain.ID
	Parent domain.ID
}

// MoveTask is the command to place a task at a position among its siblings under a parent on
// a day.
type MoveTask struct {
	Client ClientID
	ID     domain.ID
	// Day is the target day; the zero Day means the task's current day, or the parent's day when
	// the task goes under a parent (any other Day is then ErrPrecondition).
	Day domain.Day
	// The moved task is placed right after After (empty: it becomes first) and right before
	// Before (empty: it becomes last), siblings under the target parent. Stateless checks are
	// ErrInvalid: a non-canonical UUID, a neighbour or Parent equal to ID, a neighbour equal to
	// Parent, or After == Before (both set). Checks against stored state are ErrPrecondition: a
	// neighbour that is unknown, deleted, not a sibling under the target parent or not on Day,
	// neighbours that are not adjacent ignoring ID, equal neighbour ranks, or a new parent that
	// is unknown, deleted, a subtask or done, ID having subtasks or belonging to an active series
	// while going under a parent.
	// Reordering a subtask among its siblings (the parent unchanged) is allowed under a done
	// parent.
	After  domain.ID
	Before domain.ID
	// Session, when non-empty, coalesces consecutive moves of the same task by the same client
	// with the same session into one undo step (a keyboard run). At most 64 characters.
	Session string
	// Parent is the target parent: nil keeps the task's current parent (the neighbours are its
	// current siblings); a pointer to "" moves it to the top level; a pointer to an ID places it
	// under that parent. See docs/adr/0019-subtasks.md.
	Parent *domain.ID
}

// NestTask is the command to make a top-level task the last subtask of another.
type NestTask struct {
	Client ClientID
	// ID is the task to nest: a top-level task without subtasks, not in an active series.
	ID domain.ID
	// Parent is the new parent: a live top-level task that isn't done, other than ID.
	Parent domain.ID
}

// UnnestTask is the command to make a subtask top-level, right after its former parent.
type UnnestTask struct {
	Client ClientID
	ID     domain.ID
}

// SetCollapsed is the command to show or hide a task's subtasks in views (a view preference,
// with no undo step).
type SetCollapsed struct {
	Client    ClientID
	ID        domain.ID
	Collapsed bool
}

// SetRecurrence is the command to make a task repeat, or to change the rule of its series.
type SetRecurrence struct {
	Client ClientID
	ID     domain.ID
	// Rule is the cadence to set; a rule that isn't domain.Rule.Valid is ErrInvalid.
	Rule domain.Rule
	// SeriesID is an optional client-chosen ID (a UUID) for a series this call creates, as
	// AddTask.ID; empty means one is generated. One that was ever used, by a series row or any
	// task's SeriesID, is ErrConflict. Ignored when the task's series is already active.
	SeriesID domain.ID
}

// StopRecurrence is the command to end the series a task belongs to.
type StopRecurrence struct {
	Client ClientID
	ID     domain.ID
}

// DeleteTask is the command to remove a task.
type DeleteTask struct {
	Client ClientID
	ID     domain.ID
}

// LinkTasks is the command to link a task to another task it waits on.
type LinkTasks struct {
	Client ClientID
	// Dependent is the task that is blocked by, or depends on, Prereq.
	Dependent domain.ID
	// Prereq is the task Dependent waits on. It must differ from Dependent.
	Prereq domain.ID
	// Kind is the kind of link: domain.LinkBlocks or domain.LinkDependsOn.
	Kind domain.LinkKind
}

// UnlinkTasks is the command to remove the link between two tasks, whatever its kind or
// direction.
type UnlinkTasks struct {
	Client ClientID
	A, B   domain.ID
}

// SetReminder is the command to set (or replace) the reminder of an unfinished task.
type SetReminder struct {
	Client ClientID
	ID     domain.ID
	// At is when to remind, truncated to the minute; it must be later than the current minute.
	At time.Time
}

// ClearReminder is the command to remove a task's reminder; a no-op if it has none.
type ClearReminder struct {
	Client ClientID
	ID     domain.ID
}

// DueReminder is a reminder the core consumed because its time came.
type DueReminder struct {
	TaskID domain.ID
	Title  string
	// Day is the task's own day (the UI applies carry-over).
	Day domain.Day
	At  time.Time
	// Late reports it was delivered LateAfter or more after At (missed while quit, asleep, or
	// restored).
	Late bool
}

// LateAfter is how far past its time a reminder counts as late.
const LateAfter = time.Minute

// ReminderClient is the origin of the changes the scheduler makes when it consumes reminders.
const ReminderClient ClientID = "dayplan.reminders"

// DefaultSearchPage is SearchTasks' page size when SearchQuery.Limit is 0; MaxSearchPage is the
// largest page it returns (larger limits are clamped, never rejected).
const (
	DefaultSearchPage = 50
	MaxSearchPage     = 200
)

// ExcerptRunes is the longest SearchHit.Excerpt, in runes ("…" marks included), unless the match
// itself needs more.
const ExcerptRunes = 120

// SearchQuery asks SearchTasks for one page of matches.
type SearchQuery struct {
	// Query is matched case-insensitively against title and notes after trimming; "" matches
	// nothing.
	Query string
	// Limit is the page size: 0 means DefaultSearchPage, more than MaxSearchPage is clamped, and a
	// negative Limit is ErrInvalid.
	Limit int
	// PageToken is the NextPageToken of the previous page of the same query, "" for the first.
	PageToken string
}

// SearchHit is one task SearchTasks found.
type SearchHit struct {
	// Task is the task with its notes cleared (they can be large; WatchTask reads them).
	Task domain.Task
	// Relations are the task's own links and blocked state.
	Relations Relations
	// ParentTitle is the title of a subtask's parent, "" for a top-level task.
	ParentTitle string
	// Excerpt is one line of the notes around the first match when the title doesn't match, else
	// "": each line break or tab replaced by one space (one for one, so the match stays intact),
	// up to 30 runes of context before the match, at most ExcerptRunes runes (or the match plus 60
	// when longer, so it always holds the whole match), "…" where cut.
	Excerpt string
}

// SearchPage is one page of SearchTasks.
type SearchPage struct {
	Hits []SearchHit
	// Total is the number of matches over every page, counted for this page.
	Total int
	// NextPageToken reads the next page; "" on the last one.
	NextPageToken string
}

// MaxCandidates is the largest number of candidates SearchLinkCandidates returns.
const MaxCandidates = 20

// CandidateQuery asks which tasks For can be linked to.
type CandidateQuery struct {
	For domain.ID
	// Query is a title fragment, matched case-insensitively after trimming; "" lists the tasks
	// of Near (carried-over ones included).
	Query string
	// Near is the viewed day: an empty Query lists it, and matches sort by distance to it.
	Near domain.Day
	// Limit is the maximum number of candidates: 0 or more than MaxCandidates means
	// MaxCandidates (clamped, never rejected); a negative Limit is ErrInvalid.
	Limit int
}

// Candidate is a task that CandidateQuery.For may be linked to.
type Candidate struct {
	Task domain.Task
	// Relations are the candidate's own links and blocked state.
	Relations Relations
	// Cycle reports whether linking For as blocked by Task would create a cycle, as if any
	// existing link between the two were replaced first.
	Cycle bool
}

// LinkRef is one live link as seen from a task.
type LinkRef struct {
	// Other is the task at the other end.
	Other domain.ID
	// Role is how the link reads from the task.
	Role domain.LinkRole
}

// Relations are a task's derived per-task state (links, blocked, active reminder): its live
// links (both ends live), whether it is blocked, and its active reminder. They are derived on
// read, never stored.
type Relations struct {
	// Links are sorted by Role, then Other.
	Links []LinkRef
	// Blocked is set when the task's phase is Blocked or any task that blocks it is unfinished.
	Blocked bool
	// Reminder is the task's active reminder: zero when it has none or the task is done.
	Reminder time.Time
}

// ChangeEvent describes one applied command.
type ChangeEvent struct {
	Revision uint64
	Origin   ClientID
	Upserted []domain.Task
	Removed  []domain.ID
	// Relations are the derived per-task state (links, blocked, active reminder) of every task in
	// Upserted.
	Relations map[domain.ID]Relations
	// Series are the active series of every task in Upserted, plus every series the change
	// created or changed, each once, as copies.
	Series []domain.Series
	// RemovedSeries are the series the change stopped.
	RemovedSeries []domain.ID
}

// Store persists tasks. The core keeps the whole task graph in memory, so the store's data is
// only read once, at startup, and written through on every command
// (docs/adr/0009-in-memory-graph-write-through.md). The store also records every write as field
// group writes in an outbox, read and acknowledged at runtime by sync
// (docs/adr/0029-sync-model.md, docs/adr/0032-sync-store-records.md).
//
// Apply assumes one serialised writer: Service.apply calls it under Service.mu.
type Store interface {
	// Load returns every live task.
	Load(ctx context.Context) ([]domain.Task, error)
	// LoadLinks returns every stored link, whatever the state of its tasks (links of deleted
	// tasks are kept, so undoing the delete restores them). Unlinked pairs (tombstones) are
	// skipped.
	LoadLinks(ctx context.Context) ([]domain.Link, error)
	// LoadReminders returns every stored reminder, including those of deleted tasks. Consumed
	// and cleared reminders (tombstones) are skipped.
	LoadReminders(ctx context.Context) ([]domain.Reminder, error)
	// LoadSeries returns every stored series. Stopped series (tombstones) are skipped.
	LoadSeries(ctx context.Context) ([]domain.Series, error)
	// LoadDeleted returns the creation time of every soft-deleted task, by ID, so the core can
	// bring a generated occurrence back under its derived ID (docs/adr/0029-sync-model.md).
	LoadDeleted(ctx context.Context) (map[domain.ID]time.Time, error)
	// Apply persists a mutation atomically, with the group writes it makes (stamps and
	// outbox entries for every field group whose value changed), and returns the stamp it
	// recorded for each of those groups (empty when nothing changed).
	Apply(ctx context.Context, m Mutation) (Stamps, error)
	// LoadStamps returns the stored stamp of group g of every entity of kind e that has one, by
	// entity ID (domain.PairID for links).
	LoadStamps(ctx context.Context, e domain.Entity, g domain.Group) (map[string]domain.Stamp, error)
	// Merge merges other replicas' group writes (docs/adr/0029-sync-model.md,
	// docs/adr/0033-remote-merge-and-effective-state.md), validated by the caller,
	// last-writer-wins per register, in one transaction: nothing changes on error. It never
	// writes the outbox, and it advances the clock past every received stamp (capped at the
	// wall clock plus domain.MaxSkew).
	Merge(ctx context.Context, ws []GroupWrite) (Merged, error)
	// Outbox returns up to limit (> 0) pending group writes in increasing Seq order. Reading
	// doesn't remove them. A limit <= 0 is an error wrapping ErrInvalid.
	Outbox(ctx context.Context, limit int) ([]GroupWrite, error)
	// AckOutbox removes the pending group writes with Seq <= upTo. A write that replaced one of
	// them after it was read has a higher Seq and stays.
	AckOutbox(ctx context.Context, upTo uint64) error
}

// GroupWrite is one field group's latest local write, pending in the outbox (ADR 0029, 0032).
// The outbox keeps one pending write per (Entity, ID, Group): a newer write replaces it with a
// higher Seq.
type GroupWrite struct {
	// Seq orders pending writes; it increases with every write and is never reused.
	Seq    uint64
	Entity domain.Entity
	// ID is the task or series ID, the task ID for a reminder, or domain.PairID for a link.
	ID    string
	Group domain.Group
	// Value is the group's value as a JSON object of schema Version (domain.TaskGroupsV1 and
	// siblings).
	Value   []byte
	Version int
	// Stamp is the write's stamp; Stamp.Replica is the writing replica.
	Stamp domain.Stamp
}

// GroupKey names one register: a field group of one synced entity.
type GroupKey struct {
	Entity domain.Entity
	// ID is the task or series ID, the task ID for a reminder, or domain.PairID for a link.
	ID    string
	Group domain.Group
}

// Stamps are the stamps a write recorded, by register.
type Stamps map[GroupKey]domain.Stamp

// Merged is what a Store.Merge changed.
type Merged struct {
	// Mutation holds the current stored value of every materialised entity whose rows changed:
	// live tasks in Upsert, deleted tasks in Remove (DeletedTasks gives their values), and
	// links, reminders and series in their Upsert lists, or their Remove lists when no longer
	// present.
	Mutation     Mutation
	DeletedTasks map[domain.ID]domain.Task
	// Stamps holds the new stamp of every changed register, plus the position stamp of every
	// task and the link stamp of every link in Mutation.
	Stamps Stamps
	// Changed lists every entity with a changed register, materialised or held.
	Changed []EntityRef
	// Received, Won, Ignored and Held count the batch's writes: won (newer, applied or held),
	// ignored (not newer than the stored register), held (kept in sync_held).
	Received, Won, Ignored, Held int
}

// Mutation is a set of changes that must be persisted atomically.
type Mutation struct {
	// Insert creates tasks that must not exist yet, live or soft-deleted. The store rejects a
	// conflict with an error wrapping ErrConflict, and applies nothing of the mutation.
	Insert []domain.Task
	Upsert []domain.Task
	Remove []domain.ID
	// LinkUpsert stores links, each replacing any link on the same domain.Pair.
	LinkUpsert []domain.Link
	// LinkRemove unlinks each pair, leaving a tombstone; an absent link is not an error.
	// Removes are applied before upserts.
	LinkRemove []domain.Pair
	// ReminderUpsert stores reminders, each replacing the task's reminder.
	ReminderUpsert []domain.Reminder
	// ReminderRemove consumes or clears the reminder of each task, leaving a tombstone; an
	// absent reminder is not an error. Removes are applied before upserts.
	ReminderRemove []domain.ID
	// SeriesUpsert stores series, each replacing the row with the same ID.
	SeriesUpsert []domain.Series
	// SeriesRemove stops the series with each ID, leaving a tombstone; an absent row is not an
	// error.
	SeriesRemove []domain.ID
}

// Clock tells the current time. Injected so day rules can be tested.
type Clock interface {
	Now() time.Time
}

// SystemClock is the Clock backed by the system time, in the local time zone.
type SystemClock struct{}

// Now returns the current local time.
func (SystemClock) Now() time.Time { return time.Now() }

var (
	// ErrInvalid is returned (wrapped) when a command or query has invalid arguments.
	ErrInvalid = errors.New("invalid argument")
	// ErrNotFound is returned (wrapped) when a command names an unknown or deleted task.
	ErrNotFound = errors.New("not found")
	// ErrConflict is returned (wrapped) when a client-chosen task ID was already used, live or
	// soft-deleted. Store.Apply returns it for a conflicting Mutation.Insert.
	ErrConflict = errors.New("already exists")
	// ErrPrecondition is returned (wrapped) when a command is valid but doesn't apply to the
	// current state, such as neighbours that are no longer adjacent or a link that would create a
	// cycle.
	ErrPrecondition = errors.New("failed precondition")
)
