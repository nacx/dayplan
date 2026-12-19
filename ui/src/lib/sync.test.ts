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
import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import { Code, ConnectError } from "@connectrpc/connect";
import { describe, expect, it } from "vitest";
import {
  HubStatusSchema,
  SyncRole,
  SyncState,
  SyncStatusSchema,
  type SyncStatus,
} from "../gen/dayplan/v1/sync_control_pb";
import { joinError, statusLine } from "./sync";

const now = new Date(2026, 11, 19, 12, 0);
const ago = (minutes: number) => timestampFromDate(new Date(now.getTime() - minutes * 60_000));
const status = (s: MessageInitShape<typeof SyncStatusSchema>): SyncStatus =>
  create(SyncStatusSchema, { role: SyncRole.JOINED, state: SyncState.SYNCING, ...s });

describe("statusLine", () => {
  it("says sync is off", () => {
    expect(statusLine(undefined, now)).toMatchObject({ line: "Sync is off", tone: "off" });
    expect(statusLine(status({ role: SyncRole.OFF }), now).tone).toBe("off");
  });

  // AC-22: synced minutes ago, with pending changes.
  it("says when the Mac last synced", () => {
    expect(statusLine(status({ lastSuccessAt: ago(5) }), now)).toEqual({
      line: "Synced 5 min ago",
      meta: undefined,
      tone: "ok",
    });
    expect(statusLine(status({ lastSuccessAt: ago(0), pendingChanges: 2 }), now)).toMatchObject({
      line: "Synced just now",
      meta: "2 changes waiting",
    });
    expect(statusLine(status({}), now)).toMatchObject({
      line: "Waiting for first sync",
      tone: "warn",
    });
  });

  // AC-23: quiet failures.
  it("stays quiet while offline for less than a day", () => {
    const s = status({
      state: SyncState.OFFLINE,
      lastSuccessAt: ago(180),
      lastError: "Couldn't reach the hub",
    });
    expect(statusLine(s, now)).toMatchObject({
      line: "Offline · last synced 3 h ago",
      tone: "warn",
    });
  });

  // AC-24: a day of failures.
  it("draws attention after a day of failures", () => {
    const s = status({
      state: SyncState.OFFLINE,
      attention: true,
      lastSuccessAt: timestampFromDate(new Date(2026, 11, 17, 9, 0)),
      lastError: "Couldn't reach the hub",
    });
    const l = statusLine(s, now);
    expect(l.tone).toBe("error");
    expect(l.line).toMatch(/^Not synced since Dec 17$/);
    expect(l.meta).toBe("Couldn't reach the hub.");
  });

  // AC-25: a removed device.
  it("says the device was removed", () => {
    expect(
      statusLine(status({ state: SyncState.UNAUTHORIZED, attention: true }), now),
    ).toMatchObject({
      line: "This device was removed from sync",
      tone: "error",
    });
  });

  // AC-18 and AC-20: the hub's own states win.
  it("shows a stopped hub and a port that can't be bound", () => {
    const hub = (h: object) =>
      status({ role: SyncRole.HUB, state: SyncState.OFFLINE, hub: create(HubStatusSchema, h) });
    expect(statusLine(hub({ stopped: true, port: 7443 }), now)).toMatchObject({
      line: "Hub stopped",
      tone: "off",
    });
    expect(
      statusLine(hub({ port: 7443, listenError: "address already in use" }), now),
    ).toMatchObject({
      line: "Can't listen on port 7443: address already in use",
      tone: "error",
    });
  });
});

describe("joinError", () => {
  it("names each refusal (AC-12)", () => {
    expect(joinError(new ConnectError("x", Code.InvalidArgument))).toBe(
      "This isn't a dayplan pairing link.",
    );
    expect(joinError(new ConnectError("x", Code.PermissionDenied))).toBe(
      "This link has expired or was already used. Ask for a new one.",
    );
    expect(joinError(new ConnectError("x", Code.Unavailable))).toMatch(
      /^Couldn't reach the worker/,
    );
    expect(joinError(new Error("boom"))).toBe("Joining failed. Try again.");
  });
});
