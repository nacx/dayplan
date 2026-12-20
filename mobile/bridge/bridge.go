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

// Package bridge is the Android composition root (docs/adr/0028-android-shell.md,
// docs/adr/0038-android-composition-and-build.md): bound with gomobile into the app's AAR, it wires
// the core like main.go and exposes its Connect services as an in-process HTTP transport.
//
// Only gomobile-friendly types cross the boundary: strings, []byte, ints, exported structs of those,
// and interfaces implemented in Kotlin for callbacks. Headers travel as "Name: value" lines.
package bridge

import "errors"

// Error messages Kotlin matches: gomobile turns a returned error into a java.lang.Exception carrying
// its message.
const (
	// ErrClosedMessage is returned by Call, StartStream and SyncOnce after Close.
	ErrClosedMessage = "dayplan core is closed"
	// ErrNotPairedMessage is returned by SyncOnce while the replica is not paired.
	ErrNotPairedMessage = "sync is not paired"
	// ErrSyncRunningMessage is returned by SyncOnce while StartSync's loop runs (it already syncs).
	ErrSyncRunningMessage = "sync is already running"
)

var errNotImplemented = errors.New("not implemented")

// LogSink receives the core's log lines; implemented in Kotlin. level is slog's (-4 debug, 0 info,
// 4 warn, 8 error). Calls come from Go goroutines, possibly concurrently.
type LogSink interface {
	Log(level int, message string)
}

// StreamListener receives a streaming response, in order: OnHeaders once, OnData per flushed chunk,
// OnEnd exactly once (also after Cancel or Close). Called from a Go goroutine.
type StreamListener interface {
	OnHeaders(status int, headers string)
	OnData(chunk []byte)
	OnEnd(trailers string, errMessage string)
}

// Response is a complete unary response. Headers are "Name: value" lines, one per value.
type Response struct {
	Status  int
	Headers string
	Body    []byte
}

// Stream is an in-flight server stream.
type Stream struct{}

// Cancel ends the stream; the listener still gets OnEnd exactly once. It is idempotent and never
// blocks: it only cancels the stream's context, so it is safe to call from inside OnData.
func (s *Stream) Cancel() {}

// Core is one open replica: the core, its store, its sync client and its sync control.
type Core struct {
	// OpenMillis is Open's duration: store open, migrations and loading the core.
	OpenMillis int64
}

// Open opens (or creates) the replica at dbPath and wires it like main.go. deviceName names this
// device when it pairs (the phone's model; blank falls back to "Android phone"). log may be nil
// (discard). It never touches the network: the sync loop starts only with StartSync.
func Open(dbPath, deviceName string, log LogSink) (*Core, error) {
	_, _, _ = dbPath, deviceName, log
	return nil, errNotImplemented
}

// Call serves one unary request through the core's Connect services (PlannerService and
// SyncControlService). body is used only during the call. A handler panic is answered as a Connect
// "internal" error response. After Close it returns ErrClosedMessage.
func (c *Core) Call(method, path, headers string, body []byte) (*Response, error) {
	_, _, _, _ = method, path, headers, body
	return nil, errNotImplemented
}

// StartStream serves a server-streaming request on a goroutine, delivering the response to l as it
// is flushed. body is copied before StartStream returns (ADR 0028: copy what you keep). After Close
// it returns ErrClosedMessage.
func (c *Core) StartStream(method, path, headers string, body []byte, l StreamListener) (*Stream, error) {
	_, _, _, _, _ = method, path, headers, body, l
	return nil, errNotImplemented
}

// StartSync starts the sync loop. It is idempotent, idle while unpaired, and a no-op after Close.
func (c *Core) StartSync() {}

// StopSync stops the sync loop. It is idempotent, returns within about a second, and is a no-op
// after Close.
func (c *Core) StopSync() {}

// SyncOnce runs one sync pass now and returns its error: ErrNotPairedMessage while unpaired,
// ErrSyncRunningMessage while StartSync's loop runs, ErrClosedMessage after Close, otherwise the
// pass's own error (offline, unauthorized, worker error).
func (c *Core) SyncOnce() error {
	return errNotImplemented
}

// Close stops sync, ends every open stream (each listener gets OnEnd once), waits for in-flight
// calls and passes, and closes the store. A second Close returns nil.
func (c *Core) Close() error {
	return errNotImplemented
}
