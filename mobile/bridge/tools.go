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

//go:build tools

package bridge

// gomobile bind requires golang.org/x/mobile in the bound module (its bind/seq runtime is linked
// into the AAR); this import keeps it in go.mod through go mod tidy. The tools tag keeps it out of
// every build (docs/adr/0038-android-composition-and-build.md, amending ADR 0012).
import _ "golang.org/x/mobile/bind"
