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

-- Snoozing was removed from the product.
ALTER TABLE tasks DROP COLUMN snoozed_until_day;

-- series_id is the series a task is an occurrence of (NULL for none). It stays after the series
-- stops, so it may name a removed row: such a task reads as a plain task.
ALTER TABLE tasks ADD COLUMN series_id TEXT;

-- A repeating series. cadence is domain.Cadence; only the columns the cadence uses are set
-- (weekdays is a bit set with Sunday as bit 0). open_id is the open occurrence. No foreign keys:
-- deleted tasks are soft deleted, and rows outlive them as task_links rows do.
CREATE TABLE series (
    id           TEXT PRIMARY KEY,
    cadence      INTEGER NOT NULL CHECK (cadence BETWEEN 1 AND 6),
    weekdays     INTEGER NOT NULL DEFAULT 0 CHECK (weekdays BETWEEN 0 AND 127),
    n            INTEGER NOT NULL DEFAULT 0 CHECK (n BETWEEN 0 AND 365),
    day_of_month INTEGER NOT NULL DEFAULT 0 CHECK (day_of_month BETWEEN 0 AND 31),
    anchor_day   TEXT NOT NULL,
    open_id      TEXT NOT NULL
) STRICT;
