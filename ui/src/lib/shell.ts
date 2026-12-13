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

// The UI's seam over the desktop shell: the Wails custom events that carry shell facts (a task
// to reveal after a notification click, the notification permission, opening System Settings),
// never planner data. Components get a ShellBridge; tests and the browser get fakeShell(). Only
// the runtime's type is imported here: App.svelte hands the runtime's Events to wailsShell.
import type { Events } from "@wailsio/runtime";
import { fromDayKey } from "./day";
import { errors } from "./errors.svelte";
import type { Theme } from "./theme";

/** The shell's events, seen from the UI. */
export interface ShellBridge {
  /** Calls cb when the shell asks to show a task (a notification click); returns the unsubscribe. */
  onReveal(cb: (r: { id: string; day: Date }) => void): () => void;
  /** Calls cb with each notification permission status the shell pushes; returns the unsubscribe. */
  notificationsAllowed(cb: (allowed: boolean) => void): () => void;
  /** Asks the shell for the current notification permission (answered through notificationsAllowed). */
  checkNotifications(): void;
  /** Opens System Settings → Notifications for dayplan. */
  openNotificationSettings(): void;
  /** Tells the shell the UI mounted, so it flushes a reveal kept from a launch by a click. */
  ready(): void;
  /** Sets the native window's appearance (nil for "system", ADR 0027). */
  setTheme(theme: Theme): void;
  /** Calls cb with each macOS appearance the shell pushes (dark or not); returns the unsubscribe. */
  onSystemTheme(cb: (dark: boolean) => void): () => void;
}

/** The shell's events (main.go's event names). */
const SHELL_READY = "shell:ready";
const REVEAL = "reveal";
const NOTIFICATIONS_CHECK = "notifications:check";
const NOTIFICATIONS_STATUS = "notifications:status";
const NOTIFICATIONS_SETTINGS = "notifications:settings";
const THEME_SET = "theme:set";
const THEME_SYSTEM = "theme:system";

/** The runtime calls the bridge uses (`Events` from @wailsio/runtime, handed over by App). */
export type ShellEvents = Pick<typeof Events, "On" | "Emit">;

/** The bridge over the runtime's `events`. */
export function wailsShell(events: ShellEvents): ShellBridge {
  // Outside the desktop app (the browser, e2e) nothing answers an emit: the call fails and the
  // UI carries on without the shell.
  const emit = (name: string, data?: unknown) =>
    void events
      .Emit(name, data)
      .catch((err) => errors.warn(err, `Couldn't tell the shell ${name}`));
  return {
    onReveal: (cb) =>
      events.On(REVEAL, (e) => {
        const r = revealOf(e.data);
        if (r) cb(r);
      }),
    notificationsAllowed: (cb) =>
      events.On(NOTIFICATIONS_STATUS, (e) =>
        cb((e.data as { allowed?: unknown })?.allowed === true),
      ),
    checkNotifications: () => emit(NOTIFICATIONS_CHECK),
    openNotificationSettings: () => emit(NOTIFICATIONS_SETTINGS),
    ready: () => emit(SHELL_READY),
    setTheme: (t) => emit(THEME_SET, t),
    onSystemTheme: (cb) =>
      events.On(THEME_SYSTEM, (e) => {
        const dark = (e.data as { dark?: unknown })?.dark;
        if (typeof dark === "boolean") cb(dark);
      }),
  };
}

/**
 * The task a `reveal` event asks to show: `{id, day: "YYYY-MM-DD"}`. A day that doesn't read
 * as one is today (the view finds the task's day anyway); no id, nothing to show.
 */
export function revealOf(data: unknown): { id: string; day: Date } | undefined {
  const { id, day } = (data ?? {}) as { id?: unknown; day?: unknown };
  if (typeof id !== "string" || !id) return undefined;
  const now = new Date();
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  return { id, day: (typeof day === "string" && fromDayKey(day)) || today };
}

/** A bridge for tests and the browser, with the shell's side driven by hand. */
export function fakeShell(): ShellBridge & {
  reveal(id: string, day: Date): void;
  setAllowed(allowed: boolean): void;
  /** The last theme the UI set; none until set. */
  theme: Theme | undefined;
  /** Pushes a macOS appearance, as the shell does. */
  systemTheme(dark: boolean): void;
} {
  const listeners = new Set<(allowed: boolean) => void>();
  const reveals = new Set<(r: { id: string; day: Date }) => void>();
  const systems = new Set<(dark: boolean) => void>();
  /** The status set by hand, answered to every check; none until set. */
  let allowed: boolean | undefined;
  return {
    onReveal(cb) {
      reveals.add(cb);
      return () => reveals.delete(cb);
    },
    notificationsAllowed(cb) {
      listeners.add(cb);
      return () => listeners.delete(cb);
    },
    checkNotifications() {
      if (allowed !== undefined) for (const cb of listeners) cb(allowed);
    },
    openNotificationSettings() {},
    ready() {},
    theme: undefined,
    setTheme(t) {
      this.theme = t;
    },
    onSystemTheme(cb) {
      systems.add(cb);
      return () => systems.delete(cb);
    },
    systemTheme(dark) {
      for (const cb of systems) cb(dark);
    },
    reveal(id, day) {
      for (const cb of reveals) cb({ id, day });
    },
    setAllowed(a) {
      allowed = a;
      for (const cb of listeners) cb(a);
    },
  };
}
