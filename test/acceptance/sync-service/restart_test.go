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

package syncservice_test

import (
	"context"
	"testing"

	"github.com/nacx/dayplan/internal/syncworker"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-27: records and their seqs, devices and their tokens, an outstanding pairing code and the
// certificate survive a restart, and the next stored record gets a seq above every earlier one.
func TestAC27_EverythingSurvivesARestart(t *testing.T) {
	ctx := context.Background()
	clock := harness.NewSettableClock(harness.Now)
	st := harness.NewSyncStack(t, syncworker.WithClock(clock))
	_, tokA := st.Register(t, "laptop")
	laptop := st.Client(tokA)
	paired := harness.SyncPair(t, st.Client(""), harness.SyncCreatePairingCode(t, laptop).GetCode(), "phone")
	outstanding := harness.SyncCreatePairingCode(t, laptop).GetCode()

	var seen []uint64
	note := func() {
		rs, _ := harness.SyncPullAll(t, st.Client(tokA), 0, 0)
		for _, r := range rs {
			seen = append(seen, r.GetSeq())
		}
	}
	harness.SyncPush(t, laptop, rec("t1", "title", wall, 0, "replica-a", "a1"), rec("t2", "title", wall, 0, "replica-a", "b1"))
	note()
	harness.SyncPush(t, laptop, rec("t1", "title", wall+1, 0, "replica-b", "a2"))
	note()
	head := harness.SyncPush(t, laptop, rec("t2", "title", wall+1, 0, "replica-b", "b2"))
	note()
	before, _ := harness.SyncPullAll(t, laptop, 0, 0)
	devices, err := st.Worker().Devices(ctx)
	if err != nil {
		t.Fatalf("Devices: %v", err)
	}
	fingerprint := st.Worker().Fingerprint()

	st.Restart(t)

	if got := st.Worker().Fingerprint(); got != fingerprint {
		t.Errorf("fingerprint after restart = %s, want %s", got, fingerprint)
	}
	laptop = st.Client(tokA)
	after, _ := harness.SyncPullAll(t, laptop, 0, 0)
	wantSameState(t, "Pull(0) after restart", after, before)
	harness.SyncPull(t, st.Client(paired.GetDeviceToken()), 0, 0)

	gotDevices, err := st.Worker().Devices(ctx)
	if err != nil {
		t.Fatalf("Devices: %v", err)
	}
	if len(gotDevices) != len(devices) {
		t.Fatalf("Devices after restart = %+v, want %+v", gotDevices, devices)
	}
	for i, d := range devices {
		if g := gotDevices[i]; g.ID != d.ID || g.Name != d.Name || !g.PairedAt.Equal(d.PairedAt) {
			t.Errorf("device %d after restart = %+v, want %+v", i, g, d)
		}
	}

	harness.SyncPair(t, st.Client(""), outstanding, "tablet")

	if got := harness.SyncPush(t, laptop, rec("t2", "title", wall+1, 0, "replica-b", "b2")); got != head {
		t.Errorf("duplicate push after restart: head_seq = %d, want %d", got, head)
	}
	next := harness.SyncPush(t, laptop, rec("t3", "title", wall, 0, "replica-a", "c1"))
	for _, s := range seen {
		if next <= s {
			t.Errorf("seq after restart = %d, not above earlier seq %d", next, s)
		}
	}
}
