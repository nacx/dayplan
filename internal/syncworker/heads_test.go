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

package syncworker

import "testing"

func TestHeadsCoalesceToTheLatestValue(t *testing.T) {
	var h heads
	ch, stop := h.watch()
	defer stop()
	for head := uint64(1); head <= 100; head++ {
		h.publish(head) // never blocks, though nobody reads
	}
	if got := <-ch; got != 100 {
		t.Fatalf("watcher got %d, want the latest head 100", got)
	}
	select {
	case got := <-ch:
		t.Fatalf("watcher got a second value %d after the burst", got)
	default:
	}
}

func TestHeadsFanOutAndUnregister(t *testing.T) {
	var h heads
	a, stopA := h.watch()
	b, stopB := h.watch()
	defer stopB()
	h.publish(7)
	if got := <-a; got != 7 {
		t.Fatalf("a got %d, want 7", got)
	}
	if got := <-b; got != 7 {
		t.Fatalf("b got %d, want 7", got)
	}
	stopA()
	h.publish(8)
	select {
	case got := <-a:
		t.Fatalf("an unregistered watcher got %d", got)
	default:
	}
	if got := <-b; got != 8 {
		t.Fatalf("b got %d, want 8", got)
	}
}
