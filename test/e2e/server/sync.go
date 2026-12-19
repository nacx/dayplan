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

package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"sync"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/adapter/syncclient"
	"github.com/nacx/dayplan/internal/synchub"
	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/internal/syncworker"
)

// The sync panel's e2e knobs (ADR 0036): another hub to join (a worker on loopback standing in
// for another Mac), a hub advertised on the fake local network, and a device paired with this
// Mac's hub.

// otherHub is the worker standing in for another Mac's hub; one per reset.
type otherHub struct {
	mu   sync.Mutex
	w    *syncworker.Worker
	srv  *http.Server
	ln   net.Listener
	key  []byte
	port int
}

// otherHubFor returns the reset's other hub, starting it on first use.
func (s *server) otherHubFor(ctx context.Context) (*otherHub, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.other != nil {
		return s.other, nil
	}
	dir := filepath.Join(s.dataDir, strconv.Itoa(s.resets), "other-hub")
	w, err := syncworker.Open(ctx, dir, syncworker.WithClock(s.clock))
	if err != nil {
		return nil, err
	}
	if _, _, err := w.RegisterDevice(ctx, "Studio Mac"); err != nil {
		return nil, err
	}
	key := make([]byte, synclink.KeyLen)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	o := &otherHub{w: w, key: key}
	if err := o.start(); err != nil {
		return nil, err
	}
	s.other = o
	return o, nil
}

// start listens on loopback (the same port again after a stop).
func (o *otherHub) start() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:"+strconv.Itoa(o.port))
	if err != nil {
		return err
	}
	o.ln, o.port = ln, ln.Addr().(*net.TCPAddr).Port
	o.srv = o.w.NewServer(slog.Default())
	go func() { _ = o.srv.ServeTLS(ln, "", "") }()
	return nil
}

// stop closes the listener (devices go offline).
func (o *otherHub) stop() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.srv != nil {
		_ = o.srv.Close()
		o.srv = nil
	}
}

func (o *otherHub) close() {
	o.stop()
	_ = o.w.Close()
}

// link returns a pairing link to the other hub with a fresh code, used up first when consumed.
func (o *otherHub) link(ctx context.Context, consumed bool) (string, error) {
	code, _, err := o.w.CreatePairingCode(ctx)
	if err != nil {
		return "", err
	}
	if consumed {
		if _, _, err := o.w.Pair(ctx, code, "someone else"); err != nil {
			return "", err
		}
	}
	return synclink.Link{
		Kind: synclink.KindPair, Addresses: []string{"127.0.0.1:" + strconv.Itoa(o.port)},
		Fingerprint: o.w.Fingerprint(), Code: code, Key: o.key,
	}.Encode()
}

// handleSyncHub answers {"link": …}, a pairing link to the other hub (?consumed=1: its code
// already used), starting it when needed.
func (s *server) handleSyncHub(w http.ResponseWriter, r *http.Request) {
	o, err := s.otherHubFor(r.Context())
	if err == nil {
		var link string
		if link, err = o.link(r.Context(), r.URL.Query().Get("consumed") == "1"); err == nil {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"link": link})
			return
		}
	}
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

// handleSyncHubState stops (?serving=0) or restarts (?serving=1) the other hub.
func (s *server) handleSyncHubState(w http.ResponseWriter, r *http.Request) {
	o, err := s.otherHubFor(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if r.URL.Query().Get("serving") == "1" {
		err = o.start()
	} else {
		o.stop()
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleSyncAdvertise advertises a hub named ?name= on the fake local network.
func (s *server) handleSyncAdvertise(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}
	if _, err := s.bus.Load().Advertise(r.Context(), synchub.Service{
		Instance: name, Port: 1, TXT: map[string]string{synchub.TXTVersion: synchub.AdvertVersion, synchub.TXTWorkerID: "e2e-" + name},
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleSyncPeer pairs a device named ?name= with this Mac's hub, through a pairing link and the
// hub's SyncService, and answers {"id": …}.
func (s *server) handleSyncPeer(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	s.mu.Lock()
	control := s.control
	s.mu.Unlock()
	pl, err := control.CreatePairingLink(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	l, err := synclink.Parse(pl.Link)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	port, _ := control.Status(r.Context())
	url := fmt.Sprintf("https://127.0.0.1:%d", port.Hub.Port)
	c := syncv1connect.NewSyncServiceClient(syncclient.PinnedHTTPClient(l.Fingerprint), url)
	res, err := c.Pair(r.Context(), connect.NewRequest(&syncv1.PairRequest{Code: l.Code, DeviceName: name}))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"id": res.Msg.GetDeviceId()})
}
