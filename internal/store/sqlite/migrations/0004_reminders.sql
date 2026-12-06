-- Copyright 2026 Ignasi Barrera
--
-- Licensed under the Apache License, Version 2.0 (the "License");
-- you may not use this file except in compliance with the License.
-- You may obtain a copy of the License at
--
--     http://www.apache.org/licenses/LICENSE-2.0
--
-- Unless required by applicable law or agreed to in writing, software
-- distributed under the License is distributed on an "AS IS" BASIS,
-- WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
-- See the License for the specific language governing permissions and
-- limitations under the License.

-- A task's one reminder: the instant to remind at, in Unix milliseconds (UTC). Rows of deleted
-- tasks are kept, so undoing the delete restores the reminder.
CREATE TABLE reminders (
    task_id   TEXT PRIMARY KEY REFERENCES tasks (id),
    remind_at INTEGER NOT NULL
) STRICT;
