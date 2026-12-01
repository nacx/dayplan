-- Copyright 2026 The dayplan Authors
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

-- Tasks. Days are 'YYYY-MM-DD' text; timestamps are Unix milliseconds (UTC).
CREATE TABLE tasks (
    id                TEXT PRIMARY KEY,
    parent_id         TEXT REFERENCES tasks (id),
    day               TEXT NOT NULL,
    rank              TEXT NOT NULL,
    title             TEXT NOT NULL,
    notes             TEXT NOT NULL DEFAULT '',
    priority          INTEGER NOT NULL DEFAULT 0,
    phase             INTEGER NOT NULL DEFAULT 0,
    snoozed_until_day TEXT,
    postpone_count    INTEGER NOT NULL DEFAULT 0,
    created_at        INTEGER NOT NULL,
    updated_at        INTEGER NOT NULL,
    completed_at      INTEGER,
    -- Soft delete, so a delete can be undone.
    deleted_at        INTEGER
) STRICT;

CREATE INDEX tasks_live_day ON tasks (day, parent_id, rank) WHERE deleted_at IS NULL;

-- Links between tasks: 'blocks' is a hard dependency, 'depends_on' a soft one.
CREATE TABLE task_links (
    from_id TEXT NOT NULL REFERENCES tasks (id),
    to_id   TEXT NOT NULL REFERENCES tasks (id),
    kind    TEXT NOT NULL CHECK (kind IN ('blocks', 'depends_on')),
    PRIMARY KEY (from_id, to_id, kind)
) STRICT;
