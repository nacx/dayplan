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

// Command androidpeer is the host test peer of the Android instrumented sync tests
// (docs/adr/0040-android-sync-triggers-and-discovery.md): a sync worker the emulator reaches at
// 10.0.2.2, a second replica paired with it as its first device (the bridge, as the phone runs
// it), and a small HTTP control API the tests call:
//
//	GET  /link          a fresh pairing link naming the worker at 10.0.2.2:<port>
//	GET  /tasks         the peer's tasks for today, one title per line
//	GET  /collapsed     the titles of the peer's collapsed tasks for today
//	GET  /states        the peer's tasks for today, one "title<TAB>phase<TAB>priority" per line
//	POST /add?title=T   adds a task for today on the peer (it syncs to the worker)
//	POST /clear         deletes every task of the peer's today (the deletions sync)
//	POST /remind?title=T&at=MS          sets the reminder of today's task T to Unix ms MS
//	POST /clear-reminder?title=T        clears the reminder of today's task T
//	POST /complete?title=T              completes today's task T
//	GET  /reminder?title=T              today's task T's pending reminder (Unix ms), or "none"
//	POST /revoke        revokes every device but the peer
//	POST /hang          new connections to the worker are accepted and never answered
//	POST /resume        connections reach the worker again
//
// It keeps everything in a fresh temporary directory and is for local tests only.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/internal/syncworker"
	"github.com/nacx/dayplan/mobile/bridge"
)

// peerName names the peer replica on the worker; /revoke keeps it.
const peerName = "androidpeer"

const unaryHeaders = "Content-Type: application/proto\nConnect-Protocol-Version: 1"

func main() {
	port := flag.Int("port", 7543, "the worker's port on the host's loopback (the emulator dials 10.0.2.2:<port>)")
	control := flag.Int("control", 7544, "the control API's port on the host's loopback")
	host := flag.String("host", "10.0.2.2", "the worker address pairing links name")
	flag.Parse()
	if err := run(*port, *control, *host); err != nil {
		log.Fatal(err)
	}
}

func run(port, control int, host string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dir, err := os.MkdirTemp("", "androidpeer-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	// Loopback only: the emulator reaches the host's loopback at 10.0.2.2, and the control API
	// (unauthenticated, it mints pairing links) must not be reachable from the LAN.
	outer, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	st, err := start(ctx, dir, outer, fmt.Sprintf("%s:%d", host, port), logger)
	if err != nil {
		return err
	}
	defer st.close()
	cs := &http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", control), Handler: st.api.mux(), ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = cs.ListenAndServe() }()
	defer func() { _ = cs.Close() }()
	logger.Info("androidpeer ready", "worker", st.api.addr, "control", control)
	<-ctx.Done()
	return nil
}

// stack is the worker, its relay and the paired peer replica.
type stack struct {
	api   *api
	close func()
}

// start opens the worker in dir behind a relay accepting on outer (closed by the stack), and
// pairs the peer replica; pairing links name advertised.
func start(ctx context.Context, dir string, outer net.Listener, advertised string, logger *slog.Logger) (*stack, error) {
	closers := []func(){func() { _ = outer.Close() }}
	closeAll := func() {
		for i := len(closers) - 1; i >= 0; i-- {
			closers[i]()
		}
	}
	w, err := syncworker.Open(ctx, dir+"/worker")
	if err != nil {
		return nil, fmt.Errorf("open worker: %w", err)
	}
	closers = append(closers, func() { _ = w.Close() })
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		closeAll()
		return nil, err
	}
	srv := w.NewServer(logger)
	go func() { _ = srv.ServeTLS(inner, "", "") }()
	closers = append(closers, func() { _ = srv.Close() })
	r := &relay{to: inner.Addr().String()}
	go r.serve(outer)
	peer, err := pairPeer(ctx, w, dir, inner.Addr().String())
	if err != nil {
		closeAll()
		return nil, err
	}
	closers = append(closers, func() { _ = peer.Close() })
	return &stack{api: &api{w: w, peer: peer, relay: r, addr: advertised}, close: closeAll}, nil
}

// pairPeer opens the peer replica and joins the worker as its first device, syncing continuously.
func pairPeer(ctx context.Context, w *syncworker.Worker, dir, workerAddr string) (*bridge.Core, error) {
	peer, err := bridge.Open(dir+"/peer.db", peerName, "", nil, nil)
	if err != nil {
		return nil, fmt.Errorf("open the peer replica: %w", err)
	}
	code, err := w.SetupCode(ctx)
	if err != nil {
		return nil, err
	}
	link, err := synclink.Link{Kind: synclink.KindSetup, Addresses: []string{workerAddr}, Fingerprint: w.Fingerprint(), Code: code}.Encode()
	if err != nil {
		return nil, err
	}
	if _, err := call(peer, dayplanv1connect.SyncControlServiceJoinWorkerProcedure, &dayplanv1.JoinWorkerRequest{Link: link}, &dayplanv1.JoinWorkerResponse{}); err != nil {
		return nil, fmt.Errorf("pair the peer: %w", err)
	}
	peer.StartSync()
	return peer, nil
}

