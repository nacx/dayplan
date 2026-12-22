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
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/nacx/dayplan/internal/domain"
)

// subscriberBuffer is how many events a subscriber may lag behind before it is dropped.
const subscriberBuffer = 256

// maxClientLen is the maximum length of a ClientID, in characters.
const maxClientLen = 64

// maxQueryLen is the maximum length of a candidate search query, in characters.
const maxQueryLen = 1000

// maxSessionLen is the maximum length of an UpdateTask.Session or MoveTask.Session, in characters.
const maxSessionLen = 64

// Service is the Planner implementation: an in-memory task graph, written through to a Store
// by a single writer (commands are serialised by mu).
type Service struct {
	store Store
	clock Clock
	newID func() domain.ID

	mu       sync.Mutex
	tasks    map[domain.ID]domain.Task
	subtasks map[domain.ID]map[domain.ID]struct{} // live subtask IDs per parent; see put in tree.go
	// deleted holds the creation time of every soft-deleted task, so generate can bring a
	// generated occurrence back under its derived ID (docs/adr/0029-sync-model.md); put and remove
	// keep it in step with tasks.
	deleted  map[domain.ID]time.Time
	links    linkGraph   // every stored link; see links.go
	series   seriesIndex // every stored series; see series.go
	revision uint64
	subs     map[chan ChangeEvent]struct{}
	history  histories
	// reminders holds every stored reminder by task, including those of deleted tasks (undoing
	// the delete restores them); see reminders.go.
	reminders map[domain.ID]domain.Reminder

	// Pending count watchers (see pending.go). pending and pendingDay are the last count sent
	// and the day it was counted for; they are only kept up to date while someone watches.
	pendingSubs map[chan int]struct{}
	pending     int
	pendingDay  domain.Day
	// View-stream watchers (see watch.go): day views, period views and period counts.
	viewSubs map[viewWatcher]struct{}
	// watchedDay is the day the day watcher last saw; kept while it runs.
	watchedDay domain.Day
	// dayCheck caps the wait between day checks while the pending count or a day view is watched.
	dayCheck time.Duration
	// stopDay stops the day watcher and dayDone is closed when it has returned; both are nil
	// while nobody watches.
	stopDay context.CancelFunc
	// dayDone exists so tests can see that the day watcher has stopped.
	dayDone chan struct{}

	// Reminder watchers and the scheduler (see reminders.go). reminderKick (buffer 1, one per
	// scheduler run) wakes the scheduler when reminders or tasks change. stopReminders stops the
	// scheduler and remindersDone is closed when it has returned; all three are nil while nobody
	// watches.
	reminderSubs  map[chan DueReminder]struct{}
	reminderKick  chan struct{}
	stopReminders context.CancelFunc
	// remindersDone exists so tests can see that the scheduler has stopped.
	remindersDone chan struct{}
	// reminderCheck caps the reminder scheduler's sleep (see reminders.go).
	reminderCheck time.Duration
	// syncer is the sync client the late-reminder hold asks (UseSyncer); nil: no hold. held
	// holds the late reminders waiting for one of its attempts, by task, while the scheduler runs.
	syncer Syncer
	held   map[domain.ID]heldReminder

	// Next-reminder watchers (next.go): next is the value they last got, the zero time for none.
	nextSubs map[chan time.Time]struct{}
	next     time.Time
	// log carries the reminder scheduler's debug lines (WithLogger); discards by default.
	log *slog.Logger

	// eff holds what the graph needs to keep the effective state (effective.go).
	eff effective
}

var _ Planner = (*Service)(nil)

// New loads every task, link, reminder and series from the store and returns a ready Service,
// configured by opts.
func New(ctx context.Context, store Store, clock Clock, opts ...Option) (*Service, error) {
	loaded, err := store.Load(ctx)
	if err != nil {
		return nil, fmt.Errorf("load tasks: %w", err)
	}
	links, err := store.LoadLinks(ctx)
	if err != nil {
		return nil, fmt.Errorf("load links: %w", err)
	}
	reminders, err := store.LoadReminders(ctx)
	if err != nil {
		return nil, fmt.Errorf("load reminders: %w", err)
	}
	series, err := store.LoadSeries(ctx)
	if err != nil {
		return nil, fmt.Errorf("load series: %w", err)
	}
	deleted, err := store.LoadDeleted(ctx)
	if err != nil {
		return nil, fmt.Errorf("load deleted tasks: %w", err)
	}
	if deleted == nil {
		deleted = make(map[domain.ID]time.Time)
	}
	eff, err := loadEffective(ctx, store)
	if err != nil {
		return nil, err
	}
	s := &Service{
		store:    store,
		clock:    clock,
		newID:    func() domain.ID { return domain.ID(uuid.Must(uuid.NewV7()).String()) },
		tasks:    make(map[domain.ID]domain.Task, len(loaded)),
		subtasks: make(map[domain.ID]map[domain.ID]struct{}),
		deleted:  deleted,
		links:    newLinkGraph(links),
		series:   newSeriesIndex(series, loaded),
		subs:     make(map[chan ChangeEvent]struct{}),

		reminders: make(map[domain.ID]domain.Reminder, len(reminders)),

		pendingSubs: make(map[chan int]struct{}),
		viewSubs:    make(map[viewWatcher]struct{}),
		dayCheck:    DefaultDayCheck,

		reminderSubs:  make(map[chan DueReminder]struct{}),
		reminderCheck: DefaultReminderCheck,
		held:          make(map[domain.ID]heldReminder),
		nextSubs:      make(map[chan time.Time]struct{}),
		log:           slog.New(slog.DiscardHandler),

		eff: eff,
	}
	for _, opt := range opts {
		opt(s)
	}
	for _, t := range loaded {
		s.put(t)
	}
	for _, r := range reminders {
		s.reminders[r.Task] = r
	}
	s.normalize()
	return s, nil
}

