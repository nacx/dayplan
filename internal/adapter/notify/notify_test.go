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

package notify_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/adapter/notify"
	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
	"github.com/nacx/dayplan/internal/testutil"
)

// now is Tuesday 1 December 2026, 09:00 local.
var now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)

const (
	taskA domain.ID = "00000000-0000-4000-8000-00000000000a"
	taskB domain.ID = "00000000-0000-4000-8000-00000000000b"
	taskC domain.ID = "00000000-0000-4000-8000-00000000000c"
	taskD domain.ID = "00000000-0000-4000-8000-00000000000d"
)

// wait bounds every wait for something Run does in its goroutine.
const wait = 5 * time.Second

// fakeReminders hands Run the channels the test queues on dues and subs, one per
// WatchReminders/Subscribe call, and records SetReminder calls.
type fakeReminders struct {
	dues chan chan core.DueReminder
	subs chan chan core.ChangeEvent

	mu     sync.Mutex
	set    []core.SetReminder
	setErr error
}

func newFakeReminders() *fakeReminders {
	return &fakeReminders{
		dues: make(chan chan core.DueReminder, 8),
		subs: make(chan chan core.ChangeEvent, 8),
	}
}

// WatchReminders returns the next queued channel, or a nil (never ready) one once ctx ends.
func (f *fakeReminders) WatchReminders(ctx context.Context) <-chan core.DueReminder {
	select {
	case ch := <-f.dues:
		return ch
	case <-ctx.Done():
		return nil
	}
}

// Subscribe returns the next queued channel, or a nil (never ready) one once ctx ends.
func (f *fakeReminders) Subscribe(ctx context.Context) <-chan core.ChangeEvent {
	select {
	case ch := <-f.subs:
		return ch
	case <-ctx.Done():
		return nil
	}
}

func (f *fakeReminders) SetReminder(_ context.Context, cmd core.SetReminder) (core.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.set = append(f.set, cmd)
	return core.Result{}, f.setErr
}

// fakeNotifier reports every call on a channel. Authorize blocks until unblock is closed, when
// set; Send fails with sendErr, when set.
type fakeNotifier struct {
	authorized chan struct{}
	sent       chan notify.Notification
	withdrawn  chan string
	unblock    chan struct{}
	sendErr    error
}

func newFakeNotifier() *fakeNotifier {
	return &fakeNotifier{
		authorized: make(chan struct{}, 8),
		sent:       make(chan notify.Notification, 64),
		withdrawn:  make(chan string, 64),
	}
}

func (n *fakeNotifier) Authorize() (bool, error) {
	n.authorized <- struct{}{}
	if n.unblock != nil {
		<-n.unblock
	}
	return true, nil
}

func (n *fakeNotifier) Send(x notify.Notification) error {
	n.sent <- x
	return n.sendErr
}

func (n *fakeNotifier) Withdraw(id string) { n.withdrawn <- id }

// syncBuffer is a log sink safe to read while Run writes.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// runFixture is Run over a fakeReminders and a fakeNotifier, with the first two streams queued.
type runFixture struct {
	r       *fakeReminders
	n       *fakeNotifier
	due     chan core.DueReminder
	changes chan core.ChangeEvent
	log     *syncBuffer
}

// startRun starts Run over unbuffered streams (a send returns once Run has received it) and
// stops it at the end of the test. setup may adjust the notifier before Run starts.
func startRun(t *testing.T, setup func(*fakeNotifier)) *runFixture {
	t.Helper()
	f := &runFixture{
		r:       newFakeReminders(),
		n:       newFakeNotifier(),
		due:     make(chan core.DueReminder),
		changes: make(chan core.ChangeEvent),
		log:     &syncBuffer{},
	}
	if setup != nil {
		setup(f.n)
	}
	f.r.dues <- f.due
	f.r.subs <- f.changes
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	log := slog.New(slog.NewTextHandler(f.log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	go func() {
		notify.Run(ctx, f.r, f.n, testutil.Fixed(now), log)
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(wait):
			t.Error("Run did not return after ctx was done")
		}
	})
	return f
}

func due(id domain.ID, title string) core.DueReminder {
	return core.DueReminder{TaskID: id, Title: title, Day: domain.DayOf(now), At: now}
}

// nextSent waits for the next Send.
func (f *runFixture) nextSent(t *testing.T) notify.Notification {
	t.Helper()
	select {
	case n := <-f.n.sent:
		return n
	case <-time.After(wait):
		t.Fatal("no notification sent")
		return notify.Notification{}
	}
}

