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
import { createClient, createRouterTransport, type ServiceImpl } from "@connectrpc/connect";
import { cleanup, fireEvent, render, screen } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  SyncControlService,
  SyncRole,
  SyncState as State,
  SyncStatusSchema,
} from "../../gen/dayplan/v1/sync_control_pb";
import { SyncState } from "../sync.svelte";
import SyncMenu from "./SyncMenu.svelte";

const now = new Date(2026, 11, 19, 12, 0);
const status = (s: MessageInitShape<typeof SyncStatusSchema>) => create(SyncStatusSchema, s);

/** A SyncState over a fake service, its status set directly. */
function syncWith(
  impl: Partial<ServiceImpl<typeof SyncControlService>>,
  s?: MessageInitShape<typeof SyncStatusSchema>,
) {
  const transport = createRouterTransport(({ service }) => service(SyncControlService, impl));
  const sync = new SyncState(createClient(SyncControlService, transport));
  if (s) sync.status = status(s);
  return sync;
}

function show(sync: SyncState, open = true) {
  const ontoggle = vi.fn();
  const onclose = vi.fn();
  render(SyncMenu, { sync, now, open, ontoggle, onclose });
  return { ontoggle, onclose };
}

describe("SyncMenu", () => {
  afterEach(cleanup);

  it("names the status on the corner button, with a mark only when sync needs attention", async () => {
    const quiet = syncWith(
      {},
      {
        role: SyncRole.JOINED,
        state: State.SYNCING,
        lastSuccessAt: timestampFromDate(new Date(now.getTime() - 5 * 60_000)),
      },
    );
    const { ontoggle } = show(quiet, false);
    const b = screen.getByRole("button", { name: "Sync: Synced 5 min ago" });
    expect(b.getAttribute("aria-expanded")).toBe("false");
    expect(b.querySelector(".mark")).toBeNull();
    await fireEvent.click(b);
    expect(ontoggle).toHaveBeenCalledOnce();
    cleanup();
    show(
      syncWith({}, { role: SyncRole.JOINED, state: State.UNAUTHORIZED, attention: true }),
      false,
    );
    const removed = screen.getByRole("button", { name: "Sync: This device was removed from sync" });
    expect(removed.querySelector(".mark")).not.toBeNull();
  });

  // AC-1: with sync off, the panel offers the hub and join choices; making the hub calls BecomeHub.
  it("makes this Mac the hub from the off view", async () => {
    const becomeHub = vi.fn(() => ({ status: { role: SyncRole.HUB, state: State.SYNCING } }));
    const sync = syncWith({ becomeHub }, { role: SyncRole.OFF });
    show(sync);
    expect(screen.getByRole("button", { name: /Join an existing hub/ })).toBeTruthy();
    await fireEvent.click(screen.getByRole("button", { name: /Make this Mac the hub/ }));
    await vi.waitFor(() => expect(sync.status?.role).toBe(SyncRole.HUB));
    expect(becomeHub).toHaveBeenCalledOnce();
    await vi.waitFor(() =>
      expect(screen.getByRole("button", { name: /Hub settings/ })).toBeTruthy(),
    );
  });

  it("offers devices and hub settings only on the hub", () => {
    show(syncWith({}, { role: SyncRole.JOINED, state: State.SYNCING }));
    expect(screen.getByRole("button", { name: /Pair a device/ })).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Devices/ })).toBeNull();
    expect(screen.getByRole("button", { name: "Reset sync…" })).toBeTruthy();
  });

  // Esc first cancels an open confirmation, without closing the panel.
  it("cancels a confirmation with Esc before closing", async () => {
    const resetSync = vi.fn(() => ({ status: { role: SyncRole.OFF } }));
    const { onclose } = show(
      syncWith({ resetSync }, { role: SyncRole.JOINED, state: State.SYNCING }),
    );
    await fireEvent.click(screen.getByRole("button", { name: "Reset sync…" }));
    const group = screen.getByRole("group", { name: "Reset sync?" });
    await fireEvent.keyDown(group, { key: "Escape" });
    expect(onclose).not.toHaveBeenCalled();
    expect(screen.queryByRole("group", { name: "Reset sync?" })).toBeNull();
    expect(resetSync).not.toHaveBeenCalled();
    await fireEvent.click(screen.getByRole("button", { name: "Reset sync…" }));
    await fireEvent.click(screen.getByRole("button", { name: "Reset sync" }));
    await vi.waitFor(() => expect(resetSync).toHaveBeenCalledOnce());
  });
});
