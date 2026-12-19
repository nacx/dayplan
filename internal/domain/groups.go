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
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// The group value codec, schema 1 (ADR 0032). Group values travel between replicas, so this is a
// contract: these functions are frozen once shipped. A new schema adds …V2 functions and a new
// version; it never edits these.
//
// Each function returns every group of the entity as a canonical JSON object, so comparing the
// bytes compares the values. Times are Unix milliseconds (0 when unset), days YYYY-MM-DD, enums the
// domain integers, absent IDs "".
//
//	task · alive      {"alive":bool,"created_at":ms}  (created_at never changes)
//	task · position   {"day":"…","parent":"…","rank":"…","postpone_count":n}
//	task · status     {"phase":n,"completed_at":ms,"completed_with_parent":bool,"reopen_phase":n,"status_note":"…"}
//	task · title      {"title":"…"}
//	task · notes      {"notes":"…"}
//	task · priority   {"priority":n}
//	task · collapsed  {"collapsed":bool}
//	task · series     {"series":"…"}
//	link · link       {"present":bool,"kind":"blocks"|"depends_on","prereq":"…"}
//	series · present  {"present":bool}
//	series · rule     {"cadence":n,"weekdays":n,"n":n,"day_of_month":n,"anchor":"YYYY-MM-DD"}
//	series · open     {"open":"…"}
//	reminder · reminder {"present":bool,"at":ms}

// GroupSchemaV1 is the value schema version the …GroupsV1 functions write.
const GroupSchemaV1 = 1

// The schema-1 value of each group. Field order and tags are the contract (the goldens in
// groups_test.go): never change them.
type (
	aliveV1 struct {
		Alive     bool  `json:"alive"`
		CreatedAt int64 `json:"created_at"`
	}
	positionV1 struct {
		Day           string `json:"day"`
		Parent        string `json:"parent"`
		Rank          string `json:"rank"`
		PostponeCount int    `json:"postpone_count"`
	}
	statusV1 struct {
		Phase               int    `json:"phase"`
		CompletedAt         int64  `json:"completed_at"`
		CompletedWithParent bool   `json:"completed_with_parent"`
		ReopenPhase         int    `json:"reopen_phase"`
		StatusNote          string `json:"status_note"`
	}
	titleV1 struct {
		Title string `json:"title"`
	}
	notesV1 struct {
		Notes string `json:"notes"`
	}
	priorityV1 struct {
		Priority int `json:"priority"`
	}
	collapsedV1 struct {
		Collapsed bool `json:"collapsed"`
	}
	seriesRefV1 struct {
		Series string `json:"series"`
	}
	linkV1 struct {
		Present bool   `json:"present"`
		Kind    string `json:"kind"`
		Prereq  string `json:"prereq"`
	}
	presentV1 struct {
		Present bool `json:"present"`
	}
	ruleV1 struct {
		Cadence    int    `json:"cadence"`
		Weekdays   int    `json:"weekdays"`
		N          int    `json:"n"`
		DayOfMonth int    `json:"day_of_month"`
		Anchor     string `json:"anchor"`
	}
	openV1 struct {
		Open string `json:"open"`
	}
	reminderV1 struct {
		Present bool  `json:"present"`
		At      int64 `json:"at"`
	}
)

// TaskGroupsV1 returns every group of t; alive is false for a deleted task.
func TaskGroupsV1(t Task, alive bool) map[Group][]byte {
	return map[Group][]byte{
		GroupAlive:     encodeV1(aliveV1{alive, unixMilli(t.CreatedAt)}),
		GroupPosition:  encodeV1(positionV1{t.Day.String(), string(t.ParentID), t.Rank, t.PostponeCount}),
		GroupStatus:    encodeV1(statusV1{int(t.Phase), unixMilli(t.CompletedAt), t.CompletedWithParent, int(t.ReopenPhase), t.StatusNote}),
		GroupTitle:     encodeV1(titleV1{t.Title}),
		GroupNotes:     encodeV1(notesV1{t.Notes}),
		GroupPriority:  encodeV1(priorityV1{int(t.Priority)}),
		GroupCollapsed: encodeV1(collapsedV1{t.Collapsed}),
		GroupSeries:    encodeV1(seriesRefV1{string(t.SeriesID)}),
	}
}

