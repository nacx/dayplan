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

// appearance is the native window's appearance a theme:set asks for (ADR 0027).
type appearance int

const (
	appearanceSystem appearance = iota // nil: follow macOS
	appearanceLight                    // NSAppearanceNameAqua
	appearanceDark                     // NSAppearanceNameDarkAqua
)

// appearances are the theme:set payloads, by the appearance they ask for.
var appearances = map[string]appearance{
	"system": appearanceSystem,
	"light":  appearanceLight,
	"dark":   appearanceDark,
}

// appearanceOf reads a theme:set payload: exactly "system", "light" or "dark".
func appearanceOf(data any) (appearance, bool) {
	s, ok := data.(string)
	if !ok {
		return appearanceSystem, false
	}
	a, ok := appearances[s]
	return a, ok
}
