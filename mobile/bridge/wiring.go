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

package bridge

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/adapter/syncctl"
)

// The phone's sync-control ports (docs/adr/0038-android-composition-and-build.md), the Android
// counterpart of main's syncwiring.go: a phone joins a worker but is never one, and it browses with
// NsdManager from Kotlin, not through the controller.

// phoneFallbackName names the device when the app passes no name.
const phoneFallbackName = "Android phone"

// errNoBrowsing answers the controller's local-network browsing.
var errNoBrowsing = errors.New("browsing for workers is done by the Android app")

// openNoHub refuses to open a hub: hub commands answer FAILED_PRECONDITION.
func openNoHub(context.Context) (syncctl.Hub, error) {
	return nil, fmt.Errorf("%w: a phone can't be the sync hub", syncctl.ErrRole)
}

// removeNoHub has nothing to remove (a phone has no hub directory). It returns nil, so BecomeHub
// reaches openNoHub and its ErrRole.
func removeNoHub() error { return nil }

// noBrowser never finds a worker.
type noBrowser struct{}

func (noBrowser) Browse(context.Context, time.Duration) ([]syncctl.Found, error) {
	return nil, errNoBrowsing
}

// phone is this device for the controller: no addresses or host name to advertise (those are a
// hub's), and the name it pairs with.
type phone struct{ name string }

func (phone) Addrs() ([]netip.Addr, error) { return nil, nil }
func (phone) LocalHostName() string        { return "" }
func (p phone) ComputerName() string       { return syncclient.DeviceName(p.name, phoneFallbackName) }

var (
	_ syncctl.OpenHub   = openNoHub
	_ syncctl.RemoveHub = removeNoHub
	_ syncctl.Browser   = noBrowser{}
	_ syncctl.Network   = phone{}
)
