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

// Command seed writes a dayplan database full of made-up engineering work, for the documentation
// screenshots (website/screenshots). It drives the real core through the public API, as the apps
// do, so the database is exactly what the Mac and Android apps open.
//
//	go run ./website/screenshots/seed -db /tmp/shots/dayplan.db [-today 2026-12-23]
//
// The plan is laid out around -today (default: the local date), so the apps show it as the
// current week and month.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/genproto/googleapis/type/dayofweek"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/adapter/connectapi"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/store/sqlite"
)

// client is the id the seed's commands carry, so they never land in an app's undo history.
const client = "docs-seed"

func main() {
	dbPath := flag.String("db", "", "database file to create (must not exist)")
	todayFlag := flag.String("today", "", "the day to plan around, YYYY-MM-DD (default: today)")
	flag.Parse()
	if *dbPath == "" {
		log.Fatal("seed: -db is required")
	}
	if _, err := os.Stat(*dbPath); err == nil {
		log.Fatalf("seed: %s already exists", *dbPath)
	}
	today := time.Now()
	if *todayFlag != "" {
		t, err := time.ParseInLocation(time.DateOnly, *todayFlag, time.Local)
		if err != nil {
			log.Fatalf("seed: -today: %v", err)
		}
		today = t
	}
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)
	if err := run(context.Background(), *dbPath, today); err != nil {
		log.Fatalf("seed: %v", err)
	}
	fmt.Println("seeded", *dbPath, "around", today.Format(time.DateOnly))
}

func run(ctx context.Context, dbPath string, today time.Time) error {
	clock := &scriptClock{now: today.Add(8 * time.Hour)}
	store, err := sqlite.Open(ctx, dbPath, sqlite.WithClock(clock))
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()
	planner, err := core.New(ctx, store, clock)
	if err != nil {
		return err
	}
	path, handler := connectapi.NewHandler(planner)
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	s := &seeder{ctx: ctx, clock: clock, api: dayplanv1connect.NewPlannerServiceClient(srv.Client(), srv.URL)}
	s.plan(today)
	return s.err
}

// scriptClock is the core's clock while seeding: the plan sets it before each step, so tasks are
// added and completed at believable times on their own days.
type scriptClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *scriptClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *scriptClock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

// seeder calls the API and keeps the first error, so the plan reads as a script.
type seeder struct {
	ctx   context.Context
	clock *scriptClock
	api   dayplanv1connect.PlannerServiceClient
	err   error
}

func (s *seeder) fail(err error) {
	if err != nil && s.err == nil {
		s.err = err
	}
}

func day(t time.Time) *date.Date {
	//nolint:gosec // calendar fields of a date near today always fit in int32
	return &date.Date{Year: int32(t.Year()), Month: int32(t.Month()), Day: int32(t.Day())}
}

// at sets the core's clock to hh:mm on d, so completions and edits carry believable times.
func (s *seeder) at(d time.Time, hh, mm int) {
	s.clock.Set(time.Date(d.Year(), d.Month(), d.Day(), hh, mm, 0, 0, time.Local))
}

func (s *seeder) add(d time.Time, title string, p v1.Priority) string {
	return s.addUnder(d, title, p, "")
}

func (s *seeder) addUnder(d time.Time, title string, p v1.Priority, parent string) string {
	if s.err != nil {
		return ""
	}
	res, err := s.api.AddTask(s.ctx, connect.NewRequest(&v1.AddTaskRequest{
		ClientId: client, Title: title, Day: day(d), Priority: p, ParentTaskId: parent,
	}))
	if err != nil {
		s.fail(fmt.Errorf("add %q: %w", title, err))
		return ""
	}
	return res.Msg.GetTask().GetId()
}

func (s *seeder) notes(id, md string) {
	if s.err != nil {
		return
	}
	_, err := s.api.UpdateTask(s.ctx, connect.NewRequest(&v1.UpdateTaskRequest{
		ClientId:   client,
		Task:       &v1.Task{Id: id, Notes: md},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"notes"}},
	}))
	s.fail(err)
}

func (s *seeder) complete(id string) {
	if s.err != nil {
		return
	}
	_, err := s.api.CompleteTask(s.ctx, connect.NewRequest(&v1.CompleteTaskRequest{ClientId: client, TaskId: id}))
	s.fail(err)
}

