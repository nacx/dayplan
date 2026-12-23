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
	"google.golang.org/genproto/googleapis/type/dayofweek"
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

// timeFromProto maps a timestamp to a local instant; an unset one is the zero time, which the
// core rejects where a time is required.
func timeFromProto(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime().Local()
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
	domain.PhaseTodo:            dayplanv1.Phase_PHASE_TODO,
	domain.PhaseDoing:           dayplanv1.Phase_PHASE_DOING,
	domain.PhaseDone:            dayplanv1.Phase_PHASE_DONE,
	domain.PhaseWaitingFeedback: dayplanv1.Phase_PHASE_WAITING_FOR_FEEDBACK,
	domain.PhaseWaitingReview:   dayplanv1.Phase_PHASE_WAITING_FOR_REVIEW,
	domain.PhaseFollowUp:        dayplanv1.Phase_PHASE_NEEDS_FOLLOW_UP,
	domain.PhaseBlocked:         dayplanv1.Phase_PHASE_BLOCKED,
}

// phaseFromProto is the inverse of phaseToProto. UNSPECIFIED or an unmapped value is
// core.ErrInvalid (the core never trusts the validator alone).
func phaseFromProto(p dayplanv1.Phase) (domain.Phase, error) {
	for d, v := range phaseToProto {
		if v == p {
			return d, nil
		}
	}
	return domain.PhaseTodo, fmt.Errorf("%w: unknown phase %d", core.ErrInvalid, p)
}

var linkRoleToProto = map[domain.LinkRole]dayplanv1.LinkRole{
	domain.RoleBlockedBy: dayplanv1.LinkRole_LINK_ROLE_BLOCKED_BY,
	domain.RoleBlocks:    dayplanv1.LinkRole_LINK_ROLE_BLOCKS,
	domain.RoleDependsOn: dayplanv1.LinkRole_LINK_ROLE_DEPENDS_ON,
	domain.RoleNeededBy:  dayplanv1.LinkRole_LINK_ROLE_NEEDED_BY,
}

// linkKindFromProto maps a link kind read from the dependent; an unknown kind maps to the zero
// domain.LinkKind, which the core rejects.
func linkKindFromProto(k dayplanv1.LinkKind) domain.LinkKind {
	switch k {
	case dayplanv1.LinkKind_LINK_KIND_BLOCKED_BY:
		return domain.LinkBlocks
	case dayplanv1.LinkKind_LINK_KIND_DEPENDS_ON:
		return domain.LinkDependsOn
	default:
		return 0
	}
}

// taskToProto maps a task and its derived state (links, blocked, active reminder). Taking rel
// makes every call site say where the task's relations come from.
func taskToProto(t domain.Task, rel core.Relations) *dayplanv1.Task {
	var links []*dayplanv1.TaskLink
	if len(rel.Links) > 0 {
		links = make([]*dayplanv1.TaskLink, len(rel.Links))
		for i, l := range rel.Links {
			links[i] = &dayplanv1.TaskLink{TaskId: string(l.Other), Role: linkRoleToProto[l.Role]}
		}
	}
	// reopen_phase is meaningful only while the task is done: UNSPECIFIED while it is open.
	reopen := dayplanv1.Phase_PHASE_UNSPECIFIED
	if t.Done() {
		reopen = phaseToProto[t.ReopenPhase]
	}
	return &dayplanv1.Task{
		Id:            string(t.ID),
		ParentId:      string(t.ParentID),
		Day:           dayToProto(t.Day),
		Rank:          t.Rank,
		Title:         t.Title,
		Notes:         t.Notes,
		Priority:      priorityToProto[t.Priority],
		Phase:         phaseToProto[t.Phase],
		PostponeCount: int32(t.PostponeCount), //nolint:gosec // postpone counts are small
		CreatedAt:     timeToProto(t.CreatedAt),
		UpdatedAt:     timeToProto(t.UpdatedAt),
		CompletedAt:   timeToProto(t.CompletedAt),
		Links:         links,
		Blocked:       rel.Blocked,
		RemindAt:      timeToProto(rel.Reminder),

		Collapsed:           t.Collapsed,
		CompletedWithParent: t.CompletedWithParent,
		SeriesId:            string(t.SeriesID),
		StatusNote:          t.StatusNote,
		ReopenPhase:         reopen,
	}
}

