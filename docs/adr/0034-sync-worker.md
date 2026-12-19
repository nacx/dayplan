<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# 34. The sync worker: one relay package, shared SQLite access, device tokens

**Status:** accepted (2026-12-19); implements [0030](0030-sync-transport-and-pairing.md), builds
on [0002](0002-local-sqlite-store.md), amends [0011](0011-api-pagination-and-intent-rpcs.md);
amended by [0035](0035-sync-client.md): values up to `domain.MaxGroupValue` + 8 KiB, Pull pages end before 4 MiB of values;
amended by [0036](0036-hub-mode-and-sync-control.md): a worker ID, each device's last seen, `Worker.NewServer` shared by the hosts

**Context.** ADR 0030 decides that a relay, the sync worker, carries change records between a
user's devices through its own `SyncService`, and that one Go package runs both embedded in the
Mac app and standalone. It leaves open where that package sits among the layers, how it stores
records and devices, how it authenticates calls, and how `SyncService` relates to the planner
API's conventions (ADR 0011). The worker must never become a second planner: it may not import
the core or the planner's store.

**Decision.**
- **One package, `internal/syncworker`**, holds the whole relay:
  - record storage and compaction;
  - devices, pairing and setup codes;
  - the head-seq fan-out behind `Watch`;
  - the self-signed certificate;
  - the Connect handler.

  Hosts use its Go API, which takes plain types (`Record`, `Device`, `Page`); proto types stay in
  its handler. Its only dayplan dependency is `internal/domain`, for the stamp order replicas
  use. A depguard rule keeps it, and `cmd/dayplan-sync`, from importing `internal/core`,
  `internal/store`, the adapters, the planner API, Wails or the SQLite driver.
- **`internal/sqlitedb` is the shared way to open SQLite.** It holds the pragmas, the single
  connection, embedded numbered migrations against `user_version` with optional Go steps, and
  transactions. The planner store and the worker both use it. Only it and `internal/store/sqlite`
  import the driver; the store keeps the import for its error codes. New database files are
  created `0600`.
- **Transactions begin IMMEDIATE.** The standalone binary's subcommands write the worker's
  database from another process while it serves. A deferred read-then-write transaction would
  fail with `SQLITE_BUSY_SNAPSHOT` when the other process commits between its read and its write,
  and `busy_timeout` doesn't cover that case. An immediate one waits instead.
- **Compaction happens on push.** A record replaces its register's stored record only when its
  stamp is newer (the replicas' order). It is a delete and an insert, so it takes a fresh
  `AUTOINCREMENT` seq that is never reused. An equal or older record is acknowledged and skipped.
- **Record routing fields are frozen.** Entity, ID, group, stamp, schema version and key ID map
  to fixed columns, so a worker drops proto fields it doesn't know. New data about a record
  travels inside its value, versioned by its schema version, or in a new API version.
- **`SyncService` conventions differ from the planner's.** ADR 0011's intent RPCs carrying
  `client_id` and opaque `page_token`s govern `PlannerService`, whose undo histories and UI paging
  need them. Under `SyncService` the device token identifies the caller. `Pull` takes a numeric
  `after_seq` cursor and returns `next_seq`: that cursor is the device's persisted sync position,
  which it compares with `Watch`'s head seq. Each service owns its REST prefix (`/v1`, `/sync/v1`)
  and its OpenAPI file, and generated TypeScript covers the planner only.
- **Devices authenticate with bearer tokens**, checked by an HTTP wrapper before the request body
  is read:
  - An unauthenticated caller gets `UNAUTHENTICATED`, never validation details, and can't make
    the worker decode a large body.
  - Only `Pair` passes without a token, with its body capped at 4 KiB.
  - Tokens are 256 random bits, and pairing and setup codes 128. Both are stored only as their
    SHA-256.
  - Every code refusal is the same `PERMISSION_DENIED`.
  - Secret proto fields are marked `debug_redact`.
  - `Watch` re-checks its token at each heartbeat, so revoking a device from any process ends its
    streams within one heartbeat.
- **The certificate is self-signed** ECDSA P-256, valid 10 years, kept beside the database. Its
  fingerprint is the hex SHA-256 of the DER certificate.

**Alternatives.**
- *The handler as a separate adapter package:* a second package for one relay, with nothing else
  using the split.
- *The worker's storage under `internal/store`:* stores implement `core.Store`, and the store
  rule allows the core.
- *Auth as a Connect interceptor:* Connect decodes a unary body before interceptors run.
- *Compaction that keeps the old seq:* a device whose cursor is past it would never see the newer
  record.
- *Relaying unknown proto fields in an opaque column:* the frozen-routing rule avoids the need.

**Consequences.**
- A planner database created after this change is `0600`, where it was the umask default.
- The architecture's "only the store imports the driver" becomes "only `internal/sqlitedb` and
  `internal/store/sqlite`".
- A device keeps its own cursor. A cursor past a register's old record still receives the newer
  one, because it has a higher seq.
- Hub mode (feature 7) wires the same `Worker` into the Mac app. The sync client (feature 6)
  groups pulled records by replica for `ApplyRemote`.
