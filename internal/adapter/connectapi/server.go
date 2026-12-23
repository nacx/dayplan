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

// Package connectapi exposes core.Planner as the dayplan.v1.PlannerService Connect API. It is
// a transport adapter only: it maps between protobuf and core types and holds no logic. It is
// the only package (besides main) that imports the generated planner API; the sync worker
// (internal/syncworker) serves the separate sync API.
// See docs/adr/0004-protobuf-connect-api.md.
package connectapi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/validate"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

// Server implements dayplanv1connect.PlannerServiceHandler on top of a core.Planner.
type Server struct {
	planner core.Planner
}

var _ dayplanv1connect.PlannerServiceHandler = (*Server)(nil)

// NewHandler returns the path prefix and HTTP handler serving the API. The handler speaks the
// Connect, gRPC and gRPC-Web protocols and validates requests against the proto constraints.
func NewHandler(p core.Planner) (string, http.Handler) {
	return dayplanv1connect.NewPlannerServiceHandler(&Server{planner: p},
		connect.WithInterceptors(validate.NewInterceptor()))
}

// GetSnapshot implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) GetSnapshot(ctx context.Context, req *connect.Request[dayplanv1.GetSnapshotRequest]) (*connect.Response[dayplanv1.GetSnapshotResponse], error) {
	snap, err := s.planner.Snapshot(ctx, core.SnapshotQuery{
		From:      dayFromProto(req.Msg.GetFrom()),
		To:        dayFromProto(req.Msg.GetTo()),
		PageSize:  int(req.Msg.GetPageSize()),
		PageToken: req.Msg.GetPageToken(),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.GetSnapshotResponse{
		Tasks:         tasksToProto(snap.Tasks, snap.Relations),
		Related:       tasksToProto(snap.Related, snap.Relations),
		Revision:      snap.Revision,
		NextPageToken: snap.NextPageToken,
		Series:        seriesToProto(snap.Series),
	}), nil
}

// AddTask implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) AddTask(ctx context.Context, req *connect.Request[dayplanv1.AddTaskRequest]) (*connect.Response[dayplanv1.AddTaskResponse], error) {
	p, err := priorityFromProto(req.Msg.GetPriority())
	if err != nil {
		return nil, toConnectError(err)
	}
	res, err := s.planner.AddTask(ctx, core.AddTask{
		Client:   core.ClientID(req.Msg.GetClientId()),
		ID:       domain.ID(req.Msg.GetTaskId()),
		Title:    req.Msg.GetTitle(),
		Day:      dayFromProto(req.Msg.GetDay()),
		After:    domain.ID(req.Msg.GetAfterTaskId()),
		Parent:   domain.ID(req.Msg.GetParentTaskId()),
		Priority: p,
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.AddTaskResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Series:   seriesToProto(res.Series),
	}), nil
}

// UpdateTask implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) UpdateTask(ctx context.Context, req *connect.Request[dayplanv1.UpdateTaskRequest]) (*connect.Response[dayplanv1.UpdateTaskResponse], error) {
	cmd, err := updateFromProto(req.Msg)
	if err != nil {
		return nil, toConnectError(err)
	}
	res, err := s.planner.UpdateTask(ctx, cmd)
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.UpdateTaskResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Series:   seriesToProto(res.Series),
	}), nil
}

// CompleteTask implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) CompleteTask(ctx context.Context, req *connect.Request[dayplanv1.CompleteTaskRequest]) (*connect.Response[dayplanv1.CompleteTaskResponse], error) {
	res, err := s.planner.CompleteTask(ctx, core.CompleteTask{
		Client: core.ClientID(req.Msg.GetClientId()),
		ID:     domain.ID(req.Msg.GetTaskId()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.CompleteTaskResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Upserted: tasksToProto(res.Change.Upserted, res.Change.Relations),
		Series:   seriesToProto(res.Series),
	}), nil
}

// UncompleteTask implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) UncompleteTask(ctx context.Context, req *connect.Request[dayplanv1.UncompleteTaskRequest]) (*connect.Response[dayplanv1.UncompleteTaskResponse], error) {
	res, err := s.planner.UncompleteTask(ctx, core.UncompleteTask{
		Client: core.ClientID(req.Msg.GetClientId()),
		ID:     domain.ID(req.Msg.GetTaskId()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.UncompleteTaskResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Upserted: tasksToProto(res.Change.Upserted, res.Change.Relations),
		Series:   seriesToProto(res.Series),
	}), nil
}

