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
	_, _ = t, alive // slice 0 stub
	return nil
}

// LinkGroupsV1 returns the group of the link l on its pair; present is false for an unlinked pair.
func LinkGroupsV1(l Link, present bool) map[Group][]byte {
	_, _ = l, present // slice 0 stub
	return nil
}

// SeriesGroupsV1 returns every group of sr; present is false for a stopped series.
func SeriesGroupsV1(sr Series, present bool) map[Group][]byte {
	_, _ = sr, present // slice 0 stub
	return nil
}

// ReminderGroupsV1 returns the group of r; present is false for a consumed or cleared reminder.
func ReminderGroupsV1(r Reminder, present bool) map[Group][]byte {
	_, _ = r, present // slice 0 stub
	return nil
}
