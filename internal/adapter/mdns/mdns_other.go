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

//go:build !darwin || !cgo

package mdns

import (
	"context"
	"net/url"
	"os"
	"time"
)

// Advertise is unsupported off macOS.
func (r *Responder) Advertise(ctx context.Context, s Service) (func(), error) {
	return nil, ErrUnsupported
}

// Browse is unsupported off macOS.
func (r *Responder) Browse(ctx context.Context, timeout time.Duration) ([]Found, error) {
	return nil, ErrUnsupported
}

// Discover is unsupported off macOS.
func (r *Responder) Discover(ctx context.Context, fingerprint string) ([]string, error) {
	return nil, ErrUnsupported
}

// LocalHostName is the host name, without a domain.
func (r *Responder) LocalHostName() string {
	h, _ := os.Hostname()
	if u, err := url.Parse("//" + h); err == nil && u.Hostname() != "" {
		h = u.Hostname()
	}
	return h
}

// ComputerName is the host name.
func (r *Responder) ComputerName() string { return r.LocalHostName() }