// StartTask implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) StartTask(ctx context.Context, req *connect.Request[dayplanv1.StartTaskRequest]) (*connect.Response[dayplanv1.StartTaskResponse], error) {
	res, err := s.planner.StartTask(ctx, core.StartTask{
		Client: core.ClientID(req.Msg.GetClientId()),
		ID:     domain.ID(req.Msg.GetTaskId()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.StartTaskResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Upserted: tasksToProto(res.Change.Upserted, res.Change.Relations),
		Series:   seriesToProto(res.Series),
	}), nil
}

// StopTask implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) StopTask(ctx context.Context, req *connect.Request[dayplanv1.StopTaskRequest]) (*connect.Response[dayplanv1.StopTaskResponse], error) {
	res, err := s.planner.StopTask(ctx, core.StopTask{
		Client: core.ClientID(req.Msg.GetClientId()),
		ID:     domain.ID(req.Msg.GetTaskId()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.StopTaskResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Upserted: tasksToProto(res.Change.Upserted, res.Change.Relations),
		Series:   seriesToProto(res.Series),
	}), nil
}

// SetPriority implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) SetPriority(ctx context.Context, req *connect.Request[dayplanv1.SetPriorityRequest]) (*connect.Response[dayplanv1.SetPriorityResponse], error) {
	// GetPriority reads an omitted priority as UNSPECIFIED, which would clear the task: reject it
	// here too, not only in the validator.
	if req.Msg.Priority == nil {
		return nil, toConnectError(fmt.Errorf("%w: priority is required", core.ErrInvalid))
	}
	p, err := priorityFromProto(req.Msg.GetPriority())
	if err != nil {
		return nil, toConnectError(err)
	}
	res, err := s.planner.SetPriority(ctx, core.SetPriority{
		Client:   core.ClientID(req.Msg.GetClientId()),
		ID:       domain.ID(req.Msg.GetTaskId()),
		Priority: p,
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.SetPriorityResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Series:   seriesToProto(res.Series),
	}), nil
}

// SetPhase implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) SetPhase(ctx context.Context, req *connect.Request[dayplanv1.SetPhaseRequest]) (*connect.Response[dayplanv1.SetPhaseResponse], error) {
	cmd, err := setPhaseFromProto(req.Msg)
	if err != nil {
		return nil, toConnectError(err)
	}
	res, err := s.planner.SetPhase(ctx, cmd)
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.SetPhaseResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Upserted: tasksToProto(res.Change.Upserted, res.Change.Relations),
		Series:   seriesToProto(res.Series),
	}), nil
}

// SetStatusNote implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) SetStatusNote(ctx context.Context, req *connect.Request[dayplanv1.SetStatusNoteRequest]) (*connect.Response[dayplanv1.SetStatusNoteResponse], error) {
	cmd, err := statusNoteFromProto(req.Msg)
	if err != nil {
		return nil, toConnectError(err)
	}
	res, err := s.planner.SetStatusNote(ctx, cmd)
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.SetStatusNoteResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Series:   seriesToProto(res.Series),
	}), nil
}

// MoveTask implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) MoveTask(ctx context.Context, req *connect.Request[dayplanv1.MoveTaskRequest]) (*connect.Response[dayplanv1.MoveTaskResponse], error) {
	day, err := dayFromProtoStrict(req.Msg.GetDay())
	if err != nil {
		return nil, toConnectError(err)
	}
	res, err := s.planner.MoveTask(ctx, core.MoveTask{
		Client:  core.ClientID(req.Msg.GetClientId()),
		ID:      domain.ID(req.Msg.GetTaskId()),
		Day:     day,
		After:   domain.ID(req.Msg.GetAfterTaskId()),
		Before:  domain.ID(req.Msg.GetBeforeTaskId()),
		Session: req.Msg.GetMoveSession(),
		Parent:  optionalID(req.Msg.ParentTaskId),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.MoveTaskResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Upserted: tasksToProto(res.Change.Upserted, res.Change.Relations),
		Series:   seriesToProto(res.Series),
	}), nil
}