func (s *seeder) start(id string) {
	if s.err != nil {
		return
	}
	_, err := s.api.StartTask(s.ctx, connect.NewRequest(&v1.StartTaskRequest{ClientId: client, TaskId: id}))
	s.fail(err)
}

func (s *seeder) phase(id string, ph v1.Phase, note string) {
	if s.err != nil {
		return
	}
	req := &v1.SetPhaseRequest{ClientId: client, TaskId: id, Phase: ph}
	if note != "" {
		req.Note = &note
	}
	_, err := s.api.SetPhase(s.ctx, connect.NewRequest(req))
	s.fail(err)
}

func (s *seeder) blockedBy(id, prerequisite string) {
	if s.err != nil {
		return
	}
	_, err := s.api.LinkTasks(s.ctx, connect.NewRequest(&v1.LinkTasksRequest{
		ClientId: client, TaskId: id, PrerequisiteTaskId: prerequisite, Kind: v1.LinkKind_LINK_KIND_BLOCKED_BY,
	}))
	s.fail(err)
}

func (s *seeder) dependsOn(id, prerequisite string) {
	if s.err != nil {
		return
	}
	_, err := s.api.LinkTasks(s.ctx, connect.NewRequest(&v1.LinkTasksRequest{
		ClientId: client, TaskId: id, PrerequisiteTaskId: prerequisite, Kind: v1.LinkKind_LINK_KIND_DEPENDS_ON,
	}))
	s.fail(err)
}

func (s *seeder) remind(id string, at time.Time) {
	if s.err != nil {
		return
	}
	_, err := s.api.SetReminder(s.ctx, connect.NewRequest(&v1.SetReminderRequest{
		ClientId: client, TaskId: id, RemindAt: timestamppb.New(at),
	}))
	s.fail(err)
}

func (s *seeder) repeat(id string, r *v1.Recurrence) {
	if s.err != nil {
		return
	}
	_, err := s.api.SetRecurrence(s.ctx, connect.NewRequest(&v1.SetRecurrenceRequest{
		ClientId: client, TaskId: id, Recurrence: r,
	}))
	s.fail(err)
}

func daily() *v1.Recurrence {
	return &v1.Recurrence{Cadence: &v1.Recurrence_Daily_{Daily: &v1.Recurrence_Daily{}}}
}

func weekly(days ...dayofweek.DayOfWeek) *v1.Recurrence {
	return &v1.Recurrence{Cadence: &v1.Recurrence_Weekly_{Weekly: &v1.Recurrence_Weekly{Days: days}}}
}

const (
	high = v1.Priority_PRIORITY_HIGH
	med  = v1.Priority_PRIORITY_MEDIUM
	low  = v1.Priority_PRIORITY_LOW
	none = v1.Priority_PRIORITY_UNSPECIFIED
)

// done adds a task to d and completes it there, late in that day's afternoon.
func (s *seeder) done(d time.Time, hh int, title string, p v1.Priority) {
	s.at(d, 9, 0)
	id := s.add(d, title, p)
	s.at(d, hh, 20)
	s.complete(id)
}

