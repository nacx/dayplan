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

// Package androidalarms holds the host acceptance tests of the android-alarms feature (see
// README.md): the bridge's SnoozeAt, which the phone's snooze actions call, gives the same instant
// as the core's domain.SnoozeAt in the zone the phone passes. The rest of the feature is tested on
// the JVM and on the device.
package androidalarms
