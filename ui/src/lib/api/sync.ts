/**
 * Copyright 2026 Ignasi Barrera
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// The UI's way to the app's sync control (docs/adr/0036-hub-mode-and-sync-control.md): a
// generated Connect client for dayplan.v1.SyncControlService, served beside the planner API by
// the same in-process transport.
import { createClient, type Client, type Transport } from "@connectrpc/connect";
import { SyncControlService } from "../../gen/dayplan/v1/sync_control_pb";
import { defaultTransport } from "./client";

export type SyncClient = Client<typeof SyncControlService>;

export function createSyncClient(transport: Transport = defaultTransport()): SyncClient {
  return createClient(SyncControlService, transport);
}