// tasksToProto maps tasks with their relations from rel (zero for a task missing from it).
func tasksToProto(ts []domain.Task, rel map[domain.ID]core.Relations) []*dayplanv1.Task {
	out := make([]*dayplanv1.Task, len(ts))
	for i, t := range ts {
		out[i] = taskToProto(t, rel[t.ID])
	}
	return out
}

// candidatesToProto maps link candidates. Their notes are left out to keep each keystroke's
// response small (the contract says candidate notes are always empty).
func candidatesToProto(cs []core.Candidate) []*dayplanv1.LinkCandidate {
	out := make([]*dayplanv1.LinkCandidate, len(cs))
	for i, c := range cs {
		t := c.Task
		t.Notes = ""
		out[i] = &dayplanv1.LinkCandidate{Task: taskToProto(t, c.Relations), CreatesCycle: c.Cycle}
	}
	return out
}

// matchesToProto maps a page of search matches; their notes are already cleared.
func matchesToProto(hs []core.SearchHit) []*dayplanv1.TaskMatch {
	out := make([]*dayplanv1.TaskMatch, len(hs))
	for i, h := range hs {
		out[i] = &dayplanv1.TaskMatch{Task: taskToProto(h.Task, h.Relations), ParentTitle: h.ParentTitle, NotesExcerpt: h.Excerpt}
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

// dueToProto maps a due reminder; the title is the task's (the notes are never sent).
func dueToProto(d core.DueReminder) *dayplanv1.DueReminder {
	return &dayplanv1.DueReminder{
		TaskId:   string(d.TaskID),
		Title:    d.Title,
		Day:      dayToProto(d.Day),
		RemindAt: timeToProto(d.At),
		Late:     d.Late,
	}
}

// optionalID maps a string field with explicit presence: nil stays nil (unset), anything else,
// "" included, is a pointer to that ID.
func optionalID(id *string) *domain.ID {
	if id == nil {
		return nil
	}
	d := domain.ID(*id)
	return &d
}

func changeToProto(ev core.ChangeEvent) *dayplanv1.WatchChangesResponse {
	return &dayplanv1.WatchChangesResponse{
		Revision:         ev.Revision,
		OriginClientId:   string(ev.Origin),
		Upserted:         tasksToProto(ev.Upserted, ev.Relations),
		RemovedIds:       idsToProto(ev.Removed),
		Series:           seriesToProto(ev.Series),
		RemovedSeriesIds: idsToProto(ev.RemovedSeries),
	}
}

// weekdayFromProto maps a day of the week (MONDAY = 1 .. SUNDAY = 7) onto time.Weekday (Sunday =
// 0); an unspecified or unknown day is core.ErrInvalid (the core never trusts the validator alone).
func weekdayFromProto(d dayofweek.DayOfWeek) (time.Weekday, error) {
	if d < dayofweek.DayOfWeek_MONDAY || d > dayofweek.DayOfWeek_SUNDAY {
		return 0, fmt.Errorf("%w: unknown day of the week %d", core.ErrInvalid, d)
	}
	return time.Weekday(d % 7), nil
}

// ruleFromProto maps a recurrence onto a domain.Rule. An unset cadence or an unknown weekday is
// core.ErrInvalid; the ranges are checked by the core (domain.Rule.Valid).
func ruleFromProto(r *dayplanv1.Recurrence) (domain.Rule, error) {
	switch c := r.GetCadence().(type) {
	case *dayplanv1.Recurrence_Daily_:
		return domain.Rule{Cadence: domain.CadenceDaily}, nil
	case *dayplanv1.Recurrence_Weekdays_:
		return domain.Rule{Cadence: domain.CadenceWeekdays}, nil
	case *dayplanv1.Recurrence_Weekly_:
		var days domain.WeekdaySet
		for _, d := range c.Weekly.GetDays() {
			wd, err := weekdayFromProto(d)
			if err != nil {
				return domain.Rule{}, err
			}
			days |= 1 << wd
		}
		return domain.Rule{Cadence: domain.CadenceWeekly, Weekdays: days}, nil
	case *dayplanv1.Recurrence_EveryNDays_:
		return domain.Rule{Cadence: domain.CadenceEveryNDays, N: int(c.EveryNDays.GetN())}, nil
	case *dayplanv1.Recurrence_EveryNWeeks_:
		return domain.Rule{Cadence: domain.CadenceEveryNWeeks, N: int(c.EveryNWeeks.GetN())}, nil
	case *dayplanv1.Recurrence_Monthly_:
		return domain.Rule{Cadence: domain.CadenceMonthly, DayOfMonth: int(c.Monthly.GetDayOfMonth())}, nil
	default:
		return domain.Rule{}, fmt.Errorf("%w: recurrence has no cadence", core.ErrInvalid)
	}
}

// ruleToProto maps a valid rule onto a recurrence; weekly days are listed Monday to Sunday.
func ruleToProto(r domain.Rule) *dayplanv1.Recurrence {
	switch r.Cadence {
	case domain.CadenceDaily:
		return &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_Daily_{Daily: &dayplanv1.Recurrence_Daily{}}}
	case domain.CadenceWeekdays:
		return &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_Weekdays_{Weekdays: &dayplanv1.Recurrence_Weekdays{}}}
	case domain.CadenceWeekly:
		var days []dayofweek.DayOfWeek
		for d := dayofweek.DayOfWeek_MONDAY; d <= dayofweek.DayOfWeek_SUNDAY; d++ {
			if r.Weekdays.Has(time.Weekday(d % 7)) {
				days = append(days, d)
			}
		}
		return &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_Weekly_{Weekly: &dayplanv1.Recurrence_Weekly{Days: days}}}
	case domain.CadenceEveryNDays:
		return &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_EveryNDays_{EveryNDays: &dayplanv1.Recurrence_EveryNDays{
			N: int32(r.N), //nolint:gosec // a valid rule's N is at most 365
		}}}
	case domain.CadenceEveryNWeeks:
		return &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_EveryNWeeks_{EveryNWeeks: &dayplanv1.Recurrence_EveryNWeeks{
			N: int32(r.N), //nolint:gosec // a valid rule's N is at most 52
		}}}
	case domain.CadenceMonthly:
		return &dayplanv1.Recurrence{Cadence: &dayplanv1.Recurrence_Monthly_{Monthly: &dayplanv1.Recurrence_Monthly{
			DayOfMonth: int32(r.DayOfMonth), //nolint:gosec // a valid rule's day of month is at most 31
		}}}
	default:
		return nil
	}
}

