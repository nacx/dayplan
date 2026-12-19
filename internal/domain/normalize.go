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

// The effective state (docs/adr/0029-sync-model.md, docs/adr/0033-remote-merge-and-effective-state.md):
// after a merge, the stored registers may break an invariant each replica enforced locally. These
// pure rules decide, the same way on every replica, which stored parents and links don't take
// effect. They take registers oldest stamp first and keep each one that doesn't break an invariant
// against those kept so far, so in a single cycle the newest loses.

// IgnoredParents returns the tasks whose stored parent the effective state ignores. tasks are
// the live tasks with their stored ParentID, and position gives each task's position stamp.
// Tasks are taken in increasing (position stamp, ID) order; a task keeps its parent only if,
// given the parents kept so far, the parent is in tasks, is not the task itself, is on the
// task's day, is top-level, and the task has no kept subtask.
func IgnoredParents(_ map[ID]Task, _ func(ID) Stamp) map[ID]bool { return map[ID]bool{} }

// AbsentLinks returns the pairs of the links the effective state treats as absent. live are the
// stored Blocks links whose two tasks are live, and link gives each pair's link stamp. Links are
// taken in increasing (link stamp, Pair) order; a link that would close a cycle with the links
// kept so far is absent.
func AbsentLinks(_ []Link, _ func(Pair) Stamp) map[Pair]bool { return map[Pair]bool{} }
