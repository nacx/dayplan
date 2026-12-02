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

-- A link joins two different tasks, and at most one link exists per unordered pair.
-- from_id is the prerequisite (it blocks, or is depended on by, to_id), for both kinds.
-- task_links is empty in every shipped database, so the index can't fail.
CREATE UNIQUE INDEX task_links_pair ON task_links (min(from_id, to_id), max(from_id, to_id));

CREATE TRIGGER task_links_no_self BEFORE INSERT ON task_links
    WHEN NEW.from_id = NEW.to_id BEGIN SELECT RAISE(ABORT, 'self link'); END;