// seriesToProto maps series (their rule and anchor; the open occurrence isn't exposed).
func seriesToProto(ss []domain.Series) []*dayplanv1.Series {
	if len(ss) == 0 {
		return nil
	}
	out := make([]*dayplanv1.Series, len(ss))
	for i, s := range ss {
		out[i] = &dayplanv1.Series{Id: string(s.ID), Recurrence: ruleToProto(s.Rule), Anchor: dayToProto(s.Anchor)}
	}
	return out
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

// setPhaseFromProto turns a SetPhaseRequest into a core.SetPhase. The note keeps its presence:
// unset is nil (the default rule), while "" is a note that clears it.
func setPhaseFromProto(req *dayplanv1.SetPhaseRequest) (core.SetPhase, error) {
	p, err := phaseFromProto(req.GetPhase())
	if err != nil {
		return core.SetPhase{}, err
	}
	cmd := core.SetPhase{
		Client: core.ClientID(req.GetClientId()),
		ID:     domain.ID(req.GetTaskId()),
		Phase:  p,
	}
	if req.Note != nil {
		note := req.GetNote()
		cmd.Note = &note
	}
	return cmd, nil
}

// statusNoteFromProto turns a SetStatusNoteRequest into a core.SetStatusNote. GetNote reads an
// omitted note as "", which would clear it: an omitted note is rejected here too, not only in
// the validator.
func statusNoteFromProto(req *dayplanv1.SetStatusNoteRequest) (core.SetStatusNote, error) {
	if req.Note == nil {
		return core.SetStatusNote{}, fmt.Errorf("%w: note is required", core.ErrInvalid)
	}
	return core.SetStatusNote{
		Client: core.ClientID(req.GetClientId()),
		ID:     domain.ID(req.GetTaskId()),
		Note:   req.GetNote(),
	}, nil
}

// dayViewToProto converts a day view, leaving each task's notes body out (has_notes says
// whether there are notes): the view is re-sent whole, so its size stays bounded
// (docs/adr/0039-android-day-views-and-zone.md).
func dayViewToProto(v core.DayView) *dayplanv1.WatchDayResponse {
	tasks := make([]*dayplanv1.DayTask, len(v.Tasks))
	for i, t := range v.Tasks {
		tasks[i] = dayTaskToProto(t)
	}
	return &dayplanv1.WatchDayResponse{
		Day:      dayToProto(v.Day),
		Revision: v.Revision,
		Tasks:    tasks,
		Counts:   dayCountsToProto(v.Counts),
		Series:   seriesToProto(v.Series),
		Omitted:  int32(v.Omitted), //nolint:gosec // a day's tasks fit in int32
	}
}

// dayCountsToProto converts the counts of a day or a period.
func dayCountsToProto(c core.DayCounts) *dayplanv1.DayCounts {
	return &dayplanv1.DayCounts{
		Open:       int32(c.Open),       //nolint:gosec // the planner's tasks fit in int32
		InProgress: int32(c.InProgress), //nolint:gosec // the planner's tasks fit in int32
		Done:       int32(c.Done),       //nolint:gosec // the planner's tasks fit in int32
	}
}

// daysViewToProto converts the views of a period (ADR 0044), each day as dayViewToProto.
func daysViewToProto(v core.DaysView) *dayplanv1.WatchDaysResponse {
	days := make([]*dayplanv1.WatchDayResponse, len(v.Days))
	for i, d := range v.Days {
		days[i] = dayViewToProto(d)
	}
	return &dayplanv1.WatchDaysResponse{From: dayToProto(v.From), Revision: v.Revision, Days: days, Counts: dayCountsToProto(v.Counts)}
}

// dayCountsViewToProto converts the counts of a period.
func dayCountsViewToProto(v core.DayCountsView) *dayplanv1.WatchDayCountsResponse {
	counts := make([]*dayplanv1.DayCounts, len(v.Counts))
	for i, c := range v.Counts {
		counts[i] = dayCountsToProto(c)
	}
	return &dayplanv1.WatchDayCountsResponse{From: dayToProto(v.From), Revision: v.Revision, Counts: counts}
}

// dayTaskToProto converts a task of a day view, without its notes body.
func dayTaskToProto(t core.DayTask) *dayplanv1.DayTask {
	task := taskToProto(t.Task, t.Relations)
	task.Notes = ""
	var subtasks []*dayplanv1.DayTask
	if len(t.Subtasks) > 0 {
		subtasks = make([]*dayplanv1.DayTask, len(t.Subtasks))
		for i, c := range t.Subtasks {
			subtasks[i] = dayTaskToProto(c)
		}
	}
	return &dayplanv1.DayTask{
		Task:                  task,
		CarriedOver:           t.CarriedOver,
		BlockedByPrerequisite: t.BlockedByPrerequisite,
		HasNotes:              t.HasNotes,
		Subtasks:              subtasks,
	}
}

// taskViewToProto converts the view of one task (ADR 0045): the task keeps its notes; its
// subtasks and related tasks leave theirs out, as a day view and a snapshot's related tasks do.
func taskViewToProto(v core.TaskView) *dayplanv1.WatchTaskResponse {
	if v.Deleted {
		return &dayplanv1.WatchTaskResponse{Revision: v.Revision, Deleted: true}
	}
	var subtasks []*dayplanv1.DayTask
	if len(v.Subtasks) > 0 {
		subtasks = make([]*dayplanv1.DayTask, len(v.Subtasks))
		for i, c := range v.Subtasks {
			subtasks[i] = dayTaskToProto(c)
		}
	}
	var related []*dayplanv1.Task
	if len(v.Related) > 0 {
		related = make([]*dayplanv1.Task, len(v.Related))
		for i, t := range v.Related {
			related[i] = taskToProto(t, v.RelatedRelations[i])
			related[i].Notes = ""
		}
	}
	return &dayplanv1.WatchTaskResponse{
		Revision:              v.Revision,
		Task:                  taskToProto(v.Task, v.Relations),
		BlockedByPrerequisite: v.BlockedByPrerequisite,
		Subtasks:              subtasks,
		Related:               related,
		Series:                seriesToProto(v.Series),
	}
}
