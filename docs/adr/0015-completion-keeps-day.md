<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# 15. Completion keeps the task's day

**Status:** accepted (2026-12-01)

**Context.** The first architecture draft said that completing carried-over work moves its day to
the completion day. That loses when the task was planned, and different views need different
answers: a day's list shows what was done that day, while a history or a report needs the
original plan.

**Decision.** Completing a task sets `phase = done` and records `completed_at`. It never changes
`day` or `created_at`. Uncompleting clears `completed_at`. Views place done tasks where they fit
using these fields: a snapshot of `[from, to]` includes tasks completed within the range whatever
their day, so today's list (with show completed on) shows the tasks completed today, carried-over
ones among them.

**Consequences.** Each task keeps its scheduled day, creation time and completion time, so views
and future reports can show it properly. `domain.Task.InRange` gains the "completed within the
range" clause, and the UI's day projection follows it. This reverses the earlier text in
`docs/architecture.md`, which is updated.
