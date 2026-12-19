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

// Package syncctl is the app's sync control (docs/adr/0036-hub-mode-and-sync-control.md): it
// owns this device's sync role (off, hub or joined) and every command the UI's sync panel sends,
// and serves them as dayplan.v1.SyncControlService to the app's own webview only. It composes the
// sync client (syncclient) and the hub host (synchub), and reaches storage, the local network and
// the Mac's names through its own ports, wired by main.
package syncctl
