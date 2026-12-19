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

-- Remote merge (ADR 0033). Rows merged from other replicas may point at tasks this replica
-- doesn't have yet (a subtask's parent, a link's other end, a reminder's task), so tasks,
-- task_links and reminders are rebuilt without foreign keys; the core keeps integrity. Columns,
-- CHECKs, defaults, indexes and the self-link trigger are kept as they are. Copies name their
-- columns, since earlier migrations added and dropped tasks columns.

CREATE TABLE tasks_new (
    id                    TEXT PRIMARY KEY,
    parent_id             TEXT,
    day                   TEXT NOT NULL,
    rank                  TEXT NOT NULL,
    title                 TEXT NOT NULL,
    notes                 TEXT NOT NULL DEFAULT '',
    priority              INTEGER NOT NULL DEFAULT 0,
    phase                 INTEGER NOT NULL DEFAULT 0,
    postpone_count        INTEGER NOT NULL DEFAULT 0,
    created_at            INTEGER NOT NULL,
    -- When this replica last changed the row (replica-local, not synced).
    updated_at            INTEGER NOT NULL,
    completed_at          INTEGER,
    -- Soft delete, so a delete can be undone (replica-local time; liveness syncs as `alive`).
    deleted_at            INTEGER,
    collapsed             INTEGER NOT NULL DEFAULT 0 CHECK (collapsed IN (0, 1)),
    completed_with_parent INTEGER NOT NULL DEFAULT 0 CHECK (completed_with_parent IN (0, 1)),
    series_id             TEXT,
    status_note           TEXT NOT NULL DEFAULT '',
    reopen_phase          INTEGER NOT NULL DEFAULT 0
) STRICT;

INSERT INTO tasks_new (id, parent_id, day, rank, title, notes, priority, phase, postpone_count,
    created_at, updated_at, completed_at, deleted_at, collapsed, completed_with_parent, series_id,
    status_note, reopen_phase)
SELECT id, parent_id, day, rank, title, notes, priority, phase, postpone_count,
    created_at, updated_at, completed_at, deleted_at, collapsed, completed_with_parent, series_id,
    status_note, reopen_phase
FROM tasks;

CREATE TABLE task_links_new (
    from_id TEXT NOT NULL,
    to_id   TEXT NOT NULL,
    kind    TEXT NOT NULL CHECK (kind IN ('blocks', 'depends_on')),
    present INTEGER NOT NULL DEFAULT 1 CHECK (present IN (0, 1)),
    PRIMARY KEY (from_id, to_id, kind)
) STRICT;

INSERT INTO task_links_new (from_id, to_id, kind, present)
SELECT from_id, to_id, kind, present FROM task_links;

CREATE TABLE reminders_new (
    task_id   TEXT PRIMARY KEY,
    remind_at INTEGER NOT NULL,
    present   INTEGER NOT NULL DEFAULT 1 CHECK (present IN (0, 1))
) STRICT;

INSERT INTO reminders_new (task_id, remind_at, present)
SELECT task_id, remind_at, present FROM reminders;

-- Children first: once they are gone, only tasks' references to itself are left.
DROP TABLE reminders;
DROP TABLE task_links;
DROP TABLE tasks;

ALTER TABLE tasks_new RENAME TO tasks;
ALTER TABLE task_links_new RENAME TO task_links;
ALTER TABLE reminders_new RENAME TO reminders;

CREATE INDEX tasks_live_day ON tasks (day, parent_id, rank) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX task_links_pair ON task_links (min(from_id, to_id), max(from_id, to_id));
CREATE TRIGGER task_links_no_self BEFORE INSERT ON task_links
    WHEN NEW.from_id = NEW.to_id BEGIN SELECT RAISE(ABORT, 'self link'); END;

-- sync_held keeps winning group values this replica can't put on a row: groups of an entity
-- that isn't complete yet (a task needs alive, position and title; a series present and rule),
-- and unknown entities, groups or schema versions above 1, kept and merged but never
-- interpreted. Each value's stamp is the sync_stamps row with the same key.
CREATE TABLE sync_held (
    entity    TEXT    NOT NULL,
    entity_id TEXT    NOT NULL,
    grp       TEXT    NOT NULL,
    value     TEXT    NOT NULL,
    version   INTEGER NOT NULL CHECK (version >= 1),
    PRIMARY KEY (entity, entity_id, grp)
) STRICT, WITHOUT ROWID;
