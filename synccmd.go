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

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/store/sqlite"
)

// runSync runs `dayplan sync <args>` against the app's database (DAYPLAN_DB or the default) and
// returns the exit code, without the window or the log file (docs/adr/0035-sync-client.md).
func runSync(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	env := syncclient.Env{
		Open: func(ctx context.Context) (syncclient.Pairings, func() error, error) {
			path, err := databasePath()
			if err != nil {
				return nil, nil, err
			}
			store, err := sqlite.Open(ctx, path, sqlite.WithClock(core.SystemClock{}))
			if err != nil {
				return nil, nil, fmt.Errorf("open %s: %w", path, err)
			}
			return store, store.Close, nil
		},
		Stdin:    stdin,
		Stdout:   stdout,
		Stderr:   stderr,
		Hostname: os.Hostname,
		Now:      time.Now,
	}
	return syncclient.RunCommand(ctx, args, env)
}
