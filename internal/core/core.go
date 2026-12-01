// Copyright 2026 The dayplan Authors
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
	"time"

	"github.com/nacx/dayplan/internal/domain"
)

// ClientID identifies the consumer that issued a command. It scopes undo history and lets
// clients recognise their own changes when they come back as ChangeEvents.
type ClientID string

// Planner is the application API. Every consumer (through its adapter) uses only this.
type Planner interface {
	// Snapshot returns the tasks for the days [from, to] (see domain.Task.InRange) and the
	// revision they correspond to.
	Snapshot(ctx context.Context, from, to domain.Day) (Snapshot, error)
	// AddTask creates a task at the end of its day's list.
	AddTask(ctx context.Context, cmd AddTask) (domain.Task, error)
	// Subscribe streams every change made after the call. The first event is a baseline with
	// only the current revision: once it arrives, no later change can be missed, so a client
	// subscribes, then takes a Snapshot, then applies the events newer than the snapshot.
	// The channel is closed when ctx is done, or when the subscriber falls behind; it should
	// then reload with Snapshot.
	Subscribe(ctx context.Context) <-chan ChangeEvent
}

// Snapshot is a consistent view of the tasks at a revision.
type Snapshot struct {
	Tasks    []domain.Task
	Revision uint64
}

// AddTask is the command to create a task.
type AddTask struct {
	Client ClientID
	Title  string
	// Day to plan the task for; the zero Day means today.
	Day domain.Day
}

// ChangeEvent describes one applied command.
type ChangeEvent struct {
	Revision uint64
	Origin   ClientID
	Upserted []domain.Task
	Removed  []domain.ID
}

// Store persists tasks. The core keeps the whole task graph in memory, so the store is only
// read once, at startup, and written through on every command.
// See docs/adr/0009-in-memory-graph-write-through.md.
type Store interface {
	// Load returns every live task.
	Load(ctx context.Context) ([]domain.Task, error)
	// Apply persists a mutation atomically.
	Apply(ctx context.Context, m Mutation) error
}

// Mutation is a set of changes that must be persisted atomically.
type Mutation struct {
	Upsert []domain.Task
	Remove []domain.ID
}

// Clock tells the current time. Injected so day rules can be tested.
type Clock interface {
	Now() time.Time
}

// SystemClock is the Clock backed by the system time, in the local time zone.
type SystemClock struct{}

// Now returns the current local time.
func (SystemClock) Now() time.Time { return time.Now() }

// ErrInvalid is returned (wrapped) when a command or query has invalid arguments.
var ErrInvalid = errors.New("invalid argument")
