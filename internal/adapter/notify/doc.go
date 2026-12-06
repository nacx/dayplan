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

// Package notify delivers the core's due reminders as OS notifications. It is an output
// adapter: it watches core.Planner.WatchReminders and Subscribe (handed in by main through the
// narrow Reminders interface) and drives a Notifier, which the shell implements with Wails'
// notifications service; it turns the user's snooze answers back into SetReminder commands.
// It depends only on the standard library, core and domain, so it knows nothing about Wails.
// See docs/adr/0024-reminders-and-notifications.md.
package notify
