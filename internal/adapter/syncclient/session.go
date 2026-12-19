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
	"errors"
	"net"
	"net/url"
	"sync"
	"time"

	"connectrpc.com/connect"

	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/core"
)

// Per-call limits.
const (
	callTimeout  = 60 * time.Second // a Push or a Pull
	maxReadBytes = 16 << 20         // a Pull page: at most 4 MiB of values plus routing fields
)

// class is how the client reacts to an error from the worker (design: Error handling).
type class int

const (
	// classOffline: retry with backoff (transport errors, the worker unavailable or failing).
	classOffline class = iota
	// classUnauthorized: the device token was rejected; stop until a new pairing.
	classUnauthorized
	// classRejected: the worker refused a record of a push as invalid.
	classRejected
	// classCanceled: the client is stopping or the pairing changed; not an error.
	classCanceled
)

// classify maps an error of a call to the worker to the client's reaction.
func classify(err error) class {
	if errors.Is(err, context.Canceled) {
		return classCanceled
	}
	var cerr *connect.Error
	if errors.As(err, &cerr) {
		switch cerr.Code() {
		case connect.CodeUnauthenticated:
			return classUnauthorized
		case connect.CodeInvalidArgument:
			return classRejected
		case connect.CodeCanceled:
			if errors.Is(err, context.Canceled) {
				return classCanceled
			}
		}
	}
	return classOffline
}

// session is the client's connection to the worker of one pairing: a generated client per URL
// sharing one pinned transport, and the URL that last answered, tried first.
type session struct {
	pairing core.Pairing
	clients []syncv1connect.SyncServiceClient

	mu        sync.Mutex
	preferred int
}

// newSession returns a session for p: calls carry its token and pin its fingerprint.
func newSession(p core.Pairing) *session {
	hc := PinnedHTTPClient(p.Fingerprint)
	s := &session{pairing: p}
	for _, u := range p.URLs {
		s.clients = append(s.clients, syncv1connect.NewSyncServiceClient(hc, u,
			connect.WithInterceptors(Bearer(p.Token)), connect.WithReadMaxBytes(maxReadBytes)))
	}
	return s
}

// url is the URL that last answered, else the first.
func (s *session) url() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pairing.URLs[s.preferred]
}

// call runs fn against each URL, the one that last answered first, moving on after an
// offline-class error, and returns the last error. Each attempt gets timeout (none when 0).
func (s *session) call(ctx context.Context, timeout time.Duration, fn func(context.Context, syncv1connect.SyncServiceClient) error) error {
	s.mu.Lock()
	first := s.preferred
	s.mu.Unlock()
	var err error
	for k := range s.clients {
		i := (first + k) % len(s.clients)
		err = func() error {
			cctx := ctx
			if timeout > 0 {
				var cancel context.CancelFunc
				cctx, cancel = context.WithTimeout(ctx, timeout)
				defer cancel()
			}
			return fn(cctx, s.clients[i])
		}()
		if err == nil || classify(err) != classOffline {
			s.mu.Lock()
			s.preferred = i // it answered
			s.mu.Unlock()
			return err
		}
		if ctx.Err() != nil {
			return err
		}
	}
	return err
}

// describe is a transport error for status and logs, without Connect's code prefix or URLs'
// query strings.
func describe(err error) string {
	var (
		cerr  *connect.Error
		uerr  *url.Error
		operr *net.OpError
	)
	switch {
	case errors.Is(err, ErrFingerprint):
		return "certificate fingerprint mismatch"
	case errors.As(err, &operr):
		return "worker unreachable: " + operr.Err.Error()
	case errors.As(err, &uerr):
		return "worker unreachable: " + uerr.Err.Error()
	case errors.As(err, &cerr) && cerr.Code() == connect.CodeUnavailable:
		return "worker unreachable: " + cerr.Message()
	case errors.As(err, &cerr):
		return cerr.Code().String() + ": " + cerr.Message()
	}
	return err.Error()
}