// DropTask implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) DropTask(ctx context.Context, req *connect.Request[dayplanv1.DropTaskRequest]) (*connect.Response[dayplanv1.DropTaskResponse], error) {
	day, err := dayFromProtoStrict(req.Msg.GetDay())
	if err != nil {
		return nil, toConnectError(err)
	}
	res, err := s.planner.DropTask(ctx, core.DropTask{
		Client: core.ClientID(req.Msg.GetClientId()),
		ID:     domain.ID(req.Msg.GetTaskId()),
		Day:    day,
		Above:  domain.ID(req.Msg.GetAboveTaskId()),
		Below:  domain.ID(req.Msg.GetBelowTaskId()),
		Parent: domain.ID(req.Msg.GetParentTaskId()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.DropTaskResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Upserted: tasksToProto(res.Change.Upserted, res.Change.Relations),
		Series:   seriesToProto(res.Series),
	}), nil
}

// DeleteTask implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) DeleteTask(ctx context.Context, req *connect.Request[dayplanv1.DeleteTaskRequest]) (*connect.Response[dayplanv1.DeleteTaskResponse], error) {
	ev, err := s.planner.DeleteTask(ctx, core.DeleteTask{
		Client: core.ClientID(req.Msg.GetClientId()),
		ID:     domain.ID(req.Msg.GetTaskId()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.DeleteTaskResponse{
		Revision:   ev.Revision,
		RemovedIds: idsToProto(ev.Removed),
		Upserted:   tasksToProto(ev.Upserted, ev.Relations),
		Series:     seriesToProto(ev.Series),
	}), nil
}

// Undo implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) Undo(ctx context.Context, req *connect.Request[dayplanv1.UndoRequest]) (*connect.Response[dayplanv1.UndoResponse], error) {
	client := core.ClientID(req.Msg.GetClientId())
	var (
		ev  core.ChangeEvent
		err error
	)
	if req.Msg.StepRevision != nil {
		ev, err = s.planner.UndoAt(ctx, client, req.Msg.GetStepRevision())
	} else {
		ev, err = s.planner.Undo(ctx, client)
	}
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.UndoResponse{
		Upserted:         tasksToProto(ev.Upserted, ev.Relations),
		RemovedIds:       idsToProto(ev.Removed),
		Revision:         ev.Revision,
		Series:           seriesToProto(ev.Series),
		RemovedSeriesIds: idsToProto(ev.RemovedSeries),
	}), nil
}

// Redo implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) Redo(ctx context.Context, req *connect.Request[dayplanv1.RedoRequest]) (*connect.Response[dayplanv1.RedoResponse], error) {
	ev, err := s.planner.Redo(ctx, core.ClientID(req.Msg.GetClientId()))
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.RedoResponse{
		Upserted:         tasksToProto(ev.Upserted, ev.Relations),
		RemovedIds:       idsToProto(ev.Removed),
		Revision:         ev.Revision,
		Series:           seriesToProto(ev.Series),
		RemovedSeriesIds: idsToProto(ev.RemovedSeries),
	}), nil
}

// WatchChanges implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) WatchChanges(ctx context.Context, _ *connect.Request[dayplanv1.WatchChangesRequest], stream *connect.ServerStream[dayplanv1.WatchChangesResponse]) error {
	events := s.planner.Subscribe(ctx)
	for {
		select {
		case <-ctx.Done():
			return nil
		case ev, ok := <-events:
			if !ok {
				if ctx.Err() != nil {
					return nil
				}
				return connect.NewError(connect.CodeAborted, errors.New("subscriber fell behind: reload and watch again"))
			}
			if err := stream.Send(changeToProto(ev)); err != nil {
				return err
			}
		}
	}
}

