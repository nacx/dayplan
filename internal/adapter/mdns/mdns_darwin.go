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

//go:build darwin && cgo

package mdns

import (
	"context"
	"os"
	"time"
)

// Advertise registers s with the system responder until stop is called or ctx ends.
func (r *Responder) Advertise(_ context.Context, _ Service) (func(), error) {
	return nil, ErrUnsupported
}

// Browse looks for workers for up to timeout and returns those found, resolved.
func (r *Responder) Browse(_ context.Context, _ time.Duration) ([]Found, error) {
	return nil, ErrUnsupported
}

// Discover returns the URLs of the workers advertising fingerprint.
func (r *Responder) Discover(_ context.Context, _ string) ([]string, error) {
	return nil, ErrUnsupported
}

// LocalHostName is the Mac's Bonjour host name (without ".local").
func (r *Responder) LocalHostName() string {
	h, _ := os.Hostname()
	return h
}

// ComputerName is the Mac's user-visible name.
func (r *Responder) ComputerName() string { return r.LocalHostName() }
