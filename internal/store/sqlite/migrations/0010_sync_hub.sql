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

-- Hub mode and the sync key (ADR 0036).
--
-- sync_pairing gains the sync key (32 bytes, a secret; NULL for a pairing made without one), when
-- the pairing was stored (Unix milliseconds, 0 when unknown) and the worker URL that last
-- answered ('' when none has), tried first.
ALTER TABLE sync_pairing ADD COLUMN sync_key BLOB CHECK (sync_key IS NULL OR length(sync_key) = 32);
ALTER TABLE sync_pairing ADD COLUMN paired_at_ms INTEGER NOT NULL DEFAULT 0;
ALTER TABLE sync_pairing ADD COLUMN last_url TEXT NOT NULL DEFAULT '';

-- sync_hub holds this Mac's hub settings while it is the sync hub: at most one row. port is the
-- port the hub listens on; addresses is a JSON array of the manual addresses pairing links
-- carry; stopped is set while the user has stopped the hub.
CREATE TABLE sync_hub (
    id        INTEGER PRIMARY KEY CHECK (id = 1),
    port      INTEGER NOT NULL CHECK (port BETWEEN 1024 AND 65535),
    addresses TEXT    NOT NULL DEFAULT '[]',
    stopped   INTEGER NOT NULL DEFAULT 0 CHECK (stopped IN (0, 1))
) STRICT;
