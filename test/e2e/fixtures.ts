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

// Shared fixtures for the e2e specs: import `test` and `expect` from here, not from
// @playwright/test. Every test starts from a fresh database with the browser and the core
// clocks at NOW; the helpers drive the server's /__e2e control endpoints.
import { test as base, expect, type Page } from "@playwright/test";

export { expect };

/** The time every test starts at: Tuesday 1 December 2026, 09:00 in the test time zone. */
export const NOW = "2026-12-01T09:00:00+01:00";

async function control(page: Page, endpoint: string, params: Record<string, string | number>) {
  const query = new URLSearchParams(Object.entries(params).map(([k, v]) => [k, String(v)]));
  const res = await page.request.post(`/__e2e/${endpoint}?${query}`);
  if (!res.ok()) {
    throw new Error(`/__e2e/${endpoint}: ${res.status()} ${await res.text()}`);
  }
}

/** Replaces the server's database and core with fresh ones, with the core clock at `now`. */
export async function reset(page: Page, now: string = NOW): Promise<void> {
  await control(page, "reset", { now });
}

/** Moves both clocks, the browser's and the core's, to `iso` (RFC 3339). Timers keep running. */
export async function setNow(page: Page, iso: string): Promise<void> {
  await page.clock.setSystemTime(new Date(iso));
  await control(page, "clock", { now: iso });
}

/** Delays every API call by `ms` milliseconds until the next reset (0 turns it off). */
export async function setDelay(page: Page, ms: number): Promise<void> {
  await control(page, "delay", { ms });
}

/** Makes the next `n` writes to the database fail, as if the disk were full. */
export async function failNextWrites(page: Page, n: number): Promise<void> {
  await control(page, "fail", { n });
}

/**
 * Adds tasks to today through the command bar at the top, as a user would, and
 * waits until the core has saved each one.
 */
export async function addTasks(page: Page, ...titles: string[]): Promise<void> {
  const input = page.getByRole("textbox", { name: "New task" }).first();
  for (const title of titles) {
    const saved = page.waitForResponse((r) => r.url().endsWith("/AddTask") && r.ok());
    await input.fill(title);
    await input.press("Enter");
    await saved;
  }
}

/** Counts the core's successful answers to `rpc` (e.g. "MoveTask"). */
export function answers(page: Page, rpc: string): () => number {
  let n = 0;
  page.on("response", (r) => {
    if (r.url().endsWith(`/${rpc}`) && r.ok()) n++;
  });
  return () => n;
}

/**
 * Resolves once the core has answered every UpdateTask sent so far (and at least one), notes
 * saves or not: callers use it after a notes edit, when those are the only updates in flight.
 */
export function notesSaved(page: Page): () => Promise<void> {
  let sent = 0;
  let answered = 0;
  page.on("request", (r) => {
    if (r.url().endsWith("/UpdateTask")) sent++;
  });
  page.on("response", (r) => {
    if (r.url().endsWith("/UpdateTask") && r.ok()) answered++;
  });
  return () => expect.poll(() => sent > 0 && answered === sent).toBe(true);
}

/**
 * Waits until the rows' slides (and any other animation) have finished, so they sit in their
 * places: measure rows with this before pointing at them after a reorder.
 */
export async function settled(page: Page): Promise<void> {
  await page.evaluate(() => Promise.allSettled(document.getAnimations().map((a) => a.finished)));
}

/** The Connect procedure prefix of the planner service. */
export const API = "/dayplan.v1.PlannerService";

/** The client ID used to seed data through the API, so the UI's own undo history stays empty. */
export const SEED = "e2e-seed";

/** Calls a planner RPC with the Connect JSON protocol and returns the decoded response. */
export async function rpc<T>(page: Page, method: string, body: object): Promise<T> {
  const res = await page.request.post(`${API}/${method}`, { data: body });
  if (!res.ok()) throw new Error(`${method}: ${res.status()} ${await res.text()}`);
  return (await res.json()) as T;
}

/** A day ("YYYY-MM-DD") as the API's google.type.Date JSON. */
export function pbDate(day: string): { year: number; month: number; day: number } {
  const [year, month, d] = day.split("-").map(Number);
  return { year, month, day: d };
}

/** Adds a task through the API (on `day`, "YYYY-MM-DD", or today) and returns its ID. */
export async function seedTask(page: Page, title: string, day?: string): Promise<string> {
  const body: Record<string, unknown> = { clientId: SEED, title };
  if (day) body.day = pbDate(day);
  const res = await rpc<{ task: { id: string } }>(page, "AddTask", body);
  return res.task.id;
}

/** A report the UI sent to the core's log (apphttp.Report). */
export type Report = {
  kind: "error" | "warn" | "ready";
  message?: string;
  stack?: string;
  detail?: string;
};

/** The UI's reports since the last reset, oldest first. */
export async function reports(page: Page): Promise<Report[]> {
  const res = await page.request.get("/__e2e/reports");
  if (!res.ok()) throw new Error(`/__e2e/reports: ${res.status()}`);
  return ((await res.json()) as Report[] | null) ?? [];
}

export const test = base.extend<{ fakeClock: boolean; fresh: void; noErrors: void }>({
  // Off with `test.use({ fakeClock: false })` for specs that time real frames: the fake clock
  // drives requestAnimationFrame and performance.now from its own timers. Without it, the
  // browser runs on the wall clock, so such specs reset the core to the real time too.
  fakeClock: [true, { option: true }],
  fresh: [
    async ({ page, fakeClock }, use) => {
      await reset(page, NOW);
      // Installed before the first navigation, so the page only ever sees the fake clock.
      // It starts at NOW and keeps flowing; setNow jumps it.
      if (fakeClock) await page.clock.install({ time: new Date(NOW) });
      await use();
    },
    { auto: true },
  ],
  // Every test fails if the UI hit an error it showed the user or threw one nobody caught,
  // even when the test's own assertions passed: a blank screen must never pass the suite.
  noErrors: [
    async ({ page }, use) => {
      const thrown: string[] = [];
      page.on("pageerror", (err) => thrown.push(err.stack ?? err.message));
      await use();
      expect(thrown, "uncaught errors in the page").toEqual([]);
      const errs = (await reports(page)).filter((r) => r.kind === "error");
      expect(errs, "errors the UI reported").toEqual([]);
    },
    { auto: true },
  ],
});
