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
	"encoding/json"
	"errors"
	"fmt"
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

// TaskGroupsV1 returns every group of t; alive is false for a deleted task.
func TaskGroupsV1(t Task, alive bool) map[Group][]byte {
	return map[Group][]byte{
		GroupAlive: encodeV1(struct {
			Alive     bool  `json:"alive"`
			CreatedAt int64 `json:"created_at"`
		}{alive, unixMilli(t.CreatedAt)}),
		GroupPosition: encodeV1(struct {
			Day           string `json:"day"`
			Parent        string `json:"parent"`
			Rank          string `json:"rank"`
			PostponeCount int    `json:"postpone_count"`
		}{t.Day.String(), string(t.ParentID), t.Rank, t.PostponeCount}),
		GroupStatus: encodeV1(struct {
			Phase               int    `json:"phase"`
			CompletedAt         int64  `json:"completed_at"`
			CompletedWithParent bool   `json:"completed_with_parent"`
			ReopenPhase         int    `json:"reopen_phase"`
			StatusNote          string `json:"status_note"`
		}{int(t.Phase), unixMilli(t.CompletedAt), t.CompletedWithParent, int(t.ReopenPhase), t.StatusNote}),
		GroupTitle: encodeV1(struct {
			Title string `json:"title"`
		}{t.Title}),
		GroupNotes: encodeV1(struct {
			Notes string `json:"notes"`
		}{t.Notes}),
		GroupPriority: encodeV1(struct {
			Priority int `json:"priority"`
		}{int(t.Priority)}),
		GroupCollapsed: encodeV1(struct {
			Collapsed bool `json:"collapsed"`
		}{t.Collapsed}),
		GroupSeries: encodeV1(struct {
			Series string `json:"series"`
		}{string(t.SeriesID)}),
	}
}

// LinkGroupsV1 returns the group of the link l on its pair; present is false for an unlinked pair.
func LinkGroupsV1(l Link, present bool) map[Group][]byte {
	return map[Group][]byte{
		GroupLink: encodeV1(struct {
			Present bool   `json:"present"`
			Kind    string `json:"kind"`
			Prereq  string `json:"prereq"`
		}{present, linkKindV1[l.Kind], string(l.Prereq)}),
	}
}

// SeriesGroupsV1 returns every group of sr; present is false for a stopped series.
func SeriesGroupsV1(sr Series, present bool) map[Group][]byte {
	return map[Group][]byte{
		GroupPresent: encodeV1(struct {
			Present bool `json:"present"`
		}{present}),
		GroupRule: encodeV1(struct {
			Cadence    int    `json:"cadence"`
			Weekdays   int    `json:"weekdays"`
			N          int    `json:"n"`
			DayOfMonth int    `json:"day_of_month"`
			Anchor     string `json:"anchor"`
		}{int(sr.Rule.Cadence), int(sr.Rule.Weekdays), sr.Rule.N, sr.Rule.DayOfMonth, sr.Anchor.String()}),
		GroupOpen: encodeV1(struct {
			Open string `json:"open"`
		}{string(sr.Open)}),
	}
}

// ReminderGroupsV1 returns the group of r; present is false for a consumed or cleared reminder.
func ReminderGroupsV1(r Reminder, present bool) map[Group][]byte {
	return map[Group][]byte{
		GroupReminder: encodeV1(struct {
			Present bool  `json:"present"`
			At      int64 `json:"at"`
		}{present, unixMilli(r.At)}),
	}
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

// MaxGroupValue is the largest group value accepted from another replica, in bytes: room for a
// task's longest notes (MaxNotesLen runes of up to 4 bytes) plus JSON escaping.
const MaxGroupValue = 512 << 10

// ErrInvalidGroup reports a group value that a local write of schema 1 could not have produced:
// unknown or missing fields, a non-canonical encoding, or a value the domain rules reject.
var ErrInvalidGroup = errors.New("invalid group value")

// KnownGroup reports whether g is a group of entity e in schema 1.
func KnownGroup(_ Entity, _ Group) bool { return false }

// DecodeAliveV1 decodes a task alive value of schema 1.
func DecodeAliveV1(_ []byte) (alive bool, created time.Time, err error) {
	return false, time.Time{}, ErrInvalidGroup
}

// ApplyTaskGroupV1 returns t with group g (any task group but alive) set from v, of schema 1.
// The result must pass CheckTask, so t carries the task's ID.
func ApplyTaskGroupV1(t Task, _ Group, _ []byte) (Task, error) { return t, ErrInvalidGroup }

// DecodeLinkV1 decodes the link value of schema 1 of the pair with entity ID id
// ("<Lo>/<Hi>", see PairID); the prerequisite must be one of the pair's tasks.
func DecodeLinkV1(_ string, _ []byte) (l Link, present bool, err error) {
	return Link{}, false, ErrInvalidGroup
}

// ApplySeriesGroupV1 returns sr with group g (rule or open) set from v, of schema 1.
func ApplySeriesGroupV1(sr Series, _ Group, _ []byte) (Series, error) {
	return sr, ErrInvalidGroup
}

// DecodePresentV1 decodes a present value of schema 1 (the series present group).
func DecodePresentV1(_ []byte) (bool, error) { return false, ErrInvalidGroup }

// DecodeReminderV1 decodes the reminder value of schema 1 of task id.
func DecodeReminderV1(_ ID, _ []byte) (r Reminder, present bool, err error) {
	return Reminder{}, false, ErrInvalidGroup
}
