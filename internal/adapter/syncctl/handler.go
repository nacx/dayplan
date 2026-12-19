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

package syncctl

import (
	"context"
	"errors"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
	"google.golang.org/protobuf/types/known/timestamppb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/synchub"
	"github.com/nacx/dayplan/internal/synclink"
)

// server serves SyncControlService over a Controller.
type server struct {
	dayplanv1connect.UnimplementedSyncControlServiceHandler
	c *Controller
}

var _ dayplanv1connect.SyncControlServiceHandler = (*server)(nil)

// NewHandler returns the path prefix and HTTP handler serving SyncControlService over c,
// validating requests against the proto constraints. main mounts it beside the planner API on
// the webview's asset server only, never on the network.
func NewHandler(c *Controller) (string, http.Handler) {
	return dayplanv1connect.NewSyncControlServiceHandler(&server{c: c},
		connect.WithInterceptors(validate.NewInterceptor()))
}

// GetSyncStatus implements dayplanv1connect.SyncControlServiceHandler.
func (s *server) GetSyncStatus(ctx context.Context, _ *connect.Request[dayplanv1.GetSyncStatusRequest]) (*connect.Response[dayplanv1.GetSyncStatusResponse], error) {
	st, err := s.c.Status(ctx)
	if err != nil {
		return nil, s.toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.GetSyncStatusResponse{Status: statusToProto(st)}), nil
}

// WatchSyncStatus implements dayplanv1connect.SyncControlServiceHandler.
func (s *server) WatchSyncStatus(ctx context.Context, _ *connect.Request[dayplanv1.WatchSyncStatusRequest], stream *connect.ServerStream[dayplanv1.WatchSyncStatusResponse]) error {
	for st := range s.c.WatchStatus(ctx) {
		if err := stream.Send(&dayplanv1.WatchSyncStatusResponse{Status: statusToProto(st)}); err != nil {
			return err
		}
	}
	return nil
}

// BecomeHub implements dayplanv1connect.SyncControlServiceHandler.
func (s *server) BecomeHub(ctx context.Context, _ *connect.Request[dayplanv1.BecomeHubRequest]) (*connect.Response[dayplanv1.BecomeHubResponse], error) {
	st, err := s.c.BecomeHub(ctx)
	if err != nil {
		return nil, s.toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.BecomeHubResponse{Status: statusToProto(st)}), nil
}

// JoinWorker implements dayplanv1connect.SyncControlServiceHandler.
func (s *server) JoinWorker(ctx context.Context, req *connect.Request[dayplanv1.JoinWorkerRequest]) (*connect.Response[dayplanv1.JoinWorkerResponse], error) {
	st, err := s.c.Join(ctx, req.Msg.GetLink())
	if err != nil {
		return nil, s.toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.JoinWorkerResponse{Status: statusToProto(st)}), nil
}

// CreatePairingLink implements dayplanv1connect.SyncControlServiceHandler.
func (s *server) CreatePairingLink(ctx context.Context, _ *connect.Request[dayplanv1.CreatePairingLinkRequest]) (*connect.Response[dayplanv1.CreatePairingLinkResponse], error) {
	l, err := s.c.CreatePairingLink(ctx)
	if err != nil {
		return nil, s.toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.CreatePairingLinkResponse{
		Link:            l.Link,
		ExpiresAt:       timestamp(l.ExpiresAt),
		Addresses:       l.Addresses,
		LanAddressFound: l.LANAddressFound,
	}), nil
}

// toConnectError maps the controller's errors to Connect codes; unknown errors are logged and
// become INTERNAL.
func (s *server) toConnectError(err error) error {
	switch {
	case errors.Is(err, ErrRole), errors.Is(err, ErrThisDevice), errors.Is(err, ErrNotServing), errors.Is(err, syncclient.ErrNotPaired),
		errors.Is(err, core.ErrHub), errors.Is(err, core.ErrPrecondition):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, ErrInvalid), errors.Is(err, synclink.ErrInvalid), errors.Is(err, core.ErrInvalid):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, syncclient.ErrCodeRefused):
		return connect.NewError(connect.CodePermissionDenied, err)
	case errors.Is(err, syncclient.ErrUnreachable), errors.Is(err, syncclient.ErrFingerprint):
		return connect.NewError(connect.CodeUnavailable, err)
	case errors.Is(err, synchub.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, context.Canceled):
		return connect.NewError(connect.CodeCanceled, err)
	}
	s.c.cfg.log.Error("sync control failed", "error", err)
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}

// statusToProto maps a status.
func statusToProto(s Status) *dayplanv1.SyncStatus {
	p := &dayplanv1.SyncStatus{
		Role:           roleToProto(s.Role),
		State:          stateToProto(s.State),
		LastSuccessAt:  timestamp(s.LastSuccess),
		PairedAt:       timestamp(s.PairedAt),
		FailingSince:   timestamp(s.FailingSince),
		PendingChanges: int32(min(s.Pending, 1<<31-1)), //nolint:gosec // clamped to the int32 range
		LastError:      s.LastError,
		Attention:      s.Attention,
		HasKey:         s.HasKey,
	}
	if h := s.Hub; h != nil {
		p.Hub = &dayplanv1.HubStatus{
			Port:            int32(h.Port), //nolint:gosec // a port, 1024..65535 (validated when stored)
			Serving:         h.Serving,
			Stopped:         h.Stopped,
			ListenError:     h.ListenError,
			ManualAddresses: h.Addresses,
			Fingerprint:     h.Fingerprint,
			Advertising:     h.Advertising,
			DiscoveryError:  h.DiscoveryError,
		}
	}
	return p
}

func roleToProto(r Role) dayplanv1.SyncRole {
	switch r {
	case RoleHub:
		return dayplanv1.SyncRole_SYNC_ROLE_HUB
	case RoleJoined:
		return dayplanv1.SyncRole_SYNC_ROLE_JOINED
	}
	return dayplanv1.SyncRole_SYNC_ROLE_OFF
}

func stateToProto(s syncclient.State) dayplanv1.SyncState {
	switch s {
	case syncclient.StateSyncing:
		return dayplanv1.SyncState_SYNC_STATE_SYNCING
	case syncclient.StateOffline:
		return dayplanv1.SyncState_SYNC_STATE_OFFLINE
	case syncclient.StateUnauthorized:
		return dayplanv1.SyncState_SYNC_STATE_UNAUTHORIZED
	}
	return dayplanv1.SyncState_SYNC_STATE_UNPAIRED
}

// timestamp is t as a proto timestamp, nil for the zero time.
func timestamp(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}