// deliver sends due reminders for ids and waits until each is sent.
func (f *runFixture) deliver(t *testing.T, ids ...domain.ID) {
	t.Helper()
	for _, id := range ids {
		f.due <- due(id, "Task")
		if got := f.nextSent(t); got.ID != string(id) {
			t.Fatalf("sent %q, want %q", got.ID, id)
		}
	}
}

// waitAuthorized waits for a call to Authorize.
func (f *runFixture) waitAuthorized(t *testing.T) {
	t.Helper()
	select {
	case <-f.n.authorized:
	case <-time.After(wait):
		t.Fatal("Authorize was not called")
	}
}

// noAuthorize checks that Authorize isn't called within a short grace period (the call runs
// in its own goroutine, so nothing else can be waited on).
func (f *runFixture) noAuthorize(t *testing.T) {
	t.Helper()
	select {
	case <-f.n.authorized:
		t.Fatal("Authorize was called")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestRunSendsDueReminders(t *testing.T) {
	f := startRun(t, nil)
	day := domain.NewDay(2026, 11, 30)
	f.due <- core.DueReminder{TaskID: taskA, Title: "Call Ann", Day: day, At: now}
	want := notify.Notification{ID: string(taskA), Title: "Call Ann", Day: "2026-11-30"}
	if got := f.nextSent(t); got != want {
		t.Fatalf("sent %+v, want %+v", got, want)
	}
}

func TestRunMarksLateReminders(t *testing.T) {
	f := startRun(t, nil)
	f.due <- core.DueReminder{TaskID: taskA, Title: "Call Ann", Day: domain.DayOf(now), At: now.Add(-time.Hour), Late: true}
	if got := f.nextSent(t); got.Body != "Was due 08:00" {
		t.Fatalf("body %q, want %q", got.Body, "Was due 08:00")
	}
}

func TestRunTitlesBlankTasks(t *testing.T) {
	f := startRun(t, nil)
	for _, title := range []string{"", "   "} {
		f.due <- due(taskA, title)
		if got := f.nextSent(t); got.Title != "Untitled task" {
			t.Fatalf("title %q for %q, want %q", got.Title, title, "Untitled task")
		}
	}
}

// AC-21: nothing asks for permission until a reminder is set or comes due, and then only once.
func TestRunAuthorizesOnFirstActiveReminder(t *testing.T) {
	f := startRun(t, nil)
	task := domain.Task{ID: taskA, Title: "Call Ann"}
	f.changes <- core.ChangeEvent{Revision: 1} // the baseline
	f.changes <- core.ChangeEvent{Revision: 2, Upserted: []domain.Task{task}, Relations: map[domain.ID]core.Relations{taskA: {}}}
	f.noAuthorize(t)

	set := core.ChangeEvent{Revision: 3, Upserted: []domain.Task{task}, Relations: map[domain.ID]core.Relations{taskA: {Reminder: now.Add(time.Hour)}}}
	f.changes <- set
	f.waitAuthorized(t)
	f.changes <- set
	f.deliver(t, taskA)
	f.noAuthorize(t)
}

func TestRunAuthorizesOnFirstDueReminder(t *testing.T) {
	f := startRun(t, nil)
	f.deliver(t, taskA)
	f.waitAuthorized(t)
	f.deliver(t, taskB)
	f.noAuthorize(t)
}

// A permission prompt left open never holds up delivery.
func TestRunDoesNotWaitForSlowAuthorize(t *testing.T) {
	unblock := make(chan struct{})
	t.Cleanup(func() { close(unblock) })
	f := startRun(t, func(n *fakeNotifier) { n.unblock = unblock })
	f.deliver(t, taskA)
	f.waitAuthorized(t) // and still blocked in it
	f.deliver(t, taskB, taskC)
	f.deliver(t, taskA)
	f.changes <- core.ChangeEvent{Revision: 2, Removed: []domain.ID{taskB}}
	if got := <-f.n.withdrawn; got != string(taskB) {
		t.Fatalf("withdrew %q, want %q", got, taskB)
	}
}

// AC-11: completing or deleting a task withdraws its delivered notification, and only that.
func TestRunWithdrawsOnCompleteAndRemove(t *testing.T) {
	f := startRun(t, nil)
	f.deliver(t, taskA, taskB, taskC)
	done := func(id domain.ID) domain.Task { return domain.Task{ID: id, Phase: domain.PhaseDone} }
	f.changes <- core.ChangeEvent{
		Revision: 2,
		Upserted: []domain.Task{done(taskA), {ID: taskC}, done(taskD)}, // C edited, D never delivered
		Removed:  []domain.ID{taskB, "00000000-0000-4000-8000-0000000000ff"},
	}
	f.changes <- core.ChangeEvent{Revision: 3, Upserted: []domain.Task{done(taskA)}} // already withdrawn
	f.changes <- core.ChangeEvent{Revision: 4, Removed: []domain.ID{taskC}}          // a sync point

	var got []string
	for range 3 {
		select {
		case id := <-f.n.withdrawn:
			got = append(got, id)
		case <-time.After(wait):
			t.Fatalf("withdrew %v, want 3", got)
		}
	}
	slices.Sort(got)
	if want := []string{string(taskA), string(taskB), string(taskC)}; !slices.Equal(got, want) {
		t.Fatalf("withdrew %v, want %v", got, want)
	}
	select {
	case id := <-f.n.withdrawn:
		t.Fatalf("withdrew %q again", id)
	default:
	}
}

// The core queues a reminder before it publishes a later completion of its task; Run sends
// the reminder first even when both are waiting, so the withdrawal isn't lost.
func TestRunSendsBeforeWithdrawing(t *testing.T) {
	for i := range 20 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			r, n := newFakeReminders(), newFakeNotifier()
			dueCh := make(chan core.DueReminder, 1)
			changes := make(chan core.ChangeEvent, 1)
			dueCh <- due(taskA, "Call Ann")
			changes <- core.ChangeEvent{Revision: 2, Upserted: []domain.Task{{ID: taskA, Phase: domain.PhaseDone}}}
			r.dues <- dueCh
			r.subs <- changes
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			go notify.Run(ctx, r, n, testutil.Fixed(now), slog.New(slog.DiscardHandler))
			select {
			case id := <-n.withdrawn:
				if id != string(taskA) {
					t.Fatalf("withdrew %q, want %q", id, taskA)
				}
			case <-time.After(wait):
				t.Fatal("the completed task's notification was not withdrawn")
			}
		})
	}
}