// call sends req through the bridge and decodes a 200 answer into res.
func call(c *bridge.Core, procedure string, req, res proto.Message) (*bridge.Response, error) {
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, err
	}
	r, err := c.Call(http.MethodPost, procedure, unaryHeaders, body)
	if err != nil {
		return nil, err
	}
	if r.Status != http.StatusOK {
		return r, fmt.Errorf("%s: %d %s", procedure, r.Status, r.Body)
	}
	return r, proto.Unmarshal(r.Body, res)
}

// api is the control API.
type api struct {
	w     *syncworker.Worker
	peer  *bridge.Core
	relay *relay
	addr  string
}

func (a *api) mux() *http.ServeMux {
	m := http.NewServeMux()
	m.HandleFunc("GET /link", a.link)
	m.HandleFunc("GET /tasks", func(rw http.ResponseWriter, r *http.Request) { a.tasks(rw, r, false) })
	m.HandleFunc("GET /collapsed", func(rw http.ResponseWriter, r *http.Request) { a.tasks(rw, r, true) })
	m.HandleFunc("GET /states", a.states)
	m.HandleFunc("POST /add", a.add)
	m.HandleFunc("POST /revoke", a.revoke)
	m.HandleFunc("POST /clear", a.clear)
	m.HandleFunc("POST /remind", a.remind)
	m.HandleFunc("POST /clear-reminder", a.clearReminder)
	m.HandleFunc("POST /complete", a.complete)
	m.HandleFunc("GET /reminder", a.reminder)
	m.HandleFunc("POST /hang", func(rw http.ResponseWriter, _ *http.Request) {
		a.relay.hang.Store(true)
		_, _ = io.WriteString(rw, "ok\n")
	})
	m.HandleFunc("POST /resume", func(rw http.ResponseWriter, _ *http.Request) {
		a.relay.hang.Store(false)
		_, _ = io.WriteString(rw, "ok\n")
	})
	return m
}

func (a *api) link(rw http.ResponseWriter, r *http.Request) {
	code, _, err := a.w.CreatePairingCode(r.Context())
	if err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	link, err := synclink.Link{Kind: synclink.KindPair, Addresses: []string{a.addr}, Fingerprint: a.w.Fingerprint(), Code: code}.Encode()
	if err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = io.WriteString(rw, link+"\n")
}

func today() *date.Date {
	now := time.Now()
	return &date.Date{Year: int32(now.Year()), Month: int32(now.Month()), Day: int32(now.Day())} //nolint:gosec // calendar values fit in int32
}

// tasks writes the titles of the peer's tasks for today, only the collapsed ones when collapsed.
func (a *api) tasks(rw http.ResponseWriter, _ *http.Request, collapsed bool) {
	var res dayplanv1.GetSnapshotResponse
	if _, err := call(a.peer, dayplanv1connect.PlannerServiceGetSnapshotProcedure, &dayplanv1.GetSnapshotRequest{From: today(), To: today()}, &res); err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	var b strings.Builder
	for _, t := range res.GetTasks() {
		if !collapsed || t.GetCollapsed() {
			b.WriteString(t.GetTitle() + "\n")
		}
	}
	_, _ = io.WriteString(rw, b.String())
}

// states writes the peer's tasks for today, one "title<TAB>phase<TAB>priority" line each (the
// enum names, e.g. "Report\tPHASE_DONE\tPRIORITY_HIGH").
func (a *api) states(rw http.ResponseWriter, _ *http.Request) {
	var res dayplanv1.GetSnapshotResponse
	if _, err := call(a.peer, dayplanv1connect.PlannerServiceGetSnapshotProcedure, &dayplanv1.GetSnapshotRequest{From: today(), To: today()}, &res); err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	var b strings.Builder
	for _, t := range res.GetTasks() {
		_, _ = fmt.Fprintf(&b, "%s\t%s\t%s\n", t.GetTitle(), t.GetPhase(), t.GetPriority())
	}
	_, _ = io.WriteString(rw, b.String())
}

func (a *api) add(rw http.ResponseWriter, r *http.Request) {
	title := r.URL.Query().Get("title")
	if title == "" {
		http.Error(rw, "title is required", http.StatusBadRequest)
		return
	}
	var res dayplanv1.AddTaskResponse
	if _, err := call(a.peer, dayplanv1connect.PlannerServiceAddTaskProcedure, &dayplanv1.AddTaskRequest{ClientId: peerName, Title: title, Day: today()}, &res); err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = io.WriteString(rw, res.GetTask().GetId()+"\n")
}

