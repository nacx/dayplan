/**
 * Copyright 2026 The dayplan Authors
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

// The only way the UI reaches the core: a generated Connect client for dayplan.v1.PlannerService.
// The transport is the single swappable piece. Inside the desktop app requests go to the same
// origin, where the Wails asset server routes them to the Go core in-process; a future web or
// phone build would point the same client at a real server.
import { createClient, type Client, type Transport } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { PlannerService } from "../../gen/dayplan/v1/planner_pb";

export type PlannerClient = Client<typeof PlannerService>;

export function defaultTransport(): Transport {
  return createConnectTransport({ baseUrl: "/", useBinaryFormat: true });
}

export function createPlannerClient(transport: Transport = defaultTransport()): PlannerClient {
  return createClient(PlannerService, transport);
}

/** Identifies this UI instance in commands, scoping undo and recognising its own changes. */
export const clientId: string = crypto.randomUUID();
