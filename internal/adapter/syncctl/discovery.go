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

package syncctl

import (
	"cmp"
	"context"
	"slices"
	"time"
)

// browseTimeout bounds one browse of the local network.
const browseTimeout = 3 * time.Second

// WatchWorkers browses the local network while ctx lasts: it sends a message at once (no workers
// yet), then the full set found, by name, whenever it changes, every browse interval. A failing
// browse sends its error with no workers. A slow reader gets the latest set (the channel holds
// one). Nothing is browsed unless someone watches.
func (c *Controller) WatchWorkers(ctx context.Context) <-chan Discovered {
	out := make(chan Discovered, 1)
	out <- Discovered{}
	go func() {
		defer close(out)
		last := Discovered{}
		tick := time.NewTicker(c.cfg.browse)
		defer tick.Stop()
		for {
			found, err := c.browser.Browse(ctx, min(browseTimeout, c.cfg.browse))
			if ctx.Err() != nil {
				return
			}
			d := Discovered{Workers: found}
			if err != nil {
				d = Discovered{Error: err.Error()}
				c.cfg.log.Debug("browse the local network", "error", err)
			}
			slices.SortFunc(d.Workers, func(a, b Found) int {
				return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.WorkerID, b.WorkerID))
			})
			d.Workers = slices.CompactFunc(d.Workers, func(a, b Found) bool { return a == b })
			if d.Error != last.Error || !slices.Equal(d.Workers, last.Workers) {
				last = d
				select { // drain a set nobody read yet: the newest wins
				case <-out:
				default:
				}
				out <- d
			}
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}()
	return out
}
