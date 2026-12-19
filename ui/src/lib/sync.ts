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
// The sync panel's pure rules (docs/adr/0036-hub-mode-and-sync-control.md): the one status line
// the panel and the sync button's name show, and the messages of a failed join.
import { Code, ConnectError } from "@connectrpc/connect";
import { timestampDate } from "@bufbuild/protobuf/wkt";
import { SyncRole, SyncState, type SyncStatus } from "../gen/dayplan/v1/sync_control_pb";
import { relativeTime } from "./time";

/** How a status line looks: its dot's tone. */
export type Tone = "ok" | "warn" | "error" | "off";

/** The status line: a main line, an optional quieter second line and the dot's tone. */
export interface StatusLine {
  line: string;
  meta?: string;
  tone: Tone;
}

/** "Dec 17": a day in a "Not synced since" line. */
function shortDay(d: Date): string {
  return d.toLocaleDateString(undefined, { month: "short", day: "numeric" });
}

/** A count of pending local changes, or nothing when there are none. */
function waiting(n: number): string | undefined {
  if (n <= 0) return undefined;
  return n === 1 ? "1 change waiting" : `${n} changes waiting`;
}

/**
 * The status line for s at `now`. Attention (a day of failures, a removed device, a hub that
 * can't listen) shows in the line and the error tone; other failures stay quiet.
 */
export function statusLine(s: SyncStatus | undefined, now: Date): StatusLine {
  if (!s || s.role === SyncRole.OFF || s.role === SyncRole.UNSPECIFIED) {
    return {
      line: "Sync is off",
      meta: "Keep this Mac's tasks on your other devices.",
      tone: "off",
    };
  }
  const hub = s.hub;
  if (hub?.stopped) {
    return {
      line: "Hub stopped",
      meta: "Other devices sync again when you start it.",
      tone: "off",
    };
  }
  if (hub && hub.listenError) {
    return {
      line: `Can't listen on port ${hub.port}: ${hub.listenError}`,
      meta: "Choose another port in Hub settings.",
      tone: "error",
    };
  }
  if (s.state === SyncState.UNAUTHORIZED) {
    return {
      line: "This device was removed from sync",
      meta: "Reset sync, then join again with a new link.",
      tone: "error",
    };
  }
  const last = s.lastSuccessAt ? timestampDate(s.lastSuccessAt) : undefined;
  if (s.state === SyncState.OFFLINE) {
    if (s.attention) {
      const since = last ?? (s.pairedAt ? timestampDate(s.pairedAt) : undefined);
      return {
        line: since ? `Not synced since ${shortDay(since)}` : "Not synced yet",
        meta: s.lastError ? `${s.lastError}.` : undefined,
        tone: "error",
      };
    }
    return {
      line: last ? `Offline · last synced ${relativeTime(last, now)}` : "Offline",
      meta: "Changes are kept and sync when the hub is back.",
      tone: "warn",
    };
  }
  if (!last)
    return { line: "Waiting for first sync", meta: waiting(s.pendingChanges), tone: "warn" };
  return { line: `Synced ${relativeTime(last, now)}`, meta: waiting(s.pendingChanges), tone: "ok" };
}

/** The message of a failed JoinWorker, shown in place under the link field. */
export function joinError(err: unknown): string {
  const code = err instanceof ConnectError ? err.code : Code.Unknown;
  switch (code) {
    case Code.InvalidArgument:
      return "This isn't a dayplan pairing link.";
    case Code.PermissionDenied:
      return "This link has expired or was already used. Ask for a new one.";
    case Code.Unavailable:
      return "Couldn't reach the worker. Check that it's running and on this network.";
    case Code.FailedPrecondition:
      return "Sync is already on. Reset sync first.";
  }
  return "Joining failed. Try again.";
}
