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

package syncclient

import (
	"context"
	"io"
	"time"

	"github.com/nacx/dayplan/internal/core"
)

// Pairings is what the commands need from the replica's storage; *sqlite.Store satisfies it.
type Pairings interface {
	PendingWrites(ctx context.Context) (int, error)
	SyncState(ctx context.Context) (core.SyncState, error)
	Pair(ctx context.Context, p core.Pairing) error
	Unpair(ctx context.Context) error
}

// Env is what the commands need from the process; main and tests fill it.
type Env struct {
	// Open opens the app's database and returns it with its close function.
	Open     func(ctx context.Context) (Pairings, func() error, error)
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
	Hostname func() (string, error)
	Now      func() time.Time
}

// RunCommand runs a `dayplan sync` subcommand (pair, status or unpair; args follow "sync") and
// returns the exit code: 0 on success or -h, 1 on failure, 2 on a usage error.
func RunCommand(_ context.Context, _ []string, env Env) int {
	_, _ = io.WriteString(env.Stderr, "dayplan sync: not implemented\n")
	return 1
}
