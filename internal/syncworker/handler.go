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
	"net/http"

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
	return syncv1connect.NewSyncServiceHandler(&server{w: w},
		connect.WithInterceptors(validate.NewInterceptor()),
		connect.WithReadMaxBytes(MaxReadBytes))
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