// Snapshot implements Planner. Pages are a keyset over (day, rank, id); see page.go.
func (s *Service) Snapshot(_ context.Context, q SnapshotQuery) (Snapshot, error) {
	from, to := q.From, q.To
	if from.IsZero() || to.IsZero() || to.Before(from) {
		return Snapshot{}, fmt.Errorf("%w: range %s..%s", ErrInvalid, from, to)
	}
	var start *cursor
	if q.PageToken != "" {
		c, err := decodeCursor(q.PageToken, from, to)
		if err != nil {
			return Snapshot{}, err
		}
		start = &c
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var tasks []domain.Task
	for _, t := range s.tasks {
		if t.InRange(from, to) && (start == nil || start.after(t)) {
			tasks = append(tasks, t)
		}
	}
	sortTasks(tasks)
	out := Snapshot{Revision: s.revision}
	out.Tasks, out.NextPageToken = page(tasks, pageSize(q.PageSize), from, to)
	out.Relations = make(map[domain.ID]Relations, len(out.Tasks))
	for _, t := range out.Tasks {
		out.Relations[t.ID] = s.relations(t.ID)
	}
	// Related: the other ends of the page's links that aren't in the page, each once.
	for _, t := range out.Tasks {
		for _, ref := range out.Relations[t.ID].Links {
			if _, seen := out.Relations[ref.Other]; seen {
				continue
			}
			out.Related = append(out.Related, s.tasks[ref.Other])
			out.Relations[ref.Other] = s.relations(ref.Other)
		}
	}
	sortTasks(out.Related)
	out.Series = s.seriesOf(slices.Concat(out.Tasks, out.Related))
	return out, nil
}

// AddTask implements Planner.
func (s *Service) AddTask(ctx context.Context, cmd AddTask) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	title, err := validTitle(cmd.Title)
	if err != nil {
		return Result{}, err
	}
	if cmd.ID != "" {
		if _, err := uuid.Parse(string(cmd.ID)); err != nil {
			return Result{}, fmt.Errorf("%w: task id %q is not a UUID", ErrInvalid, cmd.ID)
		}
	}
	if !cmd.Priority.Valid() {
		return Result{}, fmt.Errorf("%w: unknown priority %d", ErrInvalid, cmd.Priority)
	}
	if cmd.Parent != "" {
		if !canonicalUUID(cmd.Parent) {
			return Result{}, fmt.Errorf("%w: parent id %q is not a canonical UUID", ErrInvalid, cmd.Parent)
		}
		if cmd.After == cmd.Parent {
			return Result{}, fmt.Errorf("%w: task %q can't be both the parent and the previous task", ErrInvalid, cmd.Parent)
		}
		if cmd.ID == cmd.Parent {
			return Result{}, fmt.Errorf("%w: task %q can't be its own parent", ErrInvalid, cmd.ID)
		}
	}
	now := s.clock.Now()
	day := cmd.Day
	if day.IsZero() {
		day = domain.DayOf(now)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	// A retry of an add that went through is ALREADY_EXISTS while the task is live, whatever
	// happened to its parent since, so a live ID's conflict comes before the parent checks. A
	// deleted task's ID is only caught by the store's insert, after them.
	id := cmd.ID
	if id != "" {
		if _, ok := s.tasks[id]; ok {
			return Result{}, fmt.Errorf("%w: task %q", ErrConflict, id)
		}
	}
	if cmd.Parent != "" {
		p, err := s.checkParent(cmd.ID, cmd.Parent)
		if err != nil {
			return Result{}, err
		}
		if !cmd.Day.IsZero() && cmd.Day != p.Day {
			return Result{}, fmt.Errorf("%w: day %s is not the day of parent %q", ErrPrecondition, cmd.Day, p.ID)
		}
		day = p.Day
	}
	rank, err := s.newRank(day, cmd.Parent, cmd.After)
	if err != nil {
		return Result{}, fmt.Errorf("rank new task: %w", err)
	}
	if id == "" {
		id = s.newID()
	}
	t := domain.Task{
		ID:        id,
		ParentID:  cmd.Parent,
		Day:       day,
		Rank:      rank,
		Title:     title,
		Priority:  cmd.Priority,
		CreatedAt: now,
		UpdatedAt: now,
	}
	// apply inserts it (see there): the store also rejects an ID used by a deleted task, which
	// the in-memory check above can't see.
	ev, err := s.apply(ctx, cmd.Client, change(id, nil, &t), true)
	if err != nil {
		return Result{}, fmt.Errorf("persist task: %w", err)
	}
	return s.applied(t, ev), nil
}

// UpdateTask implements Planner.
func (s *Service) UpdateTask(ctx context.Context, cmd UpdateTask) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	if cmd.Title == nil && cmd.Notes == nil {
		return Result{}, fmt.Errorf("%w: nothing to update", ErrInvalid)
	}
	var title string
	if cmd.Title != nil {
		var err error
		if title, err = validTitle(*cmd.Title); err != nil {
			return Result{}, err
		}
	}
	if cmd.Notes != nil && !domain.ValidNotes(*cmd.Notes) {
		return Result{}, fmt.Errorf("%w: notes must have at most %d characters", ErrInvalid, domain.MaxNotesLen)
	}
	if utf8.RuneCountInString(cmd.Session) > maxSessionLen {
		return Result{}, fmt.Errorf("%w: session must have at most %d characters", ErrInvalid, maxSessionLen)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	t := old
	if cmd.Title != nil {
		t.Title = title
	}
	if cmd.Notes != nil {
		t.Notes = *cmd.Notes
	}
	t.UpdatedAt = s.clock.Now()
	st := change(t.ID, &old, &t)
	st.session = cmd.Session
	st.kind = stepUpdate
	ev, err := s.apply(ctx, cmd.Client, st, true)
	if err != nil {
		return Result{}, fmt.Errorf("persist task: %w", err)
	}
	return s.applied(t, ev), nil
}

// CompleteTask implements Planner. Completing the open occurrence of an active series generates
// the next one in the same step (generate).
func (s *Service) CompleteTask(ctx context.Context, cmd CompleteTask) (Result, error) {
	return s.complete(ctx, cmd.Client, cmd.ID, nil)
}

// complete is the one completion rule, shared by CompleteTask and SetPhase(Done): the task is
// completed as one undo step, and the next occurrence of its series is generated in that step.
// Completing a done task changes nothing and returns the current revision, unless note differs
// from its status note: then only the note changes, as one undo step. note is the status note to
// set with the completion (already validated and trimmed); nil keeps the task's.
func (s *Service) complete(ctx context.Context, client ClientID, id domain.ID, note *string) (Result, error) {
	if err := validClient(client); err != nil {
		return Result{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(id)
	if err != nil {
		return Result{}, err
	}
	if old.Done() && (note == nil || *note == old.StatusNote) {
		return s.result(old, s.revision), nil
	}
	now := s.clock.Now()
	var t domain.Task
	var st step
	if old.Done() {
		// Already done: only the note changes, and the series already generated its next occurrence.
		t = old.WithStatusNote(*note, now)
		st = change(t.ID, &old, &t)
	} else {
		t = old.Complete(now)
		if note != nil {
			t = t.WithStatusNote(*note, now)
		}
		if st, err = s.generate(change(t.ID, &old, &t), old, now); err != nil {
			return Result{}, err
		}
	}
	ev, err := s.apply(ctx, client, st, true)
	if err != nil {
		return Result{}, fmt.Errorf("persist task: %w", err)
	}
	return s.applied(t, ev), nil
}

// UncompleteTask implements Planner.
func (s *Service) UncompleteTask(ctx context.Context, cmd UncompleteTask) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	if !old.Done() {
		return s.result(old, s.revision), nil
	}
	t := old.Reopen(s.clock.Now())
	ev, err := s.apply(ctx, cmd.Client, change(t.ID, &old, &t), true)
	if err != nil {
		return Result{}, fmt.Errorf("persist task: %w", err)
	}
	return s.applied(t, ev), nil
}

// StartTask implements Planner.
func (s *Service) StartTask(ctx context.Context, cmd StartTask) (Result, error) {
	return s.setPhase(ctx, cmd.Client, cmd.ID, func(t domain.Task) bool { return t.Phase != domain.PhaseDoing },
		domain.Task.Start)
}

// StopTask implements Planner.
func (s *Service) StopTask(ctx context.Context, cmd StopTask) (Result, error) {
	// An explicit status (to do), not a reopen: Reopen would restore a recorded phase and keep the note.
	return s.setPhase(ctx, cmd.Client, cmd.ID, func(t domain.Task) bool { return t.Phase == domain.PhaseDoing },
		func(t domain.Task, at time.Time) domain.Task { return t.WithPhase(domain.PhaseTodo, at) })
}

// SetPriority implements Planner.
func (s *Service) SetPriority(ctx context.Context, cmd SetPriority) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	if !cmd.Priority.Valid() {
		return Result{}, fmt.Errorf("%w: unknown priority %d", ErrInvalid, cmd.Priority)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	if old.Priority == cmd.Priority {
		return s.result(old, s.revision), nil
	}
	t := old.WithPriority(cmd.Priority, s.clock.Now())
	st := change(t.ID, &old, &t)
	st.kind = stepPriority
	ev, err := s.apply(ctx, cmd.Client, st, true)
	if err != nil {
		return Result{}, fmt.Errorf("persist task: %w", err)
	}
	return s.applied(t, ev), nil
}

// SetPhase implements Planner.
func (s *Service) SetPhase(ctx context.Context, cmd SetPhase) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	if !cmd.Phase.Valid() {
		return Result{}, fmt.Errorf("%w: unknown phase %d", ErrInvalid, cmd.Phase)
	}
	var note *string
	if cmd.Note != nil {
		n, err := validStatusNote(*cmd.Note)
		if err != nil {
			return Result{}, err
		}
		note = &n
	}
	if cmd.Phase == domain.PhaseDone {
		// Completion is one rule: the next occurrence of a series is generated here too.
		return s.complete(ctx, cmd.Client, cmd.ID, note)
	}
	// The phase and its note change as one undo step; setting the phase and note the task
	// already has is a no-op (an unchanged phase keeps the note).
	return s.setPhase(ctx, cmd.Client, cmd.ID,
		func(t domain.Task) bool { return t.Phase != cmd.Phase || (note != nil && *note != t.StatusNote) },
		func(t domain.Task, at time.Time) domain.Task {
			if t.Phase != cmd.Phase {
				t = t.WithPhase(cmd.Phase, at)
			}
			if note != nil {
				t = t.WithStatusNote(*note, at)
			}
			return t
		})
}

// SetStatusNote implements Planner. Setting the note the task already has changes nothing and
// returns the current revision; each change is its own undo step (it never coalesces).
func (s *Service) SetStatusNote(ctx context.Context, cmd SetStatusNote) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	note, err := validStatusNote(cmd.Note)
	if err != nil {
		return Result{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	if old.StatusNote == note {
		return s.result(old, s.revision), nil
	}
	t := old.WithStatusNote(note, s.clock.Now())
	ev, err := s.apply(ctx, cmd.Client, change(t.ID, &old, &t), true)
	if err != nil {
		return Result{}, fmt.Errorf("persist task: %w", err)
	}
	return s.applied(t, ev), nil
}

// setPhase applies to the task with ID id, when applies(task) holds, as one undo step; otherwise
// it changes nothing and returns the current revision.
func (s *Service) setPhase(ctx context.Context, client ClientID, id domain.ID,
	applies func(domain.Task) bool, to func(domain.Task, time.Time) domain.Task,
) (Result, error) {
	if err := validClient(client); err != nil {
		return Result{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(id)
	if err != nil {
		return Result{}, err
	}
	if !applies(old) {
		return s.result(old, s.revision), nil
	}
	t := to(old, s.clock.Now())
	ev, err := s.apply(ctx, client, change(t.ID, &old, &t), true)
	if err != nil {
		return Result{}, fmt.Errorf("persist task: %w", err)
	}
	return s.applied(t, ev), nil
}

// MoveTask implements Planner. Stateless checks come first (ErrInvalid), then the target
// parent and the neighbours are checked against the current tree and order of (day, parent)
// (ErrPrecondition); moving a task where it already is, under the same parent, changes nothing
// and records no step. A day change carries the task's subtasks (tree, in apply).
func (s *Service) MoveTask(ctx context.Context, cmd MoveTask) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	if utf8.RuneCountInString(cmd.Session) > maxSessionLen {
		return Result{}, fmt.Errorf("%w: session must have at most %d characters", ErrInvalid, maxSessionLen)
	}
	for _, n := range []domain.ID{cmd.After, cmd.Before} {
		if n == "" {
			continue
		}
		if !canonicalUUID(n) {
			return Result{}, fmt.Errorf("%w: neighbour %q is not a canonical UUID", ErrInvalid, n)
		}
		if n == cmd.ID {
			return Result{}, fmt.Errorf("%w: task %q can't be its own neighbour", ErrInvalid, n)
		}
	}
	if cmd.After != "" && cmd.After == cmd.Before {
		return Result{}, fmt.Errorf("%w: neighbours must differ", ErrInvalid)
	}
	if cmd.Parent != nil && *cmd.Parent != "" {
		switch p := *cmd.Parent; {
		case !canonicalUUID(p):
			return Result{}, fmt.Errorf("%w: parent %q is not a canonical UUID", ErrInvalid, p)
		case p == cmd.ID:
			return Result{}, fmt.Errorf("%w: task %q can't be its own parent", ErrInvalid, p)
		case p == cmd.After || p == cmd.Before:
			return Result{}, fmt.Errorf("%w: parent %q can't be a neighbour", ErrInvalid, p)
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	return s.moveLocked(ctx, old, cmd)
}

// moveLocked places old as cmd says (see MoveTask), after MoveTask's stateless checks; DropTask
// shares it. Must be called with mu held.
func (s *Service) moveLocked(ctx context.Context, old domain.Task, cmd MoveTask) (Result, error) {
	parent, day, err := s.moveTarget(old, cmd)
	if err != nil {
		return Result{}, err
	}
	sib := s.siblings(day, parent.ID, old.ID)
	// Neighbour positions in sib: an empty After is just before the first, an empty Before just
	// after the last, so adjacent neighbours are one apart.
	after, before := -1, len(sib)
	if cmd.After != "" {
		if after = slices.IndexFunc(sib, func(t domain.Task) bool { return t.ID == cmd.After }); after < 0 {
			return Result{}, notSibling(cmd.After, parent.ID, day)
		}
	}
	if cmd.Before != "" {
		if before = slices.IndexFunc(sib, func(t domain.Task) bool { return t.ID == cmd.Before }); before < 0 {
			return Result{}, notSibling(cmd.Before, parent.ID, day)
		}
	}
	if before != after+1 {
		return Result{}, fmt.Errorf("%w: neighbours are not adjacent in %s", ErrPrecondition, day)
	}
	if day == old.Day && parent.ID == old.ParentID {
		// Already there: the task sits right before the first sibling ordered after it.
		at := slices.IndexFunc(sib, func(t domain.Task) bool { return compareTasks(old, t) < 0 })
		if at < 0 {
			at = len(sib)
		}
		if before == at {
			return s.result(old, s.revision), nil
		}
	}
	var lo, hi string
	if after >= 0 {
		lo = sib[after].Rank
	}
	if before < len(sib) {
		hi = sib[before].Rank
	}
	rank, err := domain.RankBetween(lo, hi)
	if err != nil {
		return Result{}, fmt.Errorf("%w: rank between %q and %q: %w", ErrPrecondition, lo, hi, err)
	}
	now := s.clock.Now()
	t := old.MoveTo(day, rank, now)
	switch parent.ID {
	case old.ParentID:
	case "":
		t = t.Unnest(rank, now)
	default:
		t = t.NestUnder(parent, rank, now)
	}
	st := change(t.ID, &old, &t)
	st.session, st.kind = cmd.Session, stepMove
	ev, err := s.apply(ctx, cmd.Client, st, true)
	if err != nil {
		return Result{}, fmt.Errorf("persist task: %w", err)
	}
	return s.applied(t, ev), nil
}

// moveTarget returns where cmd places old: the target parent (the zero Task for the top level)
// and day. The parent is cmd.Parent when set, else old's current one; a parent fixes the day,
// and a different cmd.Day is ErrPrecondition. A new parent must pass checkParent; keeping the
// current one (a reorder among siblings) is allowed under a done parent, since it adds no open
// subtask to it (checkTree still guards the invariants). Must be called with mu held.
func (s *Service) moveTarget(old domain.Task, cmd MoveTask) (domain.Task, domain.Day, error) {
	id := old.ParentID
	if cmd.Parent != nil {
		id = *cmd.Parent
	}
	if id == "" {
		if cmd.Day.IsZero() {
			return domain.Task{}, old.Day, nil
		}
		return domain.Task{}, cmd.Day, nil
	}
	p, ok := s.tasks[id]
	if id != old.ParentID || !ok {
		var err error
		if p, err = s.checkParent(old.ID, id); err != nil {
			return domain.Task{}, domain.Day{}, err
		}
	}
	if !cmd.Day.IsZero() && cmd.Day != p.Day {
		return domain.Task{}, domain.Day{}, fmt.Errorf("%w: day %s is not the day of parent %q (%s)", ErrPrecondition, cmd.Day, p.ID, p.Day)
	}
	return p, p.Day, nil
}

// notSibling is the ErrPrecondition of a neighbour that isn't a sibling under parent ("" for
// the top level) on day.
func notSibling(n, parent domain.ID, day domain.Day) error {
	if parent == "" {
		return fmt.Errorf("%w: neighbour %q is not a top-level task of %s", ErrPrecondition, n, day)
	}
	return fmt.Errorf("%w: neighbour %q is not a subtask of %q on %s", ErrPrecondition, n, parent, day)
}

// NestTask implements Planner: the task becomes the last subtask of the parent, on its day,
// and a collapsed parent is expanded, as one undo step. See docs/adr/0019-subtasks.md.
func (s *Service) NestTask(ctx context.Context, cmd NestTask) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	for _, id := range []domain.ID{cmd.ID, cmd.Parent} {
		if !canonicalUUID(id) {
			return Result{}, fmt.Errorf("%w: task id %q is not a canonical UUID", ErrInvalid, id)
		}
	}
	if cmd.ID == cmd.Parent {
		return Result{}, fmt.Errorf("%w: task %q can't be its own parent", ErrInvalid, cmd.ID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	if old.ParentID != "" {
		return Result{}, fmt.Errorf("%w: task %q is a subtask", ErrPrecondition, old.ID)
	}
	p, err := s.checkParent(old.ID, cmd.Parent)
	if err != nil {
		return Result{}, err
	}
	rank, err := domain.RankBetween(s.lastRank(p.Day, p.ID), "")
	if err != nil {
		return Result{}, fmt.Errorf("%w: rank after the last subtask of %q: %w", ErrPrecondition, p.ID, err)
	}
	t := old.NestUnder(p, rank, s.clock.Now())
	st := change(t.ID, &old, &t)
	if p.Collapsed {
		// Expanding is a view change, not an edit of the parent: UpdatedAt is kept.
		expanded := p
		expanded.Collapsed = false
		st.before[p.ID], st.after[p.ID] = &p, &expanded
	}
	ev, err := s.apply(ctx, cmd.Client, st, true)
	if err != nil {
		return Result{}, fmt.Errorf("persist task: %w", err)
	}
	return s.applied(t, ev), nil
}

// UnnestTask implements Planner: the subtask becomes top-level right after its former parent,
// on the same day, as one undo step. See docs/adr/0019-subtasks.md.
func (s *Service) UnnestTask(ctx context.Context, cmd UnnestTask) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	if !canonicalUUID(cmd.ID) {
		return Result{}, fmt.Errorf("%w: task id %q is not a canonical UUID", ErrInvalid, cmd.ID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	if old.ParentID == "" {
		return Result{}, fmt.Errorf("%w: task %q is not a subtask", ErrPrecondition, old.ID)
	}
	p := s.tasks[old.ParentID] // live and on old's day: the tree invariants hold in memory
	next := s.nextRank(p.Day, "", p.Rank)
	rank, err := domain.RankBetween(p.Rank, next)
	if err != nil {
		return Result{}, fmt.Errorf("%w: rank between %q and %q: %w", ErrPrecondition, p.Rank, next, err)
	}
	t := old.Unnest(rank, s.clock.Now())
	ev, err := s.apply(ctx, cmd.Client, change(t.ID, &old, &t), true)
	if err != nil {
		return Result{}, fmt.Errorf("persist task: %w", err)
	}
	return s.applied(t, ev), nil
}

// SetCollapsed implements Planner. It applies without recording an undo step (a view
// preference, ADR 0019).
func (s *Service) SetCollapsed(ctx context.Context, cmd SetCollapsed) (Result, error) {
	if err := validClient(cmd.Client); err != nil {
		return Result{}, err
	}
	if !canonicalUUID(cmd.ID) {
		return Result{}, fmt.Errorf("%w: task id %q is not a UUID", ErrInvalid, cmd.ID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(cmd.ID)
	if err != nil {
		return Result{}, err
	}
	if old.Collapsed == cmd.Collapsed {
		return s.result(old, s.revision), nil
	}
	// A view preference, not an edit: UpdatedAt is kept, and the history is neither pushed nor
	// sealed, so an undo after it undoes the previous command and a move or edit run goes on.
	t := old
	t.Collapsed = cmd.Collapsed
	ev, err := s.apply(ctx, cmd.Client, change(t.ID, &old, &t), false)
	if err != nil {
		return Result{}, fmt.Errorf("persist task: %w", err)
	}
	return s.applied(t, ev), nil
}

// DeleteTask implements Planner. Deleting the open occurrence of an active series generates the
// next one in the same step (generate).
func (s *Service) DeleteTask(ctx context.Context, cmd DeleteTask) (ChangeEvent, error) {
	if err := validClient(cmd.Client); err != nil {
		return ChangeEvent{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, err := s.get(cmd.ID)
	if err != nil {
		return ChangeEvent{}, err
	}
	st, err := s.generate(change(cmd.ID, &old, nil), old, s.clock.Now())
	if err != nil {
		return ChangeEvent{}, err
	}
	ev, err := s.apply(ctx, cmd.Client, st, true)
	if err != nil {
		return ChangeEvent{}, fmt.Errorf("delete task: %w", err)
	}
	return ev, nil
}

// Undo implements Planner. It reverts the newest step of client's undo stack and moves it
// onto the redo stack, sealing the history so the next step never coalesces into an older one.
func (s *Service) Undo(ctx context.Context, client ClientID) (ChangeEvent, error) {
	return s.undo(ctx, client, nil)
}

// UndoAt implements Planner: Undo, guarded by the newest step's commit revision.
func (s *Service) UndoAt(ctx context.Context, client ClientID, revision uint64) (ChangeEvent, error) {
	return s.undo(ctx, client, &revision)
}

// undo reverts client's newest step; with a guard, only when that step's revision is *guard
// (ErrPrecondition otherwise, with nothing changed). See docs/adr/0041-android-editing-and-targeted-undo.md.
func (s *Service) undo(ctx context.Context, client ClientID, guard *uint64) (ChangeEvent, error) {
	if err := validClient(client); err != nil {
		return ChangeEvent{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.history.get(client)
	if guard != nil && (h == nil || len(h.undo) == 0 || h.undo[len(h.undo)-1].revision != *guard) {
		return ChangeEvent{}, fmt.Errorf("%w: undo: no step at revision %d", ErrPrecondition, *guard)
	}
	if h == nil || len(h.undo) == 0 {
		return ChangeEvent{Revision: s.revision}, nil
	}
	st := h.undo[len(h.undo)-1]
	ev, err := s.apply(ctx, client, s.keepOpen(s.keepView(st.inverse())), false)
	if err != nil {
		return ChangeEvent{}, fmt.Errorf("undo: %w", err)
	}
	h.undo = h.undo[:len(h.undo)-1]
	h.redo = append(h.redo, st)
	h.seal()
	return ev, nil
}

// Redo implements Planner. It re-applies the newest step of client's redo stack and moves it
// back onto the undo stack, sealing the history so the next step never coalesces into it.
func (s *Service) Redo(ctx context.Context, client ClientID) (ChangeEvent, error) {
	if err := validClient(client); err != nil {
		return ChangeEvent{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.history.get(client)
	if h == nil || len(h.redo) == 0 {
		return ChangeEvent{Revision: s.revision}, nil
	}
	st := h.redo[len(h.redo)-1]
	ev, err := s.apply(ctx, client, s.keepOpen(s.keepView(st)), false)
	if err != nil {
		return ChangeEvent{}, fmt.Errorf("redo: %w", err)
	}
	h.redo = h.redo[:len(h.redo)-1]
	st.revision = ev.Revision // UndoAt names a redone step by the redo's revision
	h.undo = append(h.undo, st)
	h.seal()
	return ev, nil
}

// LinkTasks implements Planner.
func (s *Service) LinkTasks(ctx context.Context, cmd LinkTasks) (ChangeEvent, error) {
	if err := validPair(cmd.Client, cmd.Dependent, cmd.Prereq); err != nil {
		return ChangeEvent{}, err
	}
	if cmd.Kind != domain.LinkBlocks && cmd.Kind != domain.LinkDependsOn {
		return ChangeEvent{}, fmt.Errorf("%w: unknown link kind %d", ErrInvalid, cmd.Kind)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.getBoth(cmd.Dependent, cmd.Prereq); err != nil {
		return ChangeEvent{}, err
	}
	l := domain.Link{Prereq: cmd.Prereq, Dependent: cmd.Dependent, Kind: cmd.Kind}
	var before *domain.Link
	if old, ok := s.links.get(l.Pair()); ok {
		if old == l {
			return ChangeEvent{Revision: s.revision}, nil
		}
		before = &old
	}
	ev, err := s.apply(ctx, cmd.Client, linkChange(l.Pair(), before, &l), true)
	if err != nil {
		return ChangeEvent{}, fmt.Errorf("link tasks: %w", err)
	}
	return ev, nil
}

// UnlinkTasks implements Planner.
func (s *Service) UnlinkTasks(ctx context.Context, cmd UnlinkTasks) (ChangeEvent, error) {
	if err := validPair(cmd.Client, cmd.A, cmd.B); err != nil {
		return ChangeEvent{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.getBoth(cmd.A, cmd.B); err != nil {
		return ChangeEvent{}, err
	}
	p := domain.PairOf(cmd.A, cmd.B)
	old, ok := s.links.get(p)
	if !ok {
		return ChangeEvent{Revision: s.revision}, nil
	}
	ev, err := s.apply(ctx, cmd.Client, linkChange(p, &old, nil), true)
	if err != nil {
		return ChangeEvent{}, fmt.Errorf("unlink tasks: %w", err)
	}
	return ev, nil
}

// SearchLinkCandidates implements Planner. It is a linear scan, like lastRank; relations and
// cycles are only worked out for the returned candidates.
func (s *Service) SearchLinkCandidates(_ context.Context, q CandidateQuery) ([]Candidate, error) {
	if !canonicalUUID(q.For) {
		return nil, fmt.Errorf("%w: task id %q is not a UUID", ErrInvalid, q.For)
	}
	limit, err := candidateLimit(q.Limit)
	if err != nil {
		return nil, err
	}
	if q.Near.IsZero() {
		return nil, fmt.Errorf("%w: candidates need a day", ErrInvalid)
	}
	query := strings.TrimSpace(q.Query)
	if utf8.RuneCountInString(query) > maxQueryLen {
		return nil, fmt.Errorf("%w: query must have at most %d characters", ErrInvalid, maxQueryLen)
	}
	query = strings.ToLower(query)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.get(q.For); err != nil {
		return nil, err
	}
	var matches []domain.Task
	for _, t := range s.tasks {
		if t.ID == q.For || t.ParentID != "" || t.Done() {
			continue
		}
		if query == "" && t.InRange(q.Near, q.Near) ||
			query != "" && strings.Contains(strings.ToLower(t.Title), query) {
			matches = append(matches, t)
		}
	}
	if query == "" {
		sortTasks(matches)
	} else {
		sortByDistance(matches, q.Near)
	}
	matches = matches[:min(len(matches), limit)]
	out := make([]Candidate, len(matches))
	for i, t := range matches {
		out[i] = Candidate{Task: t, Relations: s.relations(t.ID), Cycle: s.wouldCycle(q.For, t.ID)}
	}
	return out, nil
}

// candidateLimit clamps a candidate limit to 1..MaxCandidates (0 means MaxCandidates); a
// negative one is ErrInvalid.
func candidateLimit(n int) (int, error) {
	switch {
	case n < 0:
		return 0, fmt.Errorf("%w: limit must not be negative", ErrInvalid)
	case n == 0 || n > MaxCandidates:
		return MaxCandidates, nil
	default:
		return n, nil
	}
}

// Subscribe implements Planner.
func (s *Service) Subscribe(ctx context.Context) <-chan ChangeEvent {
	ch := make(chan ChangeEvent, subscriberBuffer)
	s.mu.Lock()
	s.subs[ch] = struct{}{}
	ch <- ChangeEvent{Revision: s.revision} // baseline: the subscription is live from here
	s.mu.Unlock()
	go func() {
		<-ctx.Done()
		s.mu.Lock()
		defer s.mu.Unlock()
		s.drop(ch)
	}()
	return ch
}

// apply is the one write path for every command, undo and redo. For a command (record set) it first
// widens st with the subtasks and parents its change carries along (tree); then it checks that st
// leaves the subtask tree whole (checkTree), no cycle of live Blocks links (checkCycles) and every
// task of an active series it changes top-level, with a live top-level open occurrence for every
// series it writes (checkSeries), all ErrPrecondition, persists st, updates the in-memory graph,
// reminders and series, kicks the reminder scheduler, records st in client's undo history if
// record is set, and publishes the change on behalf of client. The event upserts, sorted by ID and
// with their relations, the live tasks st touches (the tasks it changes, both ends of the links it
// writes and the tasks whose reminders it writes) and their live neighbours whose relations
// change; see docs/adr/0018-task-links.md and docs/adr/0019-subtasks.md. It also carries the
// active series of those tasks plus every series st creates or whose rule or anchor it changes,
// and the series st removes (seriesDiff); it is never widened to a series' members. If a check or
// the store fails nothing changes, nothing is recorded and nothing is published. Must be called
// with mu held.
func (s *Service) apply(ctx context.Context, client ClientID, st step, record bool) (ChangeEvent, error) {
	if record {
		st = s.tree(st, s.clock.Now())
	}
	if err := s.checkTree(st); err != nil {
		return ChangeEvent{}, err
	}
	if err := s.checkCycles(st); err != nil {
		return ChangeEvent{}, err
	}
	if err := s.checkSeries(st); err != nil {
		return ChangeEvent{}, err
	}
	touched := st.touched()
	rel0 := s.neighbourRelations(touched)
	m := st.mutation()
	if record {
		// A new intent that brings a task into existence creates it: Insert, so the store also
		// rejects an ID used by a deleted task. Undo and redo of an add upsert that same row, and
		// so does a generated occurrence that brings a deleted one back (st.revive).
		var upsert []domain.Task
		for _, t := range m.Upsert {
			if st.before[t.ID] == nil && !st.revive[t.ID] {
				m.Insert = append(m.Insert, t)
			} else {
				upsert = append(upsert, t)
			}
		}
		m.Upsert = upsert
	}
	// A structural step while overrides exist could bring an override back into effect over the
	// step's own parents or links: then the step also writes every override out (in the store
	// only, never in its undo step), so its own writes stay effective (ADR 0033).
	var o own
	if s.eff.overridden() && s.structural(st) {
		o = s.ownWrites(st)
		if s.wouldLose(st, o) {
			f := s.flush(keys(st.after), keys(st.linksAfter))
			m.Upsert, m.LinkRemove = append(m.Upsert, f.Upsert...), append(m.LinkRemove, f.LinkRemove...)
			touched = mergeIDs(touched, taskIDs(f.Upsert))
		}
	}
	changed, removed := s.seriesDiff(m)
	stamps, err := s.store.Apply(ctx, m)
	if err != nil {
		return ChangeEvent{}, err
	}
	s.commit(m, stamps)
	if s.eff.overridden() {
		// A write can unblock an override: the effective state is recomputed and every task it
		// moves joins the event.
		touched = mergeIDs(touched, slices.Collect(maps.Keys(s.normalize())))
		if s.lost(o) {
			// Only a far-future stamp from another replica can out-rank the step's own writes:
			// write the overrides out after all. The step is committed either way, and memory
			// stays consistent if this write fails (the overrides then stay in effect).
			f := s.flush(nil, nil)
			if stamps, err := s.store.Apply(ctx, f); err == nil {
				s.commit(f, stamps)
				touched = mergeIDs(touched, slices.Collect(maps.Keys(s.normalize())))
			}
		}
	}
	s.kickReminders()
	s.notifyNext()
	var h *history
	if record {
		h = s.history.getOrCreate(client)
		h.push(st)
	}
	ev := s.announce(client, touched, rel0, m.Remove, changed, removed)
	if h != nil {
		// The step's commit revision, for UndoAt: a step merged into the top takes the newest.
		h.undo[len(h.undo)-1].revision = ev.Revision
	}
	return ev, nil
}

// keys returns the keys of m as a set.
func keys[K comparable, V any](m map[K]V) map[K]bool {
	out := make(map[K]bool, len(m))
	for k := range m {
		out[k] = true
	}
	return out
}

// taskIDs returns the IDs of ts, in order.
func taskIDs(ts []domain.Task) []domain.ID {
	out := make([]domain.ID, len(ts))
	for i, t := range ts {
		out[i] = t.ID
	}
	return out
}

// mergeIDs returns the sorted union of a and b, each once.
func mergeIDs(a, b []domain.ID) []domain.ID {
	out := slices.Concat(a, b)
	slices.Sort(out)
	return slices.Compact(out)
}

// commit applies a mutation the store has persisted to the in-memory graph: tasks (through put
// and remove, so the subtask and deleted indexes stay current), links, reminders and series, with
// the stamps the store recorded. Memory then holds the stored values of what m writes, so their
// overrides are dropped; the caller normalizes when needed. Must be called with mu held.
func (s *Service) commit(m Mutation, stamps Stamps) {
	s.eff.forget(m)
	s.eff.stamped(stamps)
	for _, ts := range [][]domain.Task{m.Insert, m.Upsert} {
		for _, t := range ts {
			s.put(t)
			s.series.use(t.SeriesID)
		}
	}
	for _, id := range m.Remove {
		s.remove(id)
	}
	for _, p := range m.LinkRemove {
		s.links.remove(p)
	}
	for _, l := range m.LinkUpsert {
		s.links.set(l)
	}
	for _, id := range m.ReminderRemove {
		delete(s.reminders, id)
	}
	for _, r := range m.ReminderUpsert {
		s.reminders[r.Task] = r
	}
	for _, id := range m.SeriesRemove {
		s.series.remove(id)
	}
	for _, ser := range m.SeriesUpsert {
		s.series.set(ser)
	}
}

// announce builds the change event of a committed write on behalf of origin and publishes it:
// the live tasks in touched and their neighbours whose relations changed since rel0 (affected),
// the removed tasks, the active series of the upserted tasks plus the changed series, and the
// removed series. It returns the event with its revision. Must be called with mu held.
func (s *Service) announce(origin ClientID, touched []domain.ID, rel0 map[domain.ID]Relations,
	removed []domain.ID, changedSeries []domain.Series, removedSeries []domain.ID,
) ChangeEvent {
	ev := ChangeEvent{Origin: origin, Removed: removed, RemovedSeries: removedSeries}
	ev.Upserted, ev.Relations = s.affected(touched, rel0)
	ev.Series = s.seriesOf(ev.Upserted, changedSeries...)
	s.publish(ev)
	ev.Revision = s.revision
	return ev
}

// publish bumps the revision, fans the event out and updates the pending count watchers. Must
// be called with mu held. A subscriber whose buffer is full is dropped rather than blocking the
// writer.
func (s *Service) publish(ev ChangeEvent) {
	s.revision++
	ev.Revision = s.revision
	for ch := range s.subs {
		select {
		case ch <- ev:
		default:
			s.drop(ch)
		}
	}
	s.notifyPending()
	s.notifyDay()
}

// drop closes and forgets a subscriber. Must be called with mu held; safe to call twice.
func (s *Service) drop(ch chan ChangeEvent) {
	if _, ok := s.subs[ch]; ok {
		delete(s.subs, ch)
		close(ch)
	}
}

// keepView returns st with the current Collapsed of each task still in memory copied onto
// its after states, so undo and redo never change a view preference (ADR 0019). The states are
// shared with the history, so changed ones are copied, never edited. Must be called with mu
// held.
func (s *Service) keepView(st step) step {
	after := make(map[domain.ID]*domain.Task, len(st.after))
	for id, t := range st.after {
		if cur, ok := s.tasks[id]; ok && t != nil && t.Collapsed != cur.Collapsed {
			kept := *t
			kept.Collapsed = cur.Collapsed
			t = &kept
		}
		after[id] = t
	}
	st.after = after
	return st
}

// getBoth checks that the tasks a and b are live, failing like get otherwise. Must be called
// with mu held.
func (s *Service) getBoth(a, b domain.ID) error {
	if _, err := s.get(a); err != nil {
		return err
	}
	_, err := s.get(b)
	return err
}

// get returns the live task with the given id, or an error wrapping ErrNotFound if it is
// unknown or deleted. Must be called with mu held.
func (s *Service) get(id domain.ID) (domain.Task, error) {
	t, ok := s.tasks[id]
	if !ok {
		return domain.Task{}, fmt.Errorf("%w: task %q", ErrNotFound, id)
	}
	return t, nil
}

// lastRank returns the highest rank among the children of parent on day ("" if none).
// Must be called with mu held.
func (s *Service) lastRank(day domain.Day, parent domain.ID) string {
	last := ""
	for _, t := range s.tasks {
		if t.Day == day && t.ParentID == parent && t.Rank > last {
			last = t.Rank
		}
	}
	return last
}

// newRank returns the rank of a new task under parent ("" for the top level) on day: right
// after the task after, or at the end when after is empty. A top-level after task on an earlier
// day (carried over) puts it first in day, one on a later day last. An after task that isn't a
// child of parent is ErrPrecondition. Must be called with mu held.
func (s *Service) newRank(day domain.Day, parent, after domain.ID) (string, error) {
	if after == "" {
		return domain.RankBetween(s.lastRank(day, parent), "")
	}
	a, err := s.get(after)
	if err != nil {
		return "", err
	}
	switch {
	case a.ParentID == parent:
	case parent == "":
		return "", fmt.Errorf("%w: task %q is a subtask", ErrPrecondition, after)
	default:
		return "", fmt.Errorf("%w: task %q is not a subtask of %q", ErrPrecondition, after, parent)
	}
	switch c := a.Day.Compare(day); {
	case c < 0:
		return domain.RankBetween("", s.nextRank(day, parent, ""))
	case c > 0:
		return domain.RankBetween(s.lastRank(day, parent), "")
	}
	return domain.RankBetween(a.Rank, s.nextRank(day, parent, a.Rank))
}

// nextRank returns the lowest rank above rank among the children of parent on day ("" if
// none). Must be called with mu held.
func (s *Service) nextRank(day domain.Day, parent domain.ID, rank string) string {
	next := ""
	for _, t := range s.tasks {
		if t.Day == day && t.ParentID == parent && t.Rank > rank && (next == "" || t.Rank < next) {
			next = t.Rank
		}
	}
	return next
}

// siblings returns the live children of parent on day, except the task except, in order.
// Must be called with mu held.
func (s *Service) siblings(day domain.Day, parent, except domain.ID) []domain.Task {
	var sib []domain.Task
	for _, t := range s.tasks {
		if t.Day == day && t.ParentID == parent && t.ID != except {
			sib = append(sib, t)
		}
	}
	sortTasks(sib)
	return sib
}

// sortTasks orders tasks by day, then rank, then ID for a deterministic result.
func sortTasks(ts []domain.Task) {
	slices.SortFunc(ts, compareTasks)
}

// compareTasks orders a and b by day, then rank, then ID.
func compareTasks(a, b domain.Task) int {
	return cmp.Or(a.Day.Compare(b.Day), strings.Compare(a.Rank, b.Rank), strings.Compare(string(a.ID), string(b.ID)))
}

// canonicalUUID reports whether id is a UUID in its canonical form (lowercase, hyphenated):
// uuid.Parse alone also accepts braces, a urn prefix and upper case.
func canonicalUUID(id domain.ID) bool {
	u, err := uuid.Parse(string(id))
	return err == nil && u.String() == string(id)
}

// validTitle trims title and checks it has 1..domain.MaxTitleLen characters.
func validTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if !domain.ValidTitle(title) {
		return "", fmt.Errorf("%w: title must have 1..%d characters", ErrInvalid, domain.MaxTitleLen)
	}
	return title, nil
}

// validStatusNote checks note as sent, before trimming: at most domain.MaxStatusNoteLen
// characters (code points) and no line break (\r \n \v \f U+0085 U+2028 U+2029, the API's
// one-line rule). It returns the note trimmed; "" (also from whitespace only) clears it.
func validStatusNote(note string) (string, error) {
	if utf8.RuneCountInString(note) > domain.MaxStatusNoteLen {
		return "", fmt.Errorf("%w: status note must have at most %d characters", ErrInvalid, domain.MaxStatusNoteLen)
	}
	if strings.ContainsAny(note, domain.LineBreaks) {
		return "", fmt.Errorf("%w: status note must be a single line", ErrInvalid)
	}
	return strings.TrimSpace(note), nil
}

// validPair checks the issuing client and that a and b are two different task IDs in canonical
// UUID form.
func validPair(client ClientID, a, b domain.ID) error {
	if err := validClient(client); err != nil {
		return err
	}
	for _, id := range []domain.ID{a, b} {
		if !canonicalUUID(id) {
			return fmt.Errorf("%w: task id %q is not a UUID", ErrInvalid, id)
		}
	}
	if a == b {
		return fmt.Errorf("%w: a task can't be linked to itself", ErrInvalid)
	}
	return nil
}

// validClient checks the issuing client has 1..maxClientLen characters.
func validClient(client ClientID) error {
	if client == "" || utf8.RuneCountInString(string(client)) > maxClientLen {
		return fmt.Errorf("%w: client must have 1..%d characters", ErrInvalid, maxClientLen)
	}
	return nil
}
