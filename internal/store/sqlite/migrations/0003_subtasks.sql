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

-- collapsed hides a task's subtasks in views (a view preference, not undoable).
-- completed_with_parent marks a subtask that its parent's completion completed, so reopening
-- the parent reopens exactly those. Both are 0/1.
ALTER TABLE tasks ADD COLUMN collapsed INTEGER NOT NULL DEFAULT 0 CHECK (collapsed IN (0, 1));
ALTER TABLE tasks ADD COLUMN completed_with_parent INTEGER NOT NULL DEFAULT 0 CHECK (completed_with_parent IN (0, 1));
