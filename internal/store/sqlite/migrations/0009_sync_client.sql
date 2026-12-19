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

-- The sync client's pairing with a sync worker and its progress (ADR 0035): at most one row.
-- token is the device's bearer token, a secret (the database is made 0600 when it is stored).
-- fingerprint is the lowercase hex SHA-256 of the worker's DER certificate, pinned; urls is a
-- JSON array of the worker's addresses in try order. cursor is the worker seq applied up to.
-- last_success_ms and last_error_ms are Unix milliseconds, 0 for never; last_error is '' when
-- the last pass succeeded; skipped counts invalid records skipped since pairing; unauthorized is
-- set when the worker rejected the token. Pairing again replaces the row and resets the rest.
CREATE TABLE sync_pairing (
    id              INTEGER PRIMARY KEY CHECK (id = 1),
    device_id       TEXT    NOT NULL,
    token           TEXT    NOT NULL,
    fingerprint     TEXT    NOT NULL,
    urls            TEXT    NOT NULL,
    cursor          INTEGER NOT NULL DEFAULT 0 CHECK (cursor >= 0),
    last_success_ms INTEGER NOT NULL DEFAULT 0,
    last_error      TEXT    NOT NULL DEFAULT '',
    last_error_ms   INTEGER NOT NULL DEFAULT 0,
    skipped         INTEGER NOT NULL DEFAULT 0 CHECK (skipped >= 0),
    unauthorized    INTEGER NOT NULL DEFAULT 0 CHECK (unauthorized IN (0, 1))
) STRICT;