// LinkTasks implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) LinkTasks(ctx context.Context, req *connect.Request[dayplanv1.LinkTasksRequest]) (*connect.Response[dayplanv1.LinkTasksResponse], error) {
	ev, err := s.planner.LinkTasks(ctx, core.LinkTasks{
		Client:    core.ClientID(req.Msg.GetClientId()),
		Dependent: domain.ID(req.Msg.GetTaskId()),
		Prereq:    domain.ID(req.Msg.GetPrerequisiteTaskId()),
		Kind:      linkKindFromProto(req.Msg.GetKind()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.LinkTasksResponse{
		Upserted: tasksToProto(ev.Upserted, ev.Relations),
		Revision: ev.Revision,
		Series:   seriesToProto(ev.Series),
	}), nil
}

// UnlinkTasks implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) UnlinkTasks(ctx context.Context, req *connect.Request[dayplanv1.UnlinkTasksRequest]) (*connect.Response[dayplanv1.UnlinkTasksResponse], error) {
	ev, err := s.planner.UnlinkTasks(ctx, core.UnlinkTasks{
		Client: core.ClientID(req.Msg.GetClientId()),
		A:      domain.ID(req.Msg.GetTaskId()),
		B:      domain.ID(req.Msg.GetOtherTaskId()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.UnlinkTasksResponse{
		Upserted: tasksToProto(ev.Upserted, ev.Relations),
		Revision: ev.Revision,
		Series:   seriesToProto(ev.Series),
	}), nil
}

// SearchLinkCandidates implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) SearchLinkCandidates(ctx context.Context, req *connect.Request[dayplanv1.SearchLinkCandidatesRequest]) (*connect.Response[dayplanv1.SearchLinkCandidatesResponse], error) {
	near, err := dayFromProtoStrict(req.Msg.GetDay())
	if err != nil {
		return nil, toConnectError(err)
	}
	cands, err := s.planner.SearchLinkCandidates(ctx, core.CandidateQuery{
		For:   domain.ID(req.Msg.GetTaskId()),
		Query: req.Msg.GetQuery(),
		Near:  near,
		Limit: int(req.Msg.GetPageSize()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.SearchLinkCandidatesResponse{Candidates: candidatesToProto(cands)}), nil
}

// SearchTasks implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) SearchTasks(ctx context.Context, req *connect.Request[dayplanv1.SearchTasksRequest]) (*connect.Response[dayplanv1.SearchTasksResponse], error) {
	page, err := s.planner.SearchTasks(ctx, core.SearchQuery{
		Query:     req.Msg.GetQuery(),
		Limit:     int(req.Msg.GetPageSize()),
		PageToken: req.Msg.GetPageToken(),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	if page.Total < 0 || page.Total > math.MaxInt32 {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("search: %d matches overflow total_count", page.Total))
	}
	return connect.NewResponse(&dayplanv1.SearchTasksResponse{
		Matches:       matchesToProto(page.Hits),
		TotalCount:    int32(page.Total),
		NextPageToken: page.NextPageToken,
	}), nil
}

// GetPendingCount implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) GetPendingCount(ctx context.Context, _ *connect.Request[dayplanv1.GetPendingCountRequest]) (*connect.Response[dayplanv1.GetPendingCountResponse], error) {
	n, err := s.planner.PendingCount(ctx)
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.GetPendingCountResponse{
		Count: int32(n), //nolint:gosec // a day's pending tasks fit in int32
	}), nil
}

// WatchPendingCount implements dayplanv1connect.PlannerServiceHandler.
// It forwards each count until the client cancels or the planner closes the channel.
func (s *Server) WatchPendingCount(ctx context.Context, _ *connect.Request[dayplanv1.WatchPendingCountRequest], stream *connect.ServerStream[dayplanv1.WatchPendingCountResponse]) error {
	counts := s.planner.WatchPendingCount(ctx)
	for {
		select {
		case <-ctx.Done():
			return nil
		case n, ok := <-counts:
			if !ok {
				return nil
			}
			if err := stream.Send(&dayplanv1.WatchPendingCountResponse{
				Count: int32(n), //nolint:gosec // a day's pending tasks fit in int32
			}); err != nil {
				return err
			}
		}
	}
}

// WatchDay implements dayplanv1connect.PlannerServiceHandler.
// It forwards each view until the client cancels or the planner closes the channel.
// An impossible day is InvalidArgument; an unset day is the local today, following the rollover.
func (s *Server) WatchDay(ctx context.Context, req *connect.Request[dayplanv1.WatchDayRequest], stream *connect.ServerStream[dayplanv1.WatchDayResponse]) error {
	day, err := dayFromProtoStrict(req.Msg.GetDay())
	if err != nil {
		return toConnectError(err)
	}
	views := s.planner.WatchDay(ctx, day)
	for {
		select {
		case <-ctx.Done():
			return nil
		case v, ok := <-views:
			if !ok {
				return nil
			}
			if err := stream.Send(dayViewToProto(v)); err != nil {
				return err
			}
		}
	}
}

// WatchDays implements dayplanv1connect.PlannerServiceHandler.
// It forwards each period's views until the client cancels or the planner closes the channel.
// An impossible from, a count out of range or a period past 9999-12-31 is InvalidArgument.
func (s *Server) WatchDays(ctx context.Context, req *connect.Request[dayplanv1.WatchDaysRequest], stream *connect.ServerStream[dayplanv1.WatchDaysResponse]) error {
	from, err := dayFromProtoStrict(req.Msg.GetFrom())
	if err != nil {
		return toConnectError(err)
	}
	views, err := s.planner.WatchDays(ctx, from, int(req.Msg.GetCount()))
	if err != nil {
		return toConnectError(err)
	}
	return forward(ctx, views, stream, daysViewToProto)
}

// WatchDayCounts implements dayplanv1connect.PlannerServiceHandler, as WatchDays.
func (s *Server) WatchDayCounts(ctx context.Context, req *connect.Request[dayplanv1.WatchDayCountsRequest], stream *connect.ServerStream[dayplanv1.WatchDayCountsResponse]) error {
	from, err := dayFromProtoStrict(req.Msg.GetFrom())
	if err != nil {
		return toConnectError(err)
	}
	counts, err := s.planner.WatchDayCounts(ctx, from, int(req.Msg.GetCount()))
	if err != nil {
		return toConnectError(err)
	}
	return forward(ctx, counts, stream, dayCountsViewToProto)
}

// WatchTask implements dayplanv1connect.PlannerServiceHandler: the view of one task (ADR 0045).
func (s *Server) WatchTask(ctx context.Context, req *connect.Request[dayplanv1.WatchTaskRequest], stream *connect.ServerStream[dayplanv1.WatchTaskResponse]) error {
	views, err := s.planner.WatchTask(ctx, req.Msg.GetTaskId())
	if err != nil {
		return toConnectError(err)
	}
	return forward(ctx, views, stream, taskViewToProto)
}

// forward sends each value of values, converted by conv, until the client cancels or the planner
// closes the channel.
func forward[V any, M any](ctx context.Context, values <-chan V, stream *connect.ServerStream[M], conv func(V) *M) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case v, ok := <-values:
			if !ok {
				return nil
			}
			if err := stream.Send(conv(v)); err != nil {
				return err
			}
		}
	}
}