func (s *seeder) plan(today time.Time) {
	monday := today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7))
	monthStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.Local)

	// Earlier this month: finished work, so the month view has history.
	history := []struct {
		title string
		p     v1.Priority
	}{
		{"Sprint planning", none},
		{"Review the Terraform plan for the VPC change", med},
		{"Upgrade Go to the latest release", low},
		{"Write the ADR for request tracing", high},
		{"Pair on the flaky integration test", med},
		{"Update the API changelog", low},
		{"Deploy the canary to eu-west-1", high},
		{"Review the retry policy PR", med},
		{"Clean up stale feature flags", low},
		{"Demo the new search filters", none},
		{"Rotate the staging database credentials", high},
		{"Grooming: payments backlog", none},
	}
	i := 0
	for d := monthStart; d.Before(monday); d = d.AddDate(0, 0, 1) {
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			continue
		}
		for n := 0; n < 1+d.Day()%3; n++ {
			h := history[i%len(history)]
			s.done(d, 11+n*2, h.title, h.p)
			i++
		}
	}

	// This week, before today.
	for d := monday; d.Before(today); d = d.AddDate(0, 0, 1) {
		switch d.Weekday() {
		case time.Monday:
			s.done(d, 10, "Sprint planning", none)
			s.done(d, 12, "Review the on-call handover notes", low)
			s.done(d, 16, "Merge the dependency bumps", low)
		case time.Tuesday:
			// Left unfinished: it carries over into today.
			s.at(d, 9, 0)
			s.add(d, "Answer the vendor security questionnaire", med)
			s.done(d, 11, "Profile the checkout service", high)
			s.done(d, 14, "Reply to the security review", med)
			s.done(d, 17, "Ship the feature flag for bulk export", med)
		default:
			s.done(d, 11, "Update the runbook for failovers", med)
			s.done(d, 15, "Review the retry policy PR", low)
		}
	}

	// Today.
	s.at(today, 8, 30)
	triage := s.add(today, "Triage new bug reports", low)
	s.at(today, 9, 40)
	s.complete(triage)
	s.at(today, 8, 35)

	design := s.add(today, "Review the rate limiter design doc", high)
	s.notes(design, "### Open questions\n\n"+
		"- Token bucket or sliding window?\n"+
		"- What happens when **Redis** is down?\n"+
		"- Per-tenant limits in v1, or later\n\n"+
		"[Design doc](https://example.com/docs/rate-limiter)")
	s.remind(design, today.Add(16*time.Hour+30*time.Minute))

	grpc := s.add(today, "Migrate the user service to gRPC", med)
	stubs := s.addUnder(today, "Generate the Go stubs", none, grpc)
	s.addUnder(today, "Switch the clients over", none, grpc)
	s.addUnder(today, "Remove the REST handlers", none, grpc)
	s.at(today, 10, 15)
	s.complete(stubs)
	s.start(grpc)

	race := s.add(today, "Fix the race in the session cache", med)
	s.phase(race, v1.Phase_PHASE_WAITING_FOR_REVIEW, "PR #482, waiting on Sam")

	sre := s.add(today, "Ask SRE about the alert thresholds", low)
	s.phase(sre, v1.Phase_PHASE_WAITING_FOR_FEEDBACK, "")

	oncall := s.add(today, "Check the on-call dashboard", none)
	s.repeat(oncall, daily())

	rollout := s.add(today, "Roll out v2.3 to production", high)
	s.blockedBy(rollout, race)

	postmortem := s.add(today, "Write the postmortem for INC-2291", med)
	s.notes(postmortem, "Timeline is in the incident channel. Action items:\n\n"+
		"1. Alert on queue depth, not only on errors\n"+
		"2. Add a load test for the retry storm\n\n"+
		"See the [dashboard](https://example.com/grafana/inc-2291).")

	s.at(today, 11, 5)
	bumps := s.add(today, "Merge the Renovate PRs", low)
	s.complete(bumps)

	// The days ahead.
	for d := today.AddDate(0, 0, 1); d.Before(monthStart.AddDate(0, 2, 0)); d = d.AddDate(0, 0, 1) {
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			continue
		}
		offset := int(d.Sub(today).Hours() / 24)
		s.at(today, 12, 0)
		switch offset {
		case 1:
			slides := s.add(d, "Prepare the architecture review slides", high)
			s.dependsOn(slides, design)
			s.add(d, "Benchmark the new serializer", med)
			s.add(d, "Read the Kafka upgrade notes", low)
		case 2:
			s.add(d, "Release notes for v2.3", med)
			s.add(d, "Clean up the staging namespaces", low)
		default:
			upcoming := []struct {
				title string
				p     v1.Priority
			}{
				{"Quarterly capacity planning", high},
				{"Kick off the search indexing spike", med},
				{"Interview: backend engineer", none},
				{"Review the cost report", low},
				{"Load test the new gateway", high},
				{"Write the onboarding guide for the CLI", med},
				{"Retro", none},
				{"Upgrade the Kubernetes clusters", high},
			}
			if offset%3 != 0 {
				u := upcoming[offset%len(upcoming)]
				s.add(d, u.title, u.p)
			}
			if offset%4 == 0 {
				u := upcoming[(offset+3)%len(upcoming)]
				s.add(d, u.title, u.p)
			}
		}
	}

	// A weekly 1:1 that starts next week on the same weekday as today.
	s.at(today, 12, 30)
	oneOnOne := s.add(today.AddDate(0, 0, 7), "1:1 with my manager", none)
	wd := int(today.Weekday()) // google.type.DayOfWeek counts Monday 1 to Sunday 7
	if wd == 0 {
		wd = 7
	}
	s.repeat(oneOnOne, weekly(dayofweek.DayOfWeek(wd)))
	s.at(today, 12, 45)
}
