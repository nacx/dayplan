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

package domain

import (
	"testing"
	"time"
)

func TestDay(t *testing.T) {
	d := NewDay(2026, time.December, 31)
	if got := d.AddDays(1).String(); got != "2027-01-01" {
		t.Errorf("AddDays(1) = %s", got)
	}
	if got := d.AddDays(-31).String(); got != "2026-11-30" {
		t.Errorf("AddDays(-31) = %s", got)
	}
	p, err := ParseDay("2026-12-31")
	if err != nil || p != d {
		t.Errorf("ParseDay = %v, %v", p, err)
	}
	if _, err := ParseDay("31/12/2026"); err == nil {
		t.Error("ParseDay accepted a bad format")
	}
	if !d.Before(d.AddDays(1)) || !d.After(d.AddDays(-1)) || d.Compare(d) != 0 {
		t.Error("ordering is wrong")
	}
	if !(Day{}).IsZero() || d.IsZero() {
		t.Error("IsZero is wrong")
	}
}

func TestTaskInRange(t *testing.T) {
	from, to := NewDay(2026, 12, 1), NewDay(2026, 12, 7)
	tests := []struct {
		name string
		task Task
		want bool
	}{
		{"inside", Task{Day: from.AddDays(2)}, true},
		{"after range", Task{Day: to.AddDays(1)}, false},
		{"unfinished before range carries over", Task{Day: from.AddDays(-3)}, true},
		{"done before range", Task{Day: from.AddDays(-3), Phase: PhaseDone}, false},
		{"done inside", Task{Day: to, Phase: PhaseDone}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.task.InRange(from, to); got != tt.want {
				t.Errorf("InRange = %v, want %v", got, tt.want)
			}
		})
	}
}
