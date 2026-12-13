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

import { afterEach, describe, expect, it, vi } from "vitest";
import { dayKey, toPbDate } from "./day";
import { fakeShell, revealOf, wailsShell, type ShellEvents } from "./shell";

const key = (d: Date) => dayKey(toPbDate(d));

describe("revealOf", () => {
  afterEach(() => vi.useRealTimers());

  it("reads the task and its day", () => {
    const r = revealOf({ id: "t1", day: "2026-12-08" });
    expect(r?.id).toBe("t1");
    expect(r && key(r.day)).toBe("2026-12-08");
  });

  it("takes today for a missing or unreadable day", () => {
    vi.useFakeTimers({ now: new Date(2026, 11, 1, 9, 30) });
    for (const day of [undefined, "", "Dec 8", 20261208]) {
      const r = revealOf({ id: "t1", day });
      expect(r && key(r.day), String(day)).toBe("2026-12-01");
      expect(r?.day.getHours()).toBe(0);
    }
  });

  it("ignores an event without a task", () => {
    for (const data of [undefined, null, "t1", {}, { id: "" }, { id: 7, day: "2026-12-08" }]) {
      expect(revealOf(data), JSON.stringify(data)).toBeUndefined();
    }
  });
});

describe("wailsShell", () => {
  /** A stand-in for the runtime's Events: one listener per name, emits recorded. */
  function fakeEvents() {
    const listeners = new Map<string, (e: { data: unknown }) => void>();
    const emitted: string[] = [];
    const data: unknown[] = [];
    const events = {
      On: (name: string, cb: (e: { data: unknown }) => void) => {
        listeners.set(name, cb);
        return () => listeners.delete(name);
      },
      Emit: (name: string, d?: unknown) => {
        emitted.push(name);
        data.push(d);
        return Promise.resolve();
      },
    } as unknown as ShellEvents;
    const dispatch = (name: string, d: unknown) => listeners.get(name)?.({ data: d });
    return { events, dispatch, emitted, data };
  }

  it("passes the shell's reveal events on until unsubscribed", () => {
    const { events, dispatch } = fakeEvents();
    const seen: string[] = [];
    const stop = wailsShell(events).onReveal((r) => seen.push(`${r.id} ${key(r.day)}`));
    dispatch("reveal", { id: "t1", day: "2026-12-08" });
    dispatch("reveal", { day: "2026-12-08" });
    stop();
    dispatch("reveal", { id: "t2", day: "2026-12-09" });
    expect(seen).toEqual(["t1 2026-12-08"]);
  });

  it("reads the permission status and emits the UI's requests", () => {
    const { events, dispatch, emitted } = fakeEvents();
    const shell = wailsShell(events);
    const seen: boolean[] = [];
    shell.notificationsAllowed((a) => seen.push(a));
    dispatch("notifications:status", { allowed: true });
    dispatch("notifications:status", {});
    shell.checkNotifications();
    shell.openNotificationSettings();
    shell.ready();
    expect(seen).toEqual([true, false]);
    expect(emitted).toEqual(["notifications:check", "notifications:settings", "shell:ready"]);
  });

  // AC-11: the choice goes to the shell, which sets the native window's appearance.
  it("emits the theme with its value", () => {
    const { events, emitted, data } = fakeEvents();
    const shell = wailsShell(events);
    shell.setTheme("dark");
    shell.setTheme("system");
    expect(emitted).toEqual(["theme:set", "theme:set"]);
    expect(data).toEqual(["dark", "system"]);
  });

  it("passes the macOS appearance on, ignoring anything but a boolean", () => {
    const { events, dispatch } = fakeEvents();
    const seen: boolean[] = [];
    const stop = wailsShell(events).onSystemTheme((d) => seen.push(d));
    dispatch("theme:system", { dark: true });
    dispatch("theme:system", { dark: "yes" });
    dispatch("theme:system", null);
    dispatch("theme:system", { dark: false });
    stop();
    dispatch("theme:system", { dark: true });
    expect(seen).toEqual([true, false]);
  });
});

describe("fakeShell", () => {
  it("reveals to its listeners by hand", () => {
    const shell = fakeShell();
    const seen: string[] = [];
    const stop = shell.onReveal((r) => seen.push(`${r.id} ${key(r.day)}`));
    shell.reveal("t1", new Date(2026, 11, 8));
    stop();
    shell.reveal("t2", new Date(2026, 11, 9));
    expect(seen).toEqual(["t1 2026-12-08"]);
  });
});
