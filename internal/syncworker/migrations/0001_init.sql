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

-- The sync worker's schema (ADR 0030, 0034), in its own database file (sync.db).
--
-- records holds the newest record of each register (entity, entity_id, grp). A newer record
-- replaces the stored one by DELETE + INSERT, so it takes a fresh seq: AUTOINCREMENT never
-- reuses a seq, even after a restart.
CREATE TABLE records (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,
  entity TEXT NOT NULL,
  entity_id TEXT NOT NULL,
  grp TEXT NOT NULL,
  wall INTEGER NOT NULL,
  counter INTEGER NOT NULL,
  replica TEXT NOT NULL,
  schema_version INTEGER NOT NULL,
  key_id INTEGER NOT NULL,
  value BLOB NOT NULL,
  UNIQUE (entity, entity_id, grp)
) STRICT;

-- devices holds the paired devices; a token is stored only as its SHA-256.
CREATE TABLE devices (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  token_hash BLOB NOT NULL UNIQUE,
  paired_at INTEGER NOT NULL
) STRICT;

-- codes holds outstanding pairing codes (expiring) and the setup code (no expiry), each stored
-- only as the SHA-256 of its normalised form.
CREATE TABLE codes (
  hash BLOB PRIMARY KEY,
  kind TEXT NOT NULL CHECK (kind IN ('pair', 'setup')),
  created_at INTEGER NOT NULL,
  expires_at INTEGER
) STRICT;
