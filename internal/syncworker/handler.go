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
	"net/http"
	"strings"

	"connectrpc.com/connect"
	"connectrpc.com/validate"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
)

// server implements syncv1connect.SyncServiceHandler on top of a Worker.
type server struct {
	w *Worker
}

var _ syncv1connect.SyncServiceHandler = (*server)(nil)

// Handler returns the SyncService handler and its mount path. The Connect handler (with the
// validate interceptor and connect.WithReadMaxBytes(MaxReadBytes)) is wrapped by requireToken,
// which checks the Bearer token from the request header before the body is read; Pair is the
// only procedure it lets through without a token, with its body capped at 4 KiB.
func (w *Worker) Handler() (string, http.Handler) {
	path, h := syncv1connect.NewSyncServiceHandler(&server{w: w},
		connect.WithInterceptors(validate.NewInterceptor()),
		connect.WithReadMaxBytes(MaxReadBytes))
	return path, w.requireToken(h)
}

// maxPairBytes caps a Pair request body: it needs no token, so an unauthenticated caller can't
// make the worker read more than this.
const maxPairBytes = 4 << 10

// deviceKey is the context key of the authenticated device.
type deviceKey struct{}

// caller is the authenticated device of a request.
type caller struct {
	id    string
	token string
}

// requireToken checks the request's Bearer token before the Connect handler reads the body, so an
// unauthenticated caller gets UNAUTHENTICATED (never validation details) whatever it sent. Pair
// is the only procedure that passes without a token, with its body capped at maxPairBytes.
func (w *Worker) requireToken(next http.Handler) http.Handler {
	errw := connect.NewErrorWriter()
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == syncv1connect.SyncServicePairProcedure {
			r.Body = http.MaxBytesReader(rw, r.Body, maxPairBytes)
			next.ServeHTTP(rw, r)
			return
		}
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			_ = errw.Write(rw, r, connect.NewError(connect.CodeUnauthenticated, ErrUnauthenticated))
			return
		}
		id, err := w.authenticate(r.Context(), token)
		if err != nil {
			_ = errw.Write(rw, r, w.toConnectError(err))
			return
		}
		next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), deviceKey{}, caller{id: id, token: token})))
	})
}

// toConnectError maps the worker's errors to Connect codes. Pairing refusals carry only
// ErrPairingRefused's message, so every cause looks the same; unknown errors are logged and
// become INTERNAL.
func (w *Worker) toConnectError(err error) error {
	switch {
	case errors.Is(err, ErrInvalid):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, ErrUnauthenticated):
		return connect.NewError(connect.CodeUnauthenticated, ErrUnauthenticated)
	case errors.Is(err, ErrPairingRefused):
		return connect.NewError(connect.CodePermissionDenied, ErrPairingRefused)
	case errors.Is(err, ErrNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, ErrRegistered):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}
	w.opts.log.Error("sync request failed", "error", err)
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}

func unimplemented() error { return connect.NewError(connect.CodeUnimplemented, errNotImplemented) }

// Push implements syncv1connect.SyncServiceHandler.
func (s *server) Push(context.Context, *connect.Request[syncv1.PushRequest]) (*connect.Response[syncv1.PushResponse], error) {
	return nil, unimplemented()
}

// Pull implements syncv1connect.SyncServiceHandler.
func (s *server) Pull(context.Context, *connect.Request[syncv1.PullRequest]) (*connect.Response[syncv1.PullResponse], error) {
	return nil, unimplemented()
}

// Watch implements syncv1connect.SyncServiceHandler.
func (s *server) Watch(context.Context, *connect.Request[syncv1.WatchRequest], *connect.ServerStream[syncv1.WatchResponse]) error {
	return unimplemented()
}

// CreatePairingCode implements syncv1connect.SyncServiceHandler.
func (s *server) CreatePairingCode(context.Context, *connect.Request[syncv1.CreatePairingCodeRequest]) (*connect.Response[syncv1.CreatePairingCodeResponse], error) {
	return nil, unimplemented()
}

// Pair implements syncv1connect.SyncServiceHandler.
func (s *server) Pair(context.Context, *connect.Request[syncv1.PairRequest]) (*connect.Response[syncv1.PairResponse], error) {
	return nil, unimplemented()
}
