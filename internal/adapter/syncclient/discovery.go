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
	"time"
)

// Discoverer finds the URLs where a worker with the given certificate fingerprint is advertised
// on the local network (mDNS). Results are untrusted: the pinned transport still checks them.
type Discoverer interface {
	Discover(ctx context.Context, fingerprint string) ([]string, error)
}

// DiscoveryTimeout bounds one Discover call.
const DiscoveryTimeout = 3 * time.Second

// WithDiscovery makes the client look for its worker on the local network when the URL that
// last answered fails, before trying the pairing's other URLs (default: no discovery).
func WithDiscovery(d Discoverer) Option { return func(c *config) { c.discoverer = d } }
