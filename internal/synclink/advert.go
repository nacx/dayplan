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

package synclink

// The worker's DNS-SD advertisement (docs/adr/0030-sync-transport-and-pairing.md), shared by the
// hub that advertises it and the Android bridge whose NsdManager browses it.
const (
	// ServiceType is the DNS-SD service type the hub advertises.
	ServiceType = "_dayplan-sync._tcp"
	// TXTVersion is the TXT key of the advertisement's format version (AdvertVersion).
	TXTVersion = "v"
	// TXTWorkerID is the TXT key of the worker's ID.
	TXTWorkerID = "id"
	// TXTFingerprint is the TXT key of the worker's certificate fingerprint (lowercase hex).
	TXTFingerprint = "fp"
	// AdvertVersion is the advertisement's format version.
	AdvertVersion = "1"
)