// WatchNextReminder implements dayplanv1connect.PlannerServiceHandler.
// It forwards each value until the client cancels or the planner closes the channel; the zero
// time (no active reminder) leaves remind_at unset.
func (s *Server) WatchNextReminder(ctx context.Context, _ *connect.Request[dayplanv1.WatchNextReminderRequest], stream *connect.ServerStream[dayplanv1.WatchNextReminderResponse]) error {
	next := s.planner.WatchNextReminder(ctx)
	for {
		select {
		case <-ctx.Done():
			return nil
		case at, ok := <-next:
			if !ok {
				return nil
			}
			if err := stream.Send(&dayplanv1.WatchNextReminderResponse{RemindAt: timeToProto(at)}); err != nil {
				return err
			}
		}
	}
}

// NestTask implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) NestTask(ctx context.Context, req *connect.Request[dayplanv1.NestTaskRequest]) (*connect.Response[dayplanv1.NestTaskResponse], error) {
	res, err := s.planner.NestTask(ctx, core.NestTask{
		Client: core.ClientID(req.Msg.GetClientId()),
		ID:     domain.ID(req.Msg.GetTaskId()),
		Parent: domain.ID(req.Msg.GetParentTaskId()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.NestTaskResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Upserted: tasksToProto(res.Change.Upserted, res.Change.Relations),
		Series:   seriesToProto(res.Series),
	}), nil
}

// UnnestTask implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) UnnestTask(ctx context.Context, req *connect.Request[dayplanv1.UnnestTaskRequest]) (*connect.Response[dayplanv1.UnnestTaskResponse], error) {
	res, err := s.planner.UnnestTask(ctx, core.UnnestTask{
		Client: core.ClientID(req.Msg.GetClientId()),
		ID:     domain.ID(req.Msg.GetTaskId()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.UnnestTaskResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Upserted: tasksToProto(res.Change.Upserted, res.Change.Relations),
		Series:   seriesToProto(res.Series),
	}), nil
}

// SetCollapsed implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) SetCollapsed(ctx context.Context, req *connect.Request[dayplanv1.SetCollapsedRequest]) (*connect.Response[dayplanv1.SetCollapsedResponse], error) {
	// GetCollapsed reads an omitted flag as false, which would expand the task: reject it here
	// too, not only in the validator.
	if req.Msg.Collapsed == nil {
		return nil, toConnectError(fmt.Errorf("%w: collapsed is required", core.ErrInvalid))
	}
	res, err := s.planner.SetCollapsed(ctx, core.SetCollapsed{
		Client:    core.ClientID(req.Msg.GetClientId()),
		ID:        domain.ID(req.Msg.GetTaskId()),
		Collapsed: req.Msg.GetCollapsed(),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.SetCollapsedResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Series:   seriesToProto(res.Series),
	}), nil
}

