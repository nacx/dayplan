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
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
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
// sharing one pinned transport, tried in the order of ADR 0030 (ADR 0036): the URL that last
// answered, then the workers mDNS finds with the pinned fingerprint, then the pairing's URLs.
type session struct {
	pairing  core.Pairing
	hc       *http.Client
	discover Discoverer
	log      *slog.Logger

	mu        sync.Mutex
	clients   map[string]syncv1connect.SyncServiceClient
	preferred string // the URL that last answered (persisted as SyncProgress.LastURL)
	found     string // the last discovered URL that answered, logged once per change
}

// maxDiscovered caps the discovered URLs one call tries: discovery answers are untrusted (anyone
// on the network can advertise the pinned fingerprint), so they can't hold the pairing's own
// URLs back for long.
const maxDiscovered = 4

// newSession returns a session for p: calls carry its token and pin its fingerprint. last is the
// URL that last answered ("" for none: the first of p's), and d, when not nil, finds the worker
// on the local network when it fails.
func newSession(p core.Pairing, last string, d Discoverer, log *slog.Logger) *session {
	if last == "" {
		last = p.URLs[0]
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &session{
		pairing: p, hc: PinnedHTTPClient(p.Fingerprint), discover: d, log: log,
		clients: map[string]syncv1connect.SyncServiceClient{}, preferred: last,
	}
}

// client returns the generated client for u.
func (s *session) client(u string) syncv1connect.SyncServiceClient {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.clients[u]
	if !ok {
		c = syncv1connect.NewSyncServiceClient(s.hc, u,
			connect.WithInterceptors(Bearer(s.pairing.Token)), connect.WithReadMaxBytes(maxReadBytes))
		s.clients[u] = c
	}
	return c
}

// url is the URL that last answered, else the first to try.
func (s *session) url() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.preferred
}

// call runs fn against the URL that last answered; after an offline-class error, against the
// workers discovery finds with the pairing's fingerprint (bounded by DiscoveryTimeout), then
// against the pairing's URLs in order, each URL at most once. It returns the last error. Each
// attempt gets timeout (none when 0). A URL whose answer isn't offline-class becomes the
// preferred one.
func (s *session) call(ctx context.Context, timeout time.Duration, fn func(context.Context, syncv1connect.SyncServiceClient) error) error {
	tried := map[string]bool{}
	var err error
	attempt := func(u string) bool {
		if tried[u] {
			return false
		}
		tried[u] = true
		err = func() error {
			cctx := ctx
			if timeout > 0 {
				var cancel context.CancelFunc
				cctx, cancel = context.WithTimeout(ctx, timeout)
				defer cancel()
			}
			return fn(cctx, s.client(u))
		}()
		if err == nil || classify(err) != classOffline || errors.Is(err, errDropped) {
			s.mu.Lock()
			s.preferred = u // it answered
			s.mu.Unlock()
			return true
		}
		return ctx.Err() != nil
	}
	if attempt(s.url()) {
		return err
	}
	if s.discover != nil {
		dctx, cancel := context.WithTimeout(ctx, DiscoveryTimeout)
		found, derr := s.discover.Discover(dctx, s.pairing.Fingerprint)
		cancel()
		tries := 0
		for _, u := range found {
			if derr != nil || tries == maxDiscovered {
				break
			}
			u = strings.TrimRight(u, "/")
			if tried[u] {
				continue
			}
			tries++
			if attempt(u) {
				s.foundAt(u)
				return err
			}
		}
	}
	for _, u := range s.pairing.URLs {
		if attempt(u) {
			return err
		}
	}
	return err
}

// foundAt logs a worker found on the local network that answered, once per address.
func (s *session) foundAt(u string) {
	s.mu.Lock()
	changed := s.found != u
	s.found = u
	s.mu.Unlock()
	if changed {
		s.log.Info("sync worker found on the local network", "worker", u)
	}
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
