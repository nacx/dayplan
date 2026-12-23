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

package domain

import (
	"regexp"
	"strings"
)

// ToggleTaskLine flips the GFM task-list checkbox on the 0-based source line of md ("[ ]" ↔ "[x]")
// and returns the new notes; md comes back unchanged when that line isn't a task-list item. It is
// a literal port of ui/src/lib/markdown.ts toggleTask: both read test/fixtures/notes.json.
func ToggleTaskLine(md string, line int) string {
	if line < 0 {
		return md
	}
	start := 0
	for range line {
		i := strings.IndexAny(md[start:], "\r\n")
		if i < 0 {
			return md
		}
		start += i + 1
		if md[start-1] == '\r' && start < len(md) && md[start] == '\n' {
			start++
		}
	}
	end := len(md)
	if i := strings.IndexAny(md[start:], "\r\n"); i >= 0 {
		end = start + i
	}
	m := taskLine.FindStringSubmatchIndex(md[start:end])
	if m == nil {
		return md
	}
	box := start + m[3] // the character inside the brackets
	mark := "x"
	if md[box] != ' ' {
		mark = " "
	}
	return md[:box] + mark + md[box+1:]
}

// taskLine is a task item's source line: the list marker (in any blockquote or indent), then
// "[ ]" or "[x]"; group 1 ends at the box's character (markdown.ts TASK_LINE).
var taskLine = regexp.MustCompile(`^([ \t>]*(?:[-+*]|\d{1,9}[.)])[ \t]+\[)[ xX]\]`)