// A failed Send is logged at Warn with the task ID only, and isn't retried or withdrawn.
func TestRunLogsSendErrors(t *testing.T) {
	f := startRun(t, func(n *fakeNotifier) { n.sendErr = errors.New("notifications denied") })
	f.due <- due(taskA, "Secret title")
	f.nextSent(t)
	f.changes <- core.ChangeEvent{Revision: 2, Removed: []domain.ID{taskA}}
	f.changes <- core.ChangeEvent{Revision: 3} // a sync point: the removal was handled
	select {
	case id := <-f.n.withdrawn:
		t.Fatalf("withdrew %q, which was never shown", id)
	default:
	}
	log := f.log.String()
	if !strings.Contains(log, "level=WARN") || !strings.Contains(log, string(taskA)) || !strings.Contains(log, "notifications denied") {
		t.Fatalf("log = %q, want the error at Warn with the task ID", log)
	}
	if strings.Contains(log, "Secret") {
		t.Fatalf("log = %q, must not carry the title", log)
	}
	select {
	case n := <-f.n.sent:
		t.Fatalf("sent %+v again", n)
	default:
	}
}

// A stream the core drops (a slow consumer) is watched again, and delivery goes on.
func TestRunResubscribesWhenStreamsClose(t *testing.T) {
	f := startRun(t, nil)
	f.deliver(t, taskA)

	due2 := make(chan core.DueReminder)
	f.r.dues <- due2
	close(f.due)
	due2 <- due(taskB, "Task") // blocks until Run watches again
	if got := f.nextSent(t); got.ID != string(taskB) {
		t.Fatalf("sent %q, want %q", got.ID, taskB)
	}

	changes2 := make(chan core.ChangeEvent)
	f.r.subs <- changes2
	close(f.changes)
	changes2 <- core.ChangeEvent{Revision: 5, Removed: []domain.ID{taskA}}
	select {
	case id := <-f.n.withdrawn:
		if id != string(taskA) {
			t.Fatalf("withdrew %q, want %q", id, taskA)
		}
	case <-time.After(wait):
		t.Fatal("no withdrawal after resubscribing")
	}
	if got := strings.Count(f.log.String(), "level=WARN"); got != 2 {
		t.Fatalf("log = %q, want one Warn per dropped stream", f.log.String())
	}
}

