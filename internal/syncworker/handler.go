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
	"fmt"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/domain"
)

// server implements syncv1connect.SyncServiceHandler on top of a Worker.
type server struct {
	w *Worker
}

var _ syncv1connect.SyncServiceHandler = (*server)(nil)

// Handler returns the SyncService handler and its mount path. The Connect handler (with the
// validate interceptor and connect.WithReadMaxBytes(MaxReadBytes)) is wrapped by requireToken,
// which checks the Bearer token from the request header before the body is read; Pair is the
// only procedure it lets through without a token, to a handler whose read limit is
// maxPairBytes.
func (w *Worker) Handler() (string, http.Handler) {
	srv := &server{w: w}
	path, h := syncv1connect.NewSyncServiceHandler(srv,
		connect.WithInterceptors(validate.NewInterceptor()),
		connect.WithReadMaxBytes(MaxReadBytes))
	_, pair := syncv1connect.NewSyncServiceHandler(srv,
		connect.WithInterceptors(validate.NewInterceptor()),
		connect.WithReadMaxBytes(maxPairBytes))
	return path, w.requireToken(h, pair)
}

// maxPairBytes caps a Pair request, which needs no token, so an unauthenticated caller can't make
// the worker read or decode more than this: the wire body is capped (http.MaxBytesReader), and so
// is the decoded message (connect.WithReadMaxBytes, which also bounds a gzip body's expansion).
// Both answer RESOURCE_EXHAUSTED.
const maxPairBytes = 4 << 10

// deviceKey is the context key of the authenticated device.
type deviceKey struct{}

// caller is the authenticated device of a request.
type caller struct {
	id    string
	token string
}

// callerFrom returns the request's authenticated device, set by requireToken.
func callerFrom(ctx context.Context) (caller, bool) {
	c, ok := ctx.Value(deviceKey{}).(caller)
	return c, ok
}

