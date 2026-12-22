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

// Command server runs the real core and the built UI over plain HTTP for the end-to-end tests
// in test/e2e. It is test-only: it listens on 127.0.0.1 only and exposes control endpoints
// that reset the database, move the clock, delay API calls and make writes fail:
//
//	POST /__e2e/reset?now=<RFC3339>  fresh temp SQLite and core, clock at now
//	POST /__e2e/clock?now=<RFC3339>  move the core's clock
//	POST /__e2e/delay?ms=<n>         delay every API call by n ms
//	POST /__e2e/fail?n=<k>           make the next k store writes fail
//	GET  /__e2e/reports              the UI's error and ready reports since the last reset
//	GET  /__e2e/notifications        the reminders shown and withdrawn since the last reset
//	POST /__e2e/respond              snooze a notification ({"taskId", "snooze": "10m"|"1h"|"tomorrow"})
//
// With -instances N it serves N independent copies of all that (each with its own database,
// core, clock, delay and failures) on N consecutive ports from -addr's, one per Playwright
// worker, so the specs run in parallel without sharing state.
//
// See test/e2e/README.md.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := flag.String("addr", "127.0.0.1:4791", "address of the first instance (host must be 127.0.0.1)")
	instances := flag.Int("instances", 1, "independent servers to run, on consecutive ports from -addr's")
	ui := flag.String("ui", "ui/dist", "directory with the built UI")
	flag.Parse()

	if err := loopbackOnly(*addr); err != nil {
		return err
	}
	if *instances < 1 || *instances > 64 {
		return fmt.Errorf("instances %d: want 1 to 64", *instances)
	}
	if _, err := os.Stat(*ui); err != nil {
		return fmt.Errorf("built UI not found (run `make ui-build`): %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dataDir, err := os.MkdirTemp("", "dayplan-e2e-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dataDir) }()

	// Bind every port before serving any, so once the first instance answers (what Playwright
	// waits for) every other one accepts connections too.
	host, first, _ := net.SplitHostPort(*addr)
	base, _ := strconv.Atoi(first)
	listeners := make([]net.Listener, 0, *instances)
	defer func() {
		for _, l := range listeners {
			_ = l.Close()
		}
	}()
	for i := range *instances {
		l, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(base+i)))
		if err != nil {
			return err
		}
		listeners = append(listeners, l)
	}

	errc := make(chan error, *instances)
	servers := make([]*http.Server, 0, *instances)
	for i, l := range listeners {
		app := newServer(filepath.Join(dataDir, strconv.Itoa(i)), os.DirFS(*ui))
		defer app.close()
		if err := app.reset(ctx, time.Now()); err != nil {
			return err
		}
		srv := &http.Server{Handler: app.routes(), ReadHeaderTimeout: 10 * time.Second}
		servers = append(servers, srv)
		go func() { errc <- srv.Serve(l) }()
		log.Printf("e2e server on http://%s", l.Addr())
	}

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, srv := range servers {
			if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
				return err
			}
		}
		return nil
	}
}

// loopbackOnly refuses any address that is not on 127.0.0.1: the control endpoints must never
// be reachable from another machine.
func loopbackOnly(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("addr %q: %w", addr, err)
	}
	if host != "127.0.0.1" {
		return fmt.Errorf("addr %q: the e2e server only listens on 127.0.0.1", addr)
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return fmt.Errorf("addr %q: bad port: %w", addr, err)
	}
	return nil
}