// LinkGroupsV1 returns the group of the link l on its pair; present is false for an unlinked pair.
func LinkGroupsV1(l Link, present bool) map[Group][]byte {
	return map[Group][]byte{GroupLink: encodeV1(linkV1{present, linkKindV1[l.Kind], string(l.Prereq)})}
}

// SeriesGroupsV1 returns every group of sr; present is false for a stopped series.
func SeriesGroupsV1(sr Series, present bool) map[Group][]byte {
	r := sr.Rule
	return map[Group][]byte{
		GroupPresent: encodeV1(presentV1{present}),
		GroupRule:    encodeV1(ruleV1{int(r.Cadence), int(r.Weekdays), r.N, r.DayOfMonth, sr.Anchor.String()}),
		GroupOpen:    encodeV1(openV1{string(sr.Open)}),
	}
}

// ReminderGroupsV1 returns the group of r; present is false for a consumed or cleared reminder.
func ReminderGroupsV1(r Reminder, present bool) map[Group][]byte {
	return map[Group][]byte{GroupReminder: encodeV1(reminderV1{present, unixMilli(r.At)})}
}

// linkKindV1 names link kinds in schema 1 (the store's task_links.kind values).
var linkKindV1 = map[LinkKind]string{LinkBlocks: "blocks", LinkDependsOn: "depends_on"}

// encodeV1 marshals a group value struct. The structs hold only plain strings, ints and booleans
// (never domain types, whose encoding could change), so marshalling can't fail.
func encodeV1(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("encode group value: %v", err))
	}
	return b
}