// requireToken checks the request's Bearer token before the Connect handler reads the body, so an
// unauthenticated caller gets UNAUTHENTICATED (never validation details) whatever it sent. Pair
// is the only procedure that passes without a token, to pair: a handler built with a read limit
// of maxPairBytes, with the wire body capped at the same size.
func (w *Worker) requireToken(next, pair http.Handler) http.Handler {
	errw := connect.NewErrorWriter()
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == syncv1connect.SyncServicePairProcedure {
			r.Body = http.MaxBytesReader(rw, r.Body, maxPairBytes)
			pair.ServeHTTP(rw, r)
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
		w.touch(r.Context(), id)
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

// Push implements syncv1connect.SyncServiceHandler.
func (s *server) Push(ctx context.Context, req *connect.Request[syncv1.PushRequest]) (*connect.Response[syncv1.PushResponse], error) {
	if size := proto.Size(req.Msg); size > MaxPushBytes {
		return nil, connect.NewError(connect.CodeInvalidArgument,
			fmt.Errorf("%w: push request is %d bytes, over %d", ErrInvalid, size, MaxPushBytes))
	}
	rs := make([]Record, len(req.Msg.GetRecords()))
	for i, r := range req.Msg.GetRecords() {
		rs[i] = recordFromProto(r)
	}
	head, err := s.w.Push(ctx, rs)
	if err != nil {
		return nil, s.w.toConnectError(err)
	}
	return connect.NewResponse(&syncv1.PushResponse{HeadSeq: head}), nil
}

// Pull implements syncv1connect.SyncServiceHandler.
func (s *server) Pull(ctx context.Context, req *connect.Request[syncv1.PullRequest]) (*connect.Response[syncv1.PullResponse], error) {
	page, err := s.w.Pull(ctx, req.Msg.GetAfterSeq(), int(req.Msg.GetPageSize()))
	if err != nil {
		return nil, s.w.toConnectError(err)
	}
	resp := &syncv1.PullResponse{Records: make([]*syncv1.Record, len(page.Records)), NextSeq: page.Next, More: page.More}
	for i, r := range page.Records {
		resp.Records[i] = recordToProto(r)
	}
	return connect.NewResponse(resp), nil
}

// recordFromProto maps a pushed record; Push validates it (and ignores its seq).
func recordFromProto(r *syncv1.Record) Record {
	return Record{
		Entity:  domain.Entity(r.GetEntity()),
		ID:      r.GetEntityId(),
		Group:   domain.Group(r.GetGroup()),
		Stamp:   domain.Stamp{Wall: r.GetStamp().GetWallMs(), Counter: r.GetStamp().GetCounter(), Replica: r.GetStamp().GetReplica()},
		Version: int(r.GetSchemaVersion()),
		KeyID:   r.GetKeyId(),
		Value:   r.GetValue(),
	}
}

// recordToProto maps a stored record. Version came from an int32 on push and is range-checked
// when read back (scanRecord).
func recordToProto(r Record) *syncv1.Record {
	return &syncv1.Record{
		Entity:        string(r.Entity),
		EntityId:      r.ID,
		Group:         string(r.Group),
		Stamp:         &syncv1.Stamp{WallMs: r.Stamp.Wall, Counter: r.Stamp.Counter, Replica: r.Stamp.Replica},
		SchemaVersion: int32(r.Version), //nolint:gosec // scanRecord checked it fits in int32
		KeyId:         r.KeyID,
		Value:         r.Value,
		Seq:           r.Seq,
	}
}

// Watch implements syncv1connect.SyncServiceHandler. It registers for new heads before reading
// the current one, so no push between the two is missed; it sends the opening head, every newer
// head, and a heartbeat each interval, re-checking the stream's token then: a revoked device's
// stream ends UNAUTHENTICATED at the next heartbeat.
func (s *server) Watch(ctx context.Context, _ *connect.Request[syncv1.WatchRequest], stream *connect.ServerStream[syncv1.WatchResponse]) error {
	c, ok := callerFrom(ctx)
	if !ok {
		return connect.NewError(connect.CodeUnauthenticated, ErrUnauthenticated)
	}
	heads, stop := s.w.heads.watch()
	defer stop()
	last, err := headSeq(ctx, s.w.db)
	if err != nil {
		return s.w.toConnectError(err)
	}
	if err := stream.Send(&syncv1.WatchResponse{HeadSeq: last}); err != nil {
		return err
	}
	tick := time.NewTicker(s.w.opts.heartbeat)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case head := <-heads:
			if head <= last {
				continue
			}
			last = head
			if err := stream.Send(&syncv1.WatchResponse{HeadSeq: head}); err != nil {
				return err
			}
		case <-tick.C:
			if _, err := s.w.authenticate(ctx, c.token); err != nil {
				return s.w.toConnectError(err)
			}
			s.w.touch(ctx, c.id) // a device that only watches is still seen
			head, err := headSeq(ctx, s.w.db)
			if err != nil {
				return s.w.toConnectError(err)
			}
			last = max(last, head)
			if err := stream.Send(&syncv1.WatchResponse{HeadSeq: head, Heartbeat: true}); err != nil {
				return err
			}
		}
	}
}

// CreatePairingCode implements syncv1connect.SyncServiceHandler.
func (s *server) CreatePairingCode(ctx context.Context, _ *connect.Request[syncv1.CreatePairingCodeRequest]) (*connect.Response[syncv1.CreatePairingCodeResponse], error) {
	code, expires, err := s.w.CreatePairingCode(ctx)
	if err != nil {
		return nil, s.w.toConnectError(err)
	}
	return connect.NewResponse(&syncv1.CreatePairingCodeResponse{Code: code, ExpiresAt: timestamppb.New(expires)}), nil
}

// Pair implements syncv1connect.SyncServiceHandler.
func (s *server) Pair(ctx context.Context, req *connect.Request[syncv1.PairRequest]) (*connect.Response[syncv1.PairResponse], error) {
	d, token, err := s.w.Pair(ctx, req.Msg.GetCode(), req.Msg.GetDeviceName())
	if err != nil {
		return nil, s.w.toConnectError(err)
	}
	return connect.NewResponse(&syncv1.PairResponse{DeviceId: d.ID, DeviceToken: token}), nil
}
