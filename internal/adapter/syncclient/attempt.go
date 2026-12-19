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

	"github.com/nacx/dayplan/internal/core"
)

// The client is the core's Syncer: late reminders wait for one of its passes
// (docs/adr/0037-late-reminder-hold.md).
var _ core.Syncer = (*Client)(nil)

// Paired implements core.Syncer.
func (c *Client) Paired(context.Context) bool { return false }

// Attempt implements core.Syncer.
func (c *Client) Attempt(context.Context) <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}