func (a *api) clear(rw http.ResponseWriter, _ *http.Request) {
	var res dayplanv1.GetSnapshotResponse
	if _, err := call(a.peer, dayplanv1connect.PlannerServiceGetSnapshotProcedure, &dayplanv1.GetSnapshotRequest{From: today(), To: today()}, &res); err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	n := 0
	for _, t := range res.GetTasks() {
		if t.GetParentId() != "" {
			continue // deleted with its parent
		}
		if _, err := call(a.peer, dayplanv1connect.PlannerServiceDeleteTaskProcedure, &dayplanv1.DeleteTaskRequest{ClientId: peerName, TaskId: t.GetId()}, &dayplanv1.DeleteTaskResponse{}); err != nil {
			http.Error(rw, err.Error(), http.StatusInternalServerError)
			return
		}
		n++
	}
	_, _ = fmt.Fprintf(rw, "%d\n", n)
}

// find returns today's task of the peer titled as the request's title parameter.
func (a *api) find(r *http.Request) (*dayplanv1.Task, error) {
	title := r.URL.Query().Get("title")
	var res dayplanv1.GetSnapshotResponse
	if _, err := call(a.peer, dayplanv1connect.PlannerServiceGetSnapshotProcedure, &dayplanv1.GetSnapshotRequest{From: today(), To: today()}, &res); err != nil {
		return nil, err
	}
	for _, t := range res.GetTasks() {
		if t.GetTitle() == title {
			return t, nil
		}
	}
	return nil, fmt.Errorf("no task %q today", title)
}

// remind sets the reminder of a task (reminder tests: the phone learns it through sync).
func (a *api) remind(rw http.ResponseWriter, r *http.Request) {
	t, err := a.find(r)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusNotFound)
		return
	}
	var ms int64
	if _, err := fmt.Sscan(r.URL.Query().Get("at"), &ms); err != nil {
		http.Error(rw, "at must be Unix milliseconds", http.StatusBadRequest)
		return
	}
	req := &dayplanv1.SetReminderRequest{ClientId: peerName, TaskId: t.GetId(), RemindAt: timestamppb.New(time.UnixMilli(ms))}
	if _, err := call(a.peer, dayplanv1connect.PlannerServiceSetReminderProcedure, req, &dayplanv1.SetReminderResponse{}); err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = io.WriteString(rw, "ok\n")
}

// clearReminder clears a task's reminder (it counts as cleared elsewhere for the phone).
func (a *api) clearReminder(rw http.ResponseWriter, r *http.Request) {
	t, err := a.find(r)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusNotFound)
		return
	}
	req := &dayplanv1.ClearReminderRequest{ClientId: peerName, TaskId: t.GetId()}
	if _, err := call(a.peer, dayplanv1connect.PlannerServiceClearReminderProcedure, req, &dayplanv1.ClearReminderResponse{}); err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = io.WriteString(rw, "ok\n")
}

// complete completes a task on the peer.
func (a *api) complete(rw http.ResponseWriter, r *http.Request) {
	t, err := a.find(r)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusNotFound)
		return
	}
	req := &dayplanv1.CompleteTaskRequest{ClientId: peerName, TaskId: t.GetId()}
	if _, err := call(a.peer, dayplanv1connect.PlannerServiceCompleteTaskProcedure, req, &dayplanv1.CompleteTaskResponse{}); err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = io.WriteString(rw, "ok\n")
}

// reminder writes a task's pending reminder in Unix ms, or "none" (consumed, cleared or never set).
func (a *api) reminder(rw http.ResponseWriter, r *http.Request) {
	t, err := a.find(r)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusNotFound)
		return
	}
	if t.GetRemindAt() == nil {
		_, _ = io.WriteString(rw, "none\n")
		return
	}
	_, _ = fmt.Fprintf(rw, "%d\n", t.GetRemindAt().AsTime().UnixMilli())
}

func (a *api) revoke(rw http.ResponseWriter, r *http.Request) {
	devices, err := a.w.Devices(r.Context())
	if err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
	n := 0
	for _, d := range devices {
		if d.Name != peerName {
			if err := a.w.Revoke(r.Context(), d.ID); err != nil && !errors.Is(err, syncworker.ErrNotFound) {
				http.Error(rw, err.Error(), http.StatusInternalServerError)
				return
			}
			n++
		}
	}
	_, _ = fmt.Fprintf(rw, "%d\n", n)
}

// relay forwards TCP connections to the worker, or, while hang is set, accepts and holds them.
type relay struct {
	to   string
	hang atomic.Bool
}

func (r *relay) serve(ln net.Listener) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go r.handle(c)
	}
}

func (r *relay) handle(c net.Conn) {
	defer func() { _ = c.Close() }()
	if r.hang.Load() {
		_, _ = io.Copy(io.Discard, c) // never answers; ends when the client gives up
		return
	}
	up, err := net.Dial("tcp", r.to)
	if err != nil {
		return
	}
	defer func() { _ = up.Close() }()
	go func() { _, _ = io.Copy(up, c) }()
	_, _ = io.Copy(c, up)
}
