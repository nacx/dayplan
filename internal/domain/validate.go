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
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ErrInvalidTask reports a task value that breaks a stored-form rule (CheckTask).
var ErrInvalidTask = errors.New("invalid task")

// ValidTitle reports whether title is a stored title: trimmed, with 1..MaxTitleLen characters.
func ValidTitle(title string) bool {
	n := utf8.RuneCountInString(title)
	return n > 0 && n <= MaxTitleLen && strings.TrimSpace(title) == title
}

// ValidNotes reports whether notes has at most MaxNotesLen characters.
func ValidNotes(notes string) bool { return utf8.RuneCountInString(notes) <= MaxNotesLen }

// LineBreaks are the characters a one-line text (a status note) may not hold: the API's one-line
// rule.
const LineBreaks = "\r\n\v\f\u0085  "

// ValidStatusNote reports whether note is a status note as sent: at most MaxStatusNoteLen
// characters and no line break.
func ValidStatusNote(note string) bool {
	return utf8.RuneCountInString(note) <= MaxStatusNoteLen && !strings.ContainsAny(note, LineBreaks)
}

// ValidRank reports whether r is a stored rank: non-empty, made of rank digits, and not ending in
// the lowest digit (so a rank always fits before it).
func ValidRank(r string) bool { return r != "" && validRank(r) }

// CheckTask checks the rules every stored task value meets (the form commands store), so a value
// from another replica can be checked before it is merged. It returns an error wrapping
// ErrInvalidTask naming the first broken rule.
func CheckTask(t Task) error {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w %s: %s", ErrInvalidTask, t.ID, fmt.Sprintf(format, args...))
	}
	switch {
	case t.ID == "":
		return bad("no ID")
	case t.ParentID == t.ID:
		return bad("its own parent")
	case t.Day.Year < 1 || t.Day.After(LastDay):
		return bad("day %s out of range", t.Day)
	case !ValidRank(t.Rank):
		return bad("invalid rank %q", t.Rank)
	case !ValidTitle(t.Title):
		return bad("title must be trimmed, with 1..%d characters", MaxTitleLen)
	case !ValidNotes(t.Notes):
		return bad("notes must have at most %d characters", MaxNotesLen)
	case !ValidStatusNote(t.StatusNote) || strings.TrimSpace(t.StatusNote) != t.StatusNote:
		return bad("status note must be trimmed, one line, with at most %d characters", MaxStatusNoteLen)
	case !t.Priority.Valid():
		return bad("invalid priority %d", t.Priority)
	case !t.Phase.Valid():
		return bad("invalid phase %d", t.Phase)
	case !t.ReopenPhase.Valid() || t.ReopenPhase == PhaseDone:
		return bad("invalid reopen phase %d", t.ReopenPhase)
	case t.PostponeCount < 0:
		return bad("negative postpone count %d", t.PostponeCount)
	}
	return nil
}

// LinkKindV1 returns the schema-1 name of k (also the store's task_links.kind value).
func LinkKindV1(k LinkKind) (string, bool) {
	name, ok := linkKindV1[k]
	return name, ok
}

// ParseLinkKindV1 returns the link kind named name in schema 1.
func ParseLinkKindV1(name string) (LinkKind, bool) {
	for k, n := range linkKindV1 {
		if n == name {
			return k, true
		}
	}
	return 0, false
}
