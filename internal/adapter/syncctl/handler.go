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
	"encoding/base64"
	"errors"
	"net/http"
	"slices"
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

// Device list paging.
const (
	defaultDevicePage = 50
	maxDevicePage     = 100
)

// ListSyncDevices implements dayplanv1connect.SyncControlServiceHandler. A page token is the
// base64url ID of the previous page's last device.
func (s *server) ListSyncDevices(ctx context.Context, req *connect.Request[dayplanv1.ListSyncDevicesRequest]) (*connect.Response[dayplanv1.ListSyncDevicesResponse], error) {
	size := int(req.Msg.GetPageSize())
	switch {
	case size == 0:
		size = defaultDevicePage
	case size > maxDevicePage:
		size = maxDevicePage
	}
	start := 0
	ds, err := s.c.Devices(ctx)
	if err != nil {
		return nil, s.toConnectError(err)
	}
	if tok := req.Msg.GetPageToken(); tok != "" {
		b, err := base64.RawURLEncoding.DecodeString(tok)
		i := slices.IndexFunc(ds, func(d Device) bool { return d.ID == string(b) })
		if err != nil || i < 0 {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid page token"))
		}
		start = i + 1
	}
	end := min(start+size, len(ds))
	res := &dayplanv1.ListSyncDevicesResponse{}
	for _, d := range ds[start:end] {
		res.Devices = append(res.Devices, &dayplanv1.SyncDevice{
			DeviceId:   d.ID,
			Name:       d.Name,
			PairedAt:   timestamp(d.PairedAt),
			LastSeenAt: timestamp(d.LastSeen),
			ThisDevice: d.ThisDevice,
		})
	}
	if end < len(ds) {
		res.NextPageToken = base64.RawURLEncoding.EncodeToString([]byte(ds[end-1].ID))
	}
	return connect.NewResponse(res), nil
}

// RevokeSyncDevice implements dayplanv1connect.SyncControlServiceHandler.
func (s *server) RevokeSyncDevice(ctx context.Context, req *connect.Request[dayplanv1.RevokeSyncDeviceRequest]) (*connect.Response[dayplanv1.RevokeSyncDeviceResponse], error) {
	if err := s.c.Revoke(ctx, req.Msg.GetDeviceId()); err != nil {
		return nil, s.toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.RevokeSyncDeviceResponse{}), nil
}

// SetHubPort implements dayplanv1connect.SyncControlServiceHandler.
func (s *server) SetHubPort(ctx context.Context, req *connect.Request[dayplanv1.SetHubPortRequest]) (*connect.Response[dayplanv1.SetHubPortResponse], error) {
	st, err := s.c.SetPort(ctx, int(req.Msg.GetPort()))
	if err != nil {
		return nil, s.toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.SetHubPortResponse{Status: statusToProto(st)}), nil
}

// SetHubAddresses implements dayplanv1connect.SyncControlServiceHandler.
func (s *server) SetHubAddresses(ctx context.Context, req *connect.Request[dayplanv1.SetHubAddressesRequest]) (*connect.Response[dayplanv1.SetHubAddressesResponse], error) {
	st, err := s.c.SetAddresses(ctx, req.Msg.GetAddresses())
	if err != nil {
		return nil, s.toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.SetHubAddressesResponse{Status: statusToProto(st)}), nil
}

// StopHub implements dayplanv1connect.SyncControlServiceHandler.
func (s *server) StopHub(ctx context.Context, _ *connect.Request[dayplanv1.StopHubRequest]) (*connect.Response[dayplanv1.StopHubResponse], error) {
	st, err := s.c.StopHub(ctx)
	if err != nil {
		return nil, s.toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.StopHubResponse{Status: statusToProto(st)}), nil
}

// StartHub implements dayplanv1connect.SyncControlServiceHandler.
func (s *server) StartHub(ctx context.Context, _ *connect.Request[dayplanv1.StartHubRequest]) (*connect.Response[dayplanv1.StartHubResponse], error) {
	st, err := s.c.StartHub(ctx)
	if err != nil {
		return nil, s.toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.StartHubResponse{Status: statusToProto(st)}), nil
}

// ResetSync implements dayplanv1connect.SyncControlServiceHandler.
func (s *server) ResetSync(ctx context.Context, _ *connect.Request[dayplanv1.ResetSyncRequest]) (*connect.Response[dayplanv1.ResetSyncResponse], error) {
	st, err := s.c.Reset(ctx)
	if err != nil {
		return nil, s.toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.ResetSyncResponse{Status: statusToProto(st)}), nil
}

// WatchDiscoveredWorkers implements dayplanv1connect.SyncControlServiceHandler.
func (s *server) WatchDiscoveredWorkers(ctx context.Context, _ *connect.Request[dayplanv1.WatchDiscoveredWorkersRequest], stream *connect.ServerStream[dayplanv1.WatchDiscoveredWorkersResponse]) error {
	for d := range s.c.WatchWorkers(ctx) {
		res := &dayplanv1.WatchDiscoveredWorkersResponse{DiscoveryError: d.Error}
		for _, w := range d.Workers {
			res.Workers = append(res.Workers, &dayplanv1.DiscoveredWorker{Name: w.Name, WorkerId: w.WorkerID})
		}
		if err := stream.Send(res); err != nil {
			return err
		}
	}
	return nil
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