func TestRunReturnsWhenCtxIsDone(t *testing.T) {
	r, n := newFakeReminders(), newFakeNotifier()
	dueCh, changes := make(chan core.DueReminder), make(chan core.ChangeEvent)
	r.dues <- dueCh
	r.subs <- changes
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		notify.Run(ctx, r, n, testutil.Fixed(now), slog.New(slog.DiscardHandler))
		close(done)
	}()
	dueCh <- due(taskA, "Task") // Run is reading
	cancel()
	// The core closes the streams when ctx ends; Run must not watch again.
	close(dueCh)
	close(changes)
	select {
	case <-done:
	case <-time.After(wait):
		t.Fatal("Run did not return after ctx was done")
	}
}

// AC-15, AC-16: a snooze sets the task's reminder through the core as the shell; when the task
// is done or gone the error is only logged at Debug.
func TestRespond(t *testing.T) {
	tests := []struct {
		name    string
		resp    notify.Response
		setErr  error
		wantSet []core.SetReminder
		wantLog string
	}{
		{
			name:    "10 minutes",
			resp:    notify.Response{TaskID: string(taskA), Snooze: domain.SnoozeTenMinutes},
			wantSet: []core.SetReminder{{Client: notify.ShellClient, ID: taskA, At: now.Add(10 * time.Minute)}},
		},
		{
			name:    "1 hour",
			resp:    notify.Response{TaskID: string(taskA), Snooze: domain.SnoozeOneHour},
			wantSet: []core.SetReminder{{Client: notify.ShellClient, ID: taskA, At: now.Add(time.Hour)}},
		},
		{
			name:    "until tomorrow",
			resp:    notify.Response{TaskID: string(taskA), Snooze: domain.SnoozeTomorrow},
			wantSet: []core.SetReminder{{Client: notify.ShellClient, ID: taskA, At: now.AddDate(0, 0, 1)}},
		},
		{
			name:    "completed task",
			resp:    notify.Response{TaskID: string(taskA), Snooze: domain.SnoozeOneHour},
			setErr:  fmt.Errorf("set reminder: %w", core.ErrPrecondition),
			wantSet: []core.SetReminder{{Client: notify.ShellClient, ID: taskA, At: now.Add(time.Hour)}},
			wantLog: "level=DEBUG",
		},
		{
			name:    "deleted task",
			resp:    notify.Response{TaskID: string(taskA), Snooze: domain.SnoozeTenMinutes},
			setErr:  core.ErrNotFound,
			wantSet: []core.SetReminder{{Client: notify.ShellClient, ID: taskA, At: now.Add(10 * time.Minute)}},
			wantLog: "level=DEBUG",
		},
		{
			name: "open is the shell's",
			resp: notify.Response{TaskID: string(taskA), Open: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newFakeReminders()
			r.setErr = tt.setErr
			var log bytes.Buffer
			logger := slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug}))
			notify.Respond(context.Background(), r, testutil.Fixed(now), tt.resp, logger)
			if !slices.EqualFunc(r.set, tt.wantSet, func(a, b core.SetReminder) bool {
				return a.Client == b.Client && a.ID == b.ID && a.At.Equal(b.At)
			}) {
				t.Fatalf("SetReminder calls = %+v, want %+v", r.set, tt.wantSet)
			}
			if tt.wantLog == "" {
				if log.Len() != 0 {
					t.Fatalf("log = %q, want nothing", log.String())
				}
				return
			}
			if !strings.Contains(log.String(), tt.wantLog) || !strings.Contains(log.String(), string(taskA)) ||
				strings.Count(log.String(), "\n") != 1 {
				t.Fatalf("log = %q, want one %s line with the task ID", log.String(), tt.wantLog)
			}
		})
	}
}

func TestBody(t *testing.T) {
	tests := []struct {
		name string
		at   time.Time
		late bool
		want string
	}{
		{"on time", now, false, ""},
		{"late today", time.Date(2026, 12, 1, 8, 5, 0, 0, time.Local), true, "Was due 08:05"},
		{"late from yesterday", time.Date(2026, 11, 30, 17, 30, 0, 0, time.Local), true, "Was due Mon 17:30"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := notify.Body(core.DueReminder{TaskID: taskA, At: tt.at, Late: tt.late}, now)
			if got != tt.want {
				t.Fatalf("Body = %q, want %q", got, tt.want)
			}
		})
	}
}
