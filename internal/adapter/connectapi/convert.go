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

package connectapi

import (
	"fmt"
	"time"

	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/types/known/timestamppb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

func dayFromProto(d *date.Date) domain.Day {
	if d == nil || d.GetYear() == 0 {
		return domain.Day{}
	}
	return domain.NewDay(int(d.GetYear()), time.Month(d.GetMonth()), int(d.GetDay()))
}

// dayFromProtoStrict is dayFromProto for a date input that must exist: an unset date is the
// zero Day, and an impossible one (2026-02-30), which time.Date would silently normalise, is
// ErrInvalid.
func dayFromProtoStrict(d *date.Date) (domain.Day, error) {
	if d == nil {
		return domain.Day{}, nil
	}
	day := domain.NewDay(int(d.GetYear()), time.Month(d.GetMonth()), int(d.GetDay()))
	if day.Year != int(d.GetYear()) || int(day.Month) != int(d.GetMonth()) || day.Day != int(d.GetDay()) {
		return domain.Day{}, fmt.Errorf("%w: day %04d-%02d-%02d does not exist", core.ErrInvalid, d.GetYear(), d.GetMonth(), d.GetDay())
	}
	return day, nil
}

func dayToProto(d domain.Day) *date.Date {
	if d.IsZero() {
		return nil
	}
	return &date.Date{Year: int32(d.Year), Month: int32(d.Month), Day: int32(d.Day)} //nolint:gosec // calendar values fit in int32
}

func timeToProto(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}

var priorityToProto = map[domain.Priority]dayplanv1.Priority{
	domain.PriorityNone:   dayplanv1.Priority_PRIORITY_UNSPECIFIED,
	domain.PriorityLow:    dayplanv1.Priority_PRIORITY_LOW,
	domain.PriorityMedium: dayplanv1.Priority_PRIORITY_MEDIUM,
	domain.PriorityHigh:   dayplanv1.Priority_PRIORITY_HIGH,
}

// priorityFromProto is the inverse of priorityToProto. An unmapped value is core.ErrInvalid (the
// core never trusts the validator alone).
func priorityFromProto(p dayplanv1.Priority) (domain.Priority, error) {
	for d, v := range priorityToProto {
		if v == p {
			return d, nil
		}
	}
	return domain.PriorityNone, fmt.Errorf("%w: unknown priority %d", core.ErrInvalid, p)
}

var phaseToProto = map[domain.Phase]dayplanv1.Phase{
	domain.PhaseTodo:  dayplanv1.Phase_PHASE_TODO,
	domain.PhaseDoing: dayplanv1.Phase_PHASE_DOING,
	domain.PhaseDone:  dayplanv1.Phase_PHASE_DONE,
}

// taskToProto maps a task and its derived link state. Taking rel makes every call site say
// where the task's relations come from.
func taskToProto(t domain.Task, _ core.Relations) *dayplanv1.Task {
	return &dayplanv1.Task{
		Id:            string(t.ID),
		ParentId:      string(t.ParentID),
		Day:           dayToProto(t.Day),
		Rank:          t.Rank,
		Title:         t.Title,
		Notes:         t.Notes,
		Priority:      priorityToProto[t.Priority],
		Phase:         phaseToProto[t.Phase],
		SnoozedUntil:  dayToProto(t.SnoozedUntil),
		PostponeCount: int32(t.PostponeCount), //nolint:gosec // postpone counts are small
		CreatedAt:     timeToProto(t.CreatedAt),
		UpdatedAt:     timeToProto(t.UpdatedAt),
		CompletedAt:   timeToProto(t.CompletedAt),
	}
}

func tasksToProto(ts []domain.Task) []*dayplanv1.Task {
	out := make([]*dayplanv1.Task, len(ts))
	for i, t := range ts {
		out[i] = taskToProto(t, core.Relations{})
	}
	return out
}

func idsToProto(ids []domain.ID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = string(id)
	}
	return out
}

func changeToProto(ev core.ChangeEvent) *dayplanv1.WatchChangesResponse {
	return &dayplanv1.WatchChangesResponse{
		Revision:       ev.Revision,
		OriginClientId: string(ev.Origin),
		Upserted:       tasksToProto(ev.Upserted),
		RemovedIds:     idsToProto(ev.Removed),
	}
}

// updateFromProto turns an UpdateTaskRequest into a core.UpdateTask: each path of the mask
// sets the matching field. The request is already validated, but field_mask.in accepts
// sub-paths such as "title.x", which are rejected here.
func updateFromProto(req *dayplanv1.UpdateTaskRequest) (core.UpdateTask, error) {
	task := req.GetTask()
	cmd := core.UpdateTask{
		Client:  core.ClientID(req.GetClientId()),
		ID:      domain.ID(task.GetId()),
		Session: req.GetEditSession(),
	}
	for _, path := range req.GetUpdateMask().GetPaths() {
		switch path {
		case "title":
			title := task.GetTitle()
			cmd.Title = &title
		case "notes":
			notes := task.GetNotes()
			cmd.Notes = &notes
		default:
			return core.UpdateTask{}, fmt.Errorf("%w: update_mask path %q is not updatable", core.ErrInvalid, path)
		}
	}
	return cmd, nil
}