// unixMilli is t in Unix milliseconds, or 0 for the zero time.
func unixMilli(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// fromUnixMilli is the inverse of unixMilli: 0 is the zero time.
func fromUnixMilli(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

// MaxGroupValue is the largest group value a replica writes and accepts from another, in bytes:
// a task's notes group at its worst, MaxNotesLen characters that encodeV1 escapes to 6 bytes
// each ('<' as \u003c, a control character as \u00XX, an invalid byte as \ufffd), inside
// {"notes":""}. Every valid local write fits, so every one can sync (ADR 0035).
const MaxGroupValue = len(`{"notes":""}`) + 6*MaxNotesLen

// ErrInvalidGroup reports a group value that a local write of schema 1 could not have produced:
// unknown or missing fields, a non-canonical encoding, or a value the domain rules reject.
var ErrInvalidGroup = errors.New("invalid group value")

// knownV1 are the groups of each entity in schema 1.
var knownV1 = map[Entity][]Group{
	EntityTask:     {GroupAlive, GroupPosition, GroupStatus, GroupTitle, GroupNotes, GroupPriority, GroupCollapsed, GroupSeries},
	EntityLink:     {GroupLink},
	EntitySeries:   {GroupPresent, GroupRule, GroupOpen},
	EntityReminder: {GroupReminder},
}

// KnownGroup reports whether g is a group of entity e in schema 1.
func KnownGroup(e Entity, g Group) bool { return slices.Contains(knownV1[e], g) }

// decodeV1 decodes v into a T strictly: no unknown field, and v must be exactly what encodeV1
// writes for the result (every field present, canonical order and escaping, nothing after it).
func decodeV1[T any](v []byte) (T, error) {
	var out T
	dec := json.NewDecoder(bytes.NewReader(v))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return out, fmt.Errorf("%w: %w", ErrInvalidGroup, err)
	}
	if !bytes.Equal(encodeV1(out), v) {
		return out, fmt.Errorf("%w: not the canonical encoding", ErrInvalidGroup)
	}
	return out, nil
}

// invalid wraps err (a domain rule a decoded value breaks) in ErrInvalidGroup.
func invalid(err error) error { return fmt.Errorf("%w: %w", ErrInvalidGroup, err) }

// DecodeAliveV1 decodes a task alive value of schema 1.
func DecodeAliveV1(v []byte) (alive bool, created time.Time, err error) {
	a, err := decodeV1[aliveV1](v)
	if err != nil {
		return false, time.Time{}, err
	}
	return a.Alive, fromUnixMilli(a.CreatedAt), nil
}

// probeTask is a valid task with id, onto which one group is applied to check it alone.
func probeTask(id ID) Task {
	return Task{ID: id, Day: NewDay(2000, time.January, 1), Rank: "V", Title: "x"}
}

// ApplyTaskGroupV1 returns t with group g (any task group but alive) set from v, of schema 1.
// The group's fields are checked alone with CheckTask, applied to a valid task carrying t.ID (so
// a task can't be its own parent); t itself may still be incomplete.
func ApplyTaskGroupV1(t Task, g Group, v []byte) (Task, error) {
	set, err := taskGroupSetter(g, v)
	if err != nil {
		return t, err
	}
	probe := probeTask(t.ID)
	if err := set(&probe); err != nil {
		return t, err
	}
	if err := CheckTask(probe); err != nil {
		return t, invalid(err)
	}
	if err := set(&t); err != nil {
		return t, err
	}
	return t, nil
}

// taskGroupSetter decodes the value v of task group g and returns what sets it on a task.
func taskGroupSetter(g Group, v []byte) (func(*Task) error, error) {
	switch g {
	case GroupPosition:
		p, err := decodeV1[positionV1](v)
		if err != nil {
			return nil, err
		}
		day, err := ParseDay(p.Day)
		if err != nil {
			return nil, invalid(err)
		}
		return func(t *Task) error {
			t.Day, t.ParentID, t.Rank, t.PostponeCount = day, ID(p.Parent), p.Rank, p.PostponeCount
			return nil
		}, nil
	case GroupStatus:
		s, err := decodeV1[statusV1](v)
		if err != nil {
			return nil, err
		}
		if s.Phase < int(PhaseTodo) || s.Phase > int(PhaseBlocked) || s.ReopenPhase < int(PhaseTodo) || s.ReopenPhase > int(PhaseBlocked) {
			return nil, fmt.Errorf("%w: phase %d or reopen phase %d out of range", ErrInvalidGroup, s.Phase, s.ReopenPhase)
		}
		return func(t *Task) error {
			t.Phase, t.CompletedAt, t.CompletedWithParent = Phase(s.Phase), fromUnixMilli(s.CompletedAt), s.CompletedWithParent //nolint:gosec // range checked above
			t.ReopenPhase, t.StatusNote = Phase(s.ReopenPhase), s.StatusNote                                                    //nolint:gosec // range checked above
			return nil
		}, nil
	case GroupTitle:
		x, err := decodeV1[titleV1](v)
		return func(t *Task) error { t.Title = x.Title; return nil }, err
	case GroupNotes:
		x, err := decodeV1[notesV1](v)
		return func(t *Task) error { t.Notes = x.Notes; return nil }, err
	case GroupPriority:
		x, err := decodeV1[priorityV1](v)
		if err != nil {
			return nil, err
		}
		if x.Priority < int(PriorityNone) || x.Priority > int(PriorityHigh) {
			return nil, fmt.Errorf("%w: priority %d out of range", ErrInvalidGroup, x.Priority)
		}
		return func(t *Task) error { t.Priority = Priority(x.Priority); return nil }, nil //nolint:gosec // range checked above
	case GroupCollapsed:
		x, err := decodeV1[collapsedV1](v)
		return func(t *Task) error { t.Collapsed = x.Collapsed; return nil }, err
	case GroupSeries:
		x, err := decodeV1[seriesRefV1](v)
		return func(t *Task) error { t.SeriesID = ID(x.Series); return nil }, err
	}
	return nil, fmt.Errorf("%w: %q is not a task group of schema 1 (alive is decoded by DecodeAliveV1)", ErrInvalidGroup, g)
}

// DecodeLinkV1 decodes the link value of schema 1 of the pair with entity ID id
// ("<Lo>/<Hi>", see PairID); the prerequisite must be one of the pair's tasks.
func DecodeLinkV1(id string, v []byte) (l Link, present bool, err error) {
	lo, hi, ok := strings.Cut(id, "/")
	if !ok || lo == "" || hi == "" || lo >= hi || strings.Contains(hi, "/") {
		return Link{}, false, fmt.Errorf("%w: link ID %q is not <Lo>/<Hi>", ErrInvalidGroup, id)
	}
	x, err := decodeV1[linkV1](v)
	if err != nil {
		return Link{}, false, err
	}
	kind, ok := ParseLinkKindV1(x.Kind)
	if !ok {
		return Link{}, false, fmt.Errorf("%w: unknown link kind %q", ErrInvalidGroup, x.Kind)
	}
	switch x.Prereq {
	case lo:
		return Link{Prereq: ID(lo), Dependent: ID(hi), Kind: kind}, x.Present, nil
	case hi:
		return Link{Prereq: ID(hi), Dependent: ID(lo), Kind: kind}, x.Present, nil
	}
	return Link{}, false, fmt.Errorf("%w: prerequisite %q is not a task of %s", ErrInvalidGroup, x.Prereq, id)
}

// ApplySeriesGroupV1 returns sr with group g (rule or open) set from v, of schema 1.
func ApplySeriesGroupV1(sr Series, g Group, v []byte) (Series, error) {
	switch g {
	case GroupRule:
		x, err := decodeV1[ruleV1](v)
		if err != nil {
			return sr, err
		}
		anchor, err := ParseDay(x.Anchor)
		if err != nil {
			return sr, invalid(err)
		}
		if x.Cadence < int(CadenceDaily) || x.Cadence > int(CadenceMonthly) || x.Weekdays < 0 || x.Weekdays > 127 {
			return sr, fmt.Errorf("%w: rule out of range", ErrInvalidGroup)
		}
		r := Rule{Cadence: Cadence(x.Cadence), Weekdays: WeekdaySet(x.Weekdays), N: x.N, DayOfMonth: x.DayOfMonth} //nolint:gosec // range checked above
		if !r.Valid() || anchor.After(LastDay) {
			return sr, fmt.Errorf("%w: invalid rule %+v anchored on %s", ErrInvalidGroup, r, anchor)
		}
		sr.Rule, sr.Anchor = r, anchor
		return sr, nil
	case GroupOpen:
		x, err := decodeV1[openV1](v)
		if err != nil {
			return sr, err
		}
		sr.Open = ID(x.Open) // "" in a stopped series
		return sr, nil
	}
	return sr, fmt.Errorf("%w: %q is not a series group of schema 1 (present is decoded by DecodePresentV1)", ErrInvalidGroup, g)
}

// DecodePresentV1 decodes a present value of schema 1 (the series present group).
func DecodePresentV1(v []byte) (bool, error) {
	x, err := decodeV1[presentV1](v)
	return x.Present, err
}

// DecodeReminderV1 decodes the reminder value of schema 1 of task id. Its instant is a whole
// minute, as ReminderAt stores it.
func DecodeReminderV1(id ID, v []byte) (r Reminder, present bool, err error) {
	x, err := decodeV1[reminderV1](v)
	if err != nil {
		return Reminder{}, false, err
	}
	if x.At == 0 || x.At%time.Minute.Milliseconds() != 0 {
		return Reminder{}, false, fmt.Errorf("%w: reminder instant %d is not a whole minute", ErrInvalidGroup, x.At)
	}
	return Reminder{Task: id, At: time.UnixMilli(x.At)}, x.Present, nil
}
