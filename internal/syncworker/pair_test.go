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

import (
	"context"
	"errors"
	"testing"
)

func TestNormalizeCode(t *testing.T) {
	tests := []struct{ in, want string }{
		{"ABCDEFGHIJKLMNOPQRSTUVWXYZ", "ABCDEFGHIJKLMNOPQRSTUVWXYZ"},
		{"abcd-efgh-ijkl-mnop-qrst-uvwx-yz", "ABCDEFGHIJKLMNOPQRSTUVWXYZ"},
		{" abcd efgh\tijkl ", "ABCDEFGHIJKL"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := normalizeCode(tt.in); got != tt.want {
			t.Errorf("normalizeCode(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestNewCodeShape(t *testing.T) {
	code, err := newCode()
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 26 || normalizeCode(code) != code {
		t.Fatalf("newCode() = %q, want 26 uppercase base32 characters", code)
	}
}

func TestSixthPairingCodeEvictsTheOldest(t *testing.T) {
	ctx := context.Background()
	w := openWorker(t, t.TempDir())
	var codes []string
	for range MaxPairingCodes + 1 {
		code, _, err := w.CreatePairingCode(ctx)
		if err != nil {
			t.Fatal(err)
		}
		codes = append(codes, code)
	}
	if _, _, err := w.Pair(ctx, codes[0], "old"); !errors.Is(err, ErrPairingRefused) {
		t.Fatalf("Pair(oldest) = %v, want ErrPairingRefused", err)
	}
	for _, code := range codes[1:] {
		if _, _, err := w.Pair(ctx, code, "new"); err != nil {
			t.Fatalf("Pair(%s) = %v", code, err)
		}
	}
}

func TestSetupCodeOnlyWhileUnregistered(t *testing.T) {
	ctx := context.Background()
	w := openWorker(t, t.TempDir())
	first, err := w.SetupCode(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := w.SetupCode(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.Pair(ctx, first, "replaced"); !errors.Is(err, ErrPairingRefused) {
		t.Fatalf("Pair(replaced setup code) = %v, want ErrPairingRefused", err)
	}
	d, _, err := w.Pair(ctx, second, "first device")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.SetupCode(ctx); !errors.Is(err, ErrRegistered) {
		t.Fatalf("SetupCode() while registered = %v, want ErrRegistered", err)
	}
	if err := w.Revoke(ctx, d.ID); err != nil {
		t.Fatal(err)
	}
	again, err := w.SetupCode(ctx)
	if err != nil {
		t.Fatalf("SetupCode() after the last device was revoked = %v", err)
	}
	if _, _, err := w.Pair(ctx, again, "back"); err != nil {
		t.Fatalf("Pair(new setup code) = %v", err)
	}
}

// A setup code issued while unregistered stops pairing once another device registers.
func TestSetupCodeRefusedOnceRegistered(t *testing.T) {
	ctx := context.Background()
	w := openWorker(t, t.TempDir())
	code, err := w.SetupCode(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.RegisterDevice(ctx, "hub"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.Pair(ctx, code, "late"); !errors.Is(err, ErrPairingRefused) {
		t.Fatalf("Pair(setup code) while registered = %v, want ErrPairingRefused", err)
	}
}

func TestPairKeepsTheCodeOnABadName(t *testing.T) {
	ctx := context.Background()
	w := openWorker(t, t.TempDir())
	code, _, err := w.CreatePairingCode(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.Pair(ctx, code, "bad\nname"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Pair(bad name) = %v, want ErrInvalid", err)
	}
	if _, _, err := w.Pair(ctx, code, "good name"); err != nil {
		t.Fatalf("Pair() after a bad name = %v", err)
	}
}
