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
	"context"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/nacx/dayplan/internal/domain"
)

const (
	replicaA = "0192f000-0000-7000-8000-00000000000a"
	taskA    = "0192f000-0000-7000-8000-0000000000a1"
	taskB    = "0192f000-0000-7000-8000-0000000000b1"
)

func TestCheckWrite(t *testing.T) {
	st := domain.Stamp{Wall: 1, Replica: replicaA}
	task := domain.Task{ID: taskA, Day: domain.NewDay(2026, 12, 1), Rank: "m", Title: "a"}
	groups := domain.TaskGroupsV1(task, true)
	w := func(e domain.Entity, id string, g domain.Group, v string) GroupWrite {
		return GroupWrite{Entity: e, ID: id, Group: g, Value: []byte(v), Version: 1, Stamp: st}
	}
	ok := w(domain.EntityTask, taskA, domain.GroupTitle, string(groups[domain.GroupTitle]))
	tests := []struct {
		name  string
		write GroupWrite
		valid bool
	}{
		{"task title", ok, true},
		{"unknown group kept", w(domain.EntityTask, taskA, "color", `{"color":"red"}`), true},
		{"unknown entity kept", w("label", "anything", "name", `{"name":"x"}`), true},
		{"newer schema kept", func() GroupWrite { x := ok; x.Version, x.Value = 2, []byte(`{"title":{"text":"a"}}`); return x }(), true},
		{"link", w(domain.EntityLink, taskA+"/"+taskB, domain.GroupLink, `{"present":true,"kind":"blocks","prereq":"`+taskA+`"}`), true},
		{"stamp replica not a UUID", func() GroupWrite { x := ok; x.Stamp.Replica = "r1"; return x }(), false},
		{"no stamp replica", func() GroupWrite { x := ok; x.Stamp.Replica = ""; return x }(), false},
		{"stamp wall at the int64 limit", func() GroupWrite { x := ok; x.Stamp.Wall, x.Stamp.Counter = math.MaxInt64, math.MaxUint32; return x }(), false},
		{"stamp wall past MaxStampWall", func() GroupWrite { x := ok; x.Stamp.Wall = domain.MaxStampWall + 1; return x }(), false},
		{"stamp wall at MaxStampWall", func() GroupWrite { x := ok; x.Stamp.Wall = domain.MaxStampWall; return x }(), true},
		{"zero stamp wall", func() GroupWrite { x := ok; x.Stamp.Wall = 0; return x }(), false},
		{"long group name", w(domain.EntityTask, taskA, domain.Group(strings.Repeat("g", maxName+1)), `{}`), false},
		{"long entity name", w(domain.Entity(strings.Repeat("e", maxName+1)), "x", "name", `{}`), false},
		{"version 0", func() GroupWrite { x := ok; x.Version = 0; return x }(), false},
		{"task ID not a UUID", w(domain.EntityTask, "a", domain.GroupTitle, `{"title":"a"}`), false},
		{"upper-case task ID", w(domain.EntityTask, strings.ToUpper(taskA), domain.GroupTitle, `{"title":"a"}`), false},
		{"empty title", w(domain.EntityTask, taskA, domain.GroupTitle, `{"title":""}`), false},
		{"title over the limit", w(domain.EntityTask, taskA, domain.GroupTitle, `{"title":"`+strings.Repeat("a", domain.MaxTitleLen+1)+`"}`), false},
		{"undecodable", w(domain.EntityTask, taskA, domain.GroupTitle, `{"title":`), false},
		{"not an object", w("label", "l", "name", `"x"`), false},
		{"too large", w("label", "l", "name", `{"x":"`+strings.Repeat("a", domain.MaxGroupValue)+`"}`), false},
		{"parent not a UUID", w(domain.EntityTask, taskA, domain.GroupPosition, `{"day":"2026-12-01","parent":"p","rank":"m","postpone_count":0}`), false},
		{"own parent", w(domain.EntityTask, taskA, domain.GroupPosition, `{"day":"2026-12-01","parent":"`+taskA+`","rank":"m","postpone_count":0}`), false},
		{"link ID out of order", w(domain.EntityLink, taskB+"/"+taskA, domain.GroupLink, `{"present":true,"kind":"blocks","prereq":"`+taskA+`"}`), false},
		{"empty foreign ID", w("label", "", "name", `{"name":"x"}`), false},
		{"missing group", w(domain.EntityTask, taskA, "", `{}`), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkWrite(tt.write)
			if tt.valid && err != nil {
				t.Errorf("checkWrite() = %v, want nil", err)
			}
			if !tt.valid && err == nil {
				t.Error("checkWrite() = nil, want an error")
			}
		})
	}
}