// SetReminder implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) SetReminder(ctx context.Context, req *connect.Request[dayplanv1.SetReminderRequest]) (*connect.Response[dayplanv1.SetReminderResponse], error) {
	res, err := s.planner.SetReminder(ctx, core.SetReminder{
		Client: core.ClientID(req.Msg.GetClientId()),
		ID:     domain.ID(req.Msg.GetTaskId()),
		At:     timeFromProto(req.Msg.GetRemindAt()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.SetReminderResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Series:   seriesToProto(res.Series),
	}), nil
}

// ClearReminder implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) ClearReminder(ctx context.Context, req *connect.Request[dayplanv1.ClearReminderRequest]) (*connect.Response[dayplanv1.ClearReminderResponse], error) {
	res, err := s.planner.ClearReminder(ctx, core.ClearReminder{
		Client: core.ClientID(req.Msg.GetClientId()),
		ID:     domain.ID(req.Msg.GetTaskId()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.ClearReminderResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Series:   seriesToProto(res.Series),
	}), nil
}

// WatchReminders implements dayplanv1connect.PlannerServiceHandler.
// It registers the watcher, sends the empty opening message (the watch is live from there) and
// forwards each due reminder until the client cancels; a watcher the planner dropped for falling
// behind ends with ABORTED.
func (s *Server) WatchReminders(ctx context.Context, _ *connect.Request[dayplanv1.WatchRemindersRequest], stream *connect.ServerStream[dayplanv1.WatchRemindersResponse]) error {
	due := s.planner.WatchReminders(ctx)
	if err := stream.Send(&dayplanv1.WatchRemindersResponse{}); err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case d, ok := <-due:
			if !ok {
				if ctx.Err() != nil {
					return nil
				}
				return connect.NewError(connect.CodeAborted, errors.New("watcher fell behind: watch again"))
			}
			if err := stream.Send(&dayplanv1.WatchRemindersResponse{Reminder: dueToProto(d)}); err != nil {
				return err
			}
		}
	}
}

// SetRecurrence implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) SetRecurrence(ctx context.Context, req *connect.Request[dayplanv1.SetRecurrenceRequest]) (*connect.Response[dayplanv1.SetRecurrenceResponse], error) {
	rule, err := ruleFromProto(req.Msg.GetRecurrence())
	if err != nil {
		return nil, toConnectError(err)
	}
	res, err := s.planner.SetRecurrence(ctx, core.SetRecurrence{
		Client:   core.ClientID(req.Msg.GetClientId()),
		ID:       domain.ID(req.Msg.GetTaskId()),
		Rule:     rule,
		SeriesID: domain.ID(req.Msg.GetSeriesId()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.SetRecurrenceResponse{
		Task:     taskToProto(res.Task, res.Relations),
		Revision: res.Revision,
		Series:   seriesToProto(res.Change.Series),
	}), nil
}

// StopRecurrence implements dayplanv1connect.PlannerServiceHandler.
func (s *Server) StopRecurrence(ctx context.Context, req *connect.Request[dayplanv1.StopRecurrenceRequest]) (*connect.Response[dayplanv1.StopRecurrenceResponse], error) {
	res, err := s.planner.StopRecurrence(ctx, core.StopRecurrence{
		Client: core.ClientID(req.Msg.GetClientId()),
		ID:     domain.ID(req.Msg.GetTaskId()),
	})
	if err != nil {
		return nil, toConnectError(err)
	}
	return connect.NewResponse(&dayplanv1.StopRecurrenceResponse{
		Task:             taskToProto(res.Task, res.Relations),
		Revision:         res.Revision,
		RemovedSeriesIds: idsToProto(res.Change.RemovedSeries),
	}), nil
}

// toConnectError maps core errors to Connect codes; unknown errors are internal.
func toConnectError(err error) error {
	switch {
	case errors.Is(err, core.ErrInvalid):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, core.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, core.ErrConflict):
		return connect.NewError(connect.CodeAlreadyExists, err)
	case errors.Is(err, core.ErrPrecondition):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	default:
		return connect.NewError(connect.CodeInternal, err)
	}
}
