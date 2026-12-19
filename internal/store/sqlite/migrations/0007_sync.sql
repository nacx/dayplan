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

-- Sync records (ADR 0029, 0032). Migration 0007 also runs a Go step (seed0007) in the same
-- transaction: it creates this install's replica and queues every existing group in the outbox.

-- sync_replica is this install's replica: its random ID and its hybrid logical clock (the last
-- stamp issued or received: wall ms and counter). It holds exactly one row.
CREATE TABLE sync_replica (
    id      INTEGER PRIMARY KEY CHECK (id = 1),
    replica TEXT    NOT NULL,
    wall    INTEGER NOT NULL,
    counter INTEGER NOT NULL CHECK (counter >= 0)
) STRICT;

-- sync_stamps holds the stamp of every field group's last write (entity is domain.Entity, grp
-- domain.Group, entity_id the task/series ID, the task ID of a reminder or the link's pair ID).
CREATE TABLE sync_stamps (
    entity    TEXT    NOT NULL,
    entity_id TEXT    NOT NULL,
    grp       TEXT    NOT NULL,
    wall      INTEGER NOT NULL,
    counter   INTEGER NOT NULL CHECK (counter >= 0),
    replica   TEXT    NOT NULL,
    PRIMARY KEY (entity, entity_id, grp)
) STRICT, WITHOUT ROWID;

-- sync_outbox holds the pending (not yet acknowledged) group writes, at most one per group: a
-- newer write replaces it (INSERT OR REPLACE) and takes a new seq. AUTOINCREMENT never reuses a
-- seq, so acknowledging what was read never removes a later write. value is the group's JSON
-- value of schema version.
CREATE TABLE sync_outbox (
    seq       INTEGER PRIMARY KEY AUTOINCREMENT,
    entity    TEXT    NOT NULL,
    entity_id TEXT    NOT NULL,
    grp       TEXT    NOT NULL,
    value     TEXT    NOT NULL,
    version   INTEGER NOT NULL,
    wall      INTEGER NOT NULL,
    counter   INTEGER NOT NULL CHECK (counter >= 0),
    replica   TEXT    NOT NULL,
    UNIQUE (entity, entity_id, grp)
) STRICT;

-- present is 0 for a tombstone: an unlinked pair, a consumed or cleared reminder, a stopped
-- series. Rows are kept so the removal syncs; loads skip them. Existing rows are present.
ALTER TABLE task_links ADD COLUMN present INTEGER NOT NULL DEFAULT 1 CHECK (present IN (0, 1));
ALTER TABLE reminders ADD COLUMN present INTEGER NOT NULL DEFAULT 1 CHECK (present IN (0, 1));
ALTER TABLE series ADD COLUMN present INTEGER NOT NULL DEFAULT 1 CHECK (present IN (0, 1));
