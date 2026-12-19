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

-- Hub mode (ADR 0036): each device's last seen time, and the worker's own ID.
--
-- last_seen is when the device last made an authenticated call, in Unix milliseconds, written at
-- most once a minute per device; 0 until its first call after this migration.
ALTER TABLE devices ADD COLUMN last_seen INTEGER NOT NULL DEFAULT 0;

-- meta holds the worker's own settings: worker_id, a random UUID created by this migration's
-- Go step, which mDNS advertises.
CREATE TABLE meta (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
) STRICT;
