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

// Package mdns advertises and finds dayplan sync workers on the local network through the
// system's mDNS responder (dns_sd on macOS), and reads the Mac's names
// (docs/adr/0036-hub-mode-and-sync-control.md). On other platforms every network call returns
// ErrUnsupported. It imports only the standard library: main adapts it to the ports of synchub,
// syncctl and syncclient.
package mdns

import (
	"errors"
	"log/slog"
)

// ErrUnsupported is returned where the platform has no mDNS responder this package drives.
var ErrUnsupported = errors.New("mdns: unsupported on this platform")

// ServiceType is the DNS-SD service type of dayplan sync workers.
const ServiceType = "_dayplan-sync._tcp"

// MaxNameLen bounds an instance name read from the network, in characters.
const MaxNameLen = 64

// Service is an advertisement: instance name, port and TXT record.
type Service struct {
	Instance string
	Port     int
	TXT      map[string]string
}

// Found is a worker seen on the network: its instance name (sanitised), its TXT worker ID and
// fingerprint, and the https URLs it resolved to.
type Found struct {
	Instance    string
	WorkerID    string
	Fingerprint string
	URLs        []string
}

// Responder drives the system mDNS responder.
type Responder struct {
	log *slog.Logger
}

// New returns a responder that logs to log.
func New(log *slog.Logger) *Responder {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Responder{log: log}
}