// CheckRemoteWrite is checkWrite wrapped in ErrInvalid, naming the register but never the value.
func TestCheckRemoteWrite(t *testing.T) {
	good := GroupWrite{
		Entity: domain.EntityTask, ID: taskA, Group: domain.GroupTitle, Value: []byte(`{"title":"a"}`), Version: 1,
		Stamp: domain.Stamp{Wall: 1, Replica: replicaA},
	}
	if err := CheckRemoteWrite(good); err != nil {
		t.Fatalf("CheckRemoteWrite(valid) = %v, want nil", err)
	}
	bad := good
	bad.Value = []byte(`{"title":"","secret":"do-not-log"}`)
	err := CheckRemoteWrite(bad)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("CheckRemoteWrite(invalid) = %v, want ErrInvalid", err)
	}
	if msg := err.Error(); !strings.Contains(msg, taskA) || strings.Contains(msg, "do-not-log") {
		t.Errorf("CheckRemoteWrite error %q: want the register named and the value left out", msg)
	}
}

func TestCheckWorkerURL(t *testing.T) {
	tests := []struct {
		url string
		ok  bool
	}{
		{"https://home:7443", true},
		{"https://192.168.1.2:7443/sync", true},
		{"https://[::1]:7443", true},
		{"http://home:7443", false},
		{"HTTPS://home", true}, // the scheme is case-insensitive
		{"home:7443", false},
		{"https://", false},
		{"https://user:pw@home", false},
		{"https://home?x=1", false},
		{"https://home?", false},
		{"https://home#f", false},
		{"", false},
	}
	for _, tt := range tests {
		err := CheckWorkerURL(tt.url)
		if tt.ok != (err == nil) || (err != nil && !errors.Is(err, ErrInvalid)) {
			t.Errorf("CheckWorkerURL(%q) = %v, want ok %v", tt.url, err, tt.ok)
		}
	}
}

// A malformed batch is rejected with ErrInvalid before the store is touched (AC-16).
func TestApplyRemoteRejectsMalformedBatch(t *testing.T) {
	store := newMemStore()
	s := newService(t, store)
	bad := GroupWrite{
		Entity: domain.EntityTask, ID: taskA, Group: domain.GroupTitle, Value: []byte(`{"title":""}`), Version: 1,
		Stamp: domain.Stamp{Wall: 1, Replica: replicaA},
	}
	for _, b := range []RemoteBatch{{Source: replicaA, Writes: []GroupWrite{bad}}, {Source: "not-a-replica"}} {
		// memStore.Merge fails with ErrUnsupported: getting ErrInvalid proves the batch never reached it.
		if _, err := s.ApplyRemote(context.Background(), b); !errors.Is(err, ErrInvalid) {
			t.Errorf("ApplyRemote(%+v) = %v, want ErrInvalid", b.Source, err)
		}
	}
	if s.revision != 0 {
		t.Errorf("revision %d after rejected batches, want 0", s.revision)
	}
}

func TestSyncClient(t *testing.T) {
	if got := SyncClient(replicaA); got != ClientID("sync:"+replicaA) || len(got) > maxClientLen {
		t.Errorf("SyncClient = %q", got)
	}
}

// The stamp a replica issues above the highest stamp it accepted from a peer passes the peers'
// checkWrite in turn, unless it would be past the limit, which the store refuses to issue (r2).
func TestIssuedStampPassesCheckWrite(t *testing.T) {
	task := domain.Task{ID: taskA, Day: domain.NewDay(2026, 12, 1), Rank: "m", Title: "a"}
	floor := domain.Stamp{Wall: domain.MaxStampWall, Counter: math.MaxUint32 - 1, Replica: replicaA}
	w := GroupWrite{Entity: domain.EntityTask, ID: taskA, Group: domain.GroupTitle, Value: domain.TaskGroupsV1(task, true)[domain.GroupTitle], Version: 1, Stamp: floor}
	if err := checkWrite(w); err != nil {
		t.Fatalf("fixture: the floor write is rejected: %v", err)
	}
	_, w.Stamp = domain.NewHLC(replicaA, domain.Stamp{}).TickAbove(now, floor)
	if err := checkWrite(w); err != nil {
		t.Errorf("the stamp issued above %+v (%+v) fails a peer's checkWrite: %v", floor, w.Stamp, err)
	}
}
