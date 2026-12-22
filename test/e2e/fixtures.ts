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
import { test as base, expect, type Locator, type Page } from "@playwright/test";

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

/**
 * Stops the fake clock, a second on from where it is, so from then on only `page.clock.runFor`
 * (or `fastForward`) moves it. The fixture's clock otherwise keeps flowing with real time, so a
 * spec that checks something is still on screen within a window (a grace period) would count
 * the real time its own steps take, which grows on a busy machine or with parallel workers.
 */
export async function pauseClock(page: Page): Promise<void> {
  // A second ahead, so the target is never in the past by the time the call lands.
  const now = await page.evaluate(() => Date.now());
  await page.clock.pauseAt(now + 1000);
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

/** Counts the requests the page sends to `method` (e.g. "LinkTasks"), answered or not. */
export function requests(page: Page, method: string): () => number {
  let n = 0;
  page.on("request", (r) => {
    if (r.url().endsWith(`/${method}`)) n++;
  });
  return () => n;
}

/**
 * Watches `el` (a row, or a part of it) for a Web Animation whose keyframes set `prop` to a value
 * matching `value`, and returns a function that resolves to whether one ran within 5 s (expect's
 * timeout) of the watch starting. Await it before the key press: the watch is then in place
 * when the key arrives. Animations started with `el.animate` (a nudge, a slide) are recorded as
 * they start, since a busy machine can fit a 220 ms nudge between two frames; others (CSS
 * animations) are looked for on every frame.
 */
export async function animates(
  el: Locator,
  prop: "transform" | "boxShadow" | "opacity",
  value: RegExp,
): Promise<() => Promise<boolean>> {
  const watch = await el.evaluateHandle(
    (e, [prop, source]) => {
      const re = new RegExp(source);
      const matches = (frames: Keyframe[]) => frames.some((k) => re.test(String(k[prop] ?? "")));
      let started = false;
      const animate = e.animate;
      const record = function (this: Element, ...args: Parameters<Element["animate"]>) {
        const a = animate.apply(this, args);
        if (a.effect instanceof KeyframeEffect && matches(a.effect.getKeyframes())) started = true;
        return a;
      };
      e.animate = record;
      const until = performance.now() + 5000;
      // An object, not the promise itself, so evaluateHandle returns without waiting for it.
      return {
        ran: new Promise<boolean>((resolve) => {
          const look = () => {
            const hit =
              started ||
              e.getAnimations().some((a) => matches((a.effect as KeyframeEffect).getKeyframes()));
            if (hit || performance.now() > until) {
              // Unhook unless another watch on `e` hooked in after this one (it calls through).
              if (e.animate === record) e.animate = animate;
              resolve(hit);
            } else requestAnimationFrame(look);
          };
          look();
        }),
      };
    },
    [prop, value.source] as const,
  );
  return () => watch.evaluate((w) => w.ran);
}

/** Watches whether `r` shakes sideways (a nudge): see animates. */
export const shakes = (r: Locator) => animates(r, "transform", /translateX\(-4px\)/);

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

/** Where a drag ends over its target: the top or bottom edge of a row, or a cell's empty area. */
export type Spot = { row: Locator; edge: "top" | "bottom" } | { empty: Locator };

/** A point in the viewport. */
export type Point = { x: number; y: number };

/** Where a drag aims for `to`: just inside a row's edge, or low in a cell's empty area. */
export async function pointOf(to: Spot): Promise<Point> {
  if ("row" in to) {
    const box = (await to.row.boundingBox())!;
    return {
      x: box.x + Math.min(44, box.width / 2),
      y: to.edge === "top" ? box.y + 4 : box.y + box.height - 4,
    };
  }
  const box = (await to.empty.boundingBox())!;
  return { x: box.x + box.width / 2, y: box.y + box.height - 12 }; // below the cell's rows
}

/**
 * Presses on `row` and nudges the pointer, which starts WebKit's native drag of it. Returns the
 * point pressed.
 */
export async function press(page: Page, row: Locator): Promise<Point> {
  await settled(page); // rows still sliding after the last move aren't where they'll be
  const from = (await row.boundingBox())!;
  const at = { x: from.x + Math.min(40, from.width / 2), y: from.y + from.height / 2 };
  await page.mouse.move(at.x, at.y);
  await page.mouse.down();
  await page.mouse.move(at.x + 4, at.y - 6, { steps: 4 });
  return at;
}

/** Moves a held drag, in steps, to `to`. */
export async function moveTo(page: Page, to: Point): Promise<void> {
  await page.mouse.move(to.x, to.y, { steps: 12 });
  // WebKit applies a drag's pointer moves one move late: one more lands the last one.
  await page.mouse.move(to.x, to.y + 1);
}

// Swipes (swipe-navigation). A trackpad swipe reaches the webview as a burst of wheel events:
// deltaX > 0 scrolls towards the next page (WebKit's deltaX already follows the system's scroll
// direction). The UI ends a gesture at a gap of more than SWIPE_PAUSE ms between the events'
// timestamps, so the helpers stamp each event's timeStamp themselves (the fake clock doesn't
// control it) and dispatch a whole burst in one page.evaluate: nothing waits on real time.

/** The contract's values (SWIPE in ui/src/lib/swipe.ts): travel that commits, gesture pause. */
export const SWIPE_THRESHOLD = 80;
export const SWIPE_PAUSE = 30;
/** The gap between two swipes: just over the pause, so the second is a new gesture. */
export const SWIPE_GAP = SWIPE_PAUSE + 1;

/** -1 = towards the previous page, 1 = towards the next page. */
export type SwipeDir = -1 | 1;

/** What a burst did: its last event's stamp, how many events the page swallowed, and the move. */
export type Burst = {
  /** The timeStamp of the burst's last event. */
  end: number;
  /** How many of its events had their default prevented. */
  prevented: number;
  /** How far the live page (`[data-page="live"]`) moved sideways one frame after the burst, in px. */
  shift: number;
};

/** The timeStamp a page's next burst starts at, when the caller doesn't give one. */
const nextStamp = new WeakMap<Page, number>();

/**
 * Dispatches one burst of synthetic wheel events (deltaMode pixels), `[dx, dy]` each, on `on`
 * (default: `main`) at its centre, all in one page.evaluate. Event i is stamped `t + i * step`;
 * `t` defaults to SWIPE_GAP ms after the page's last burst, so consecutive calls are separate
 * gestures, however long the test took in between.
 */
export async function swipe(
  page: Page,
  deltas: [number, number][],
  { t, step = 8, on }: { t?: number; step?: number; on?: Locator } = {},
): Promise<Burst> {
  const start = t ?? nextStamp.get(page) ?? 1000;
  const target = on ?? page.locator("main");
  const burst = await target.evaluate(
    async (el, { deltas, start, step }) => {
      const live = () => document.querySelector('[data-page="live"]');
      const before = live()?.getBoundingClientRect().x ?? 0;
      const box = el.getBoundingClientRect();
      const [x, y] = [box.x + box.width / 2, box.y + box.height / 2];
      let prevented = 0;
      deltas.forEach(([dx, dy], i) => {
        const ev = new WheelEvent("wheel", {
          deltaX: dx,
          deltaY: dy,
          deltaMode: WheelEvent.DOM_DELTA_PIXEL,
          clientX: x,
          clientY: y,
          bubbles: true,
          cancelable: true,
          composed: true,
        });
        Object.defineProperty(ev, "timeStamp", { value: start + i * step });
        if (!el.dispatchEvent(ev)) prevented++;
      });
      // Feedback is due within one frame of the gesture.
      await new Promise((done) => requestAnimationFrame(done));
      const after = live()?.getBoundingClientRect().x ?? 0;
      return { end: start + (deltas.length - 1) * step, prevented, shift: after - before };
    },
    { deltas, start, step },
  );
  nextStamp.set(page, burst.end + SWIPE_GAP);
  return burst;
}

/** The horizontal deltas of one deliberate swipe: about twice the threshold, ending in momentum. */
function swipeShape(): number[] {
  return [4, 10, 18, 26, 30, 26, 20, 14, 10, 7, 5, 3]; // 173 px, momentum still arriving
}

/**
 * One deliberate swipe towards `dir`: well past the threshold, with its momentum still arriving
 * when the burst ends (a next swipe starts SWIPE_GAP ms later, as touching the trackpad stops it).
 */
export function swipeOnce(
  page: Page,
  dir: SwipeDir,
  o: { t?: number; on?: Locator; drift?: number } = {},
): Promise<Burst> {
  return swipe(
    page,
    swipeShape().map((dx) => [dir * dx, o.drift ?? 0]),
    o,
  );
}

/**
 * One long, fast swipe towards `dir`: a quick rise and a long momentum tail that decays to
 * nothing, travelling many times the threshold, with every gap under the pause.
 */
export function longSwipe(page: Page, dir: SwipeDir, o: { t?: number } = {}): Promise<Burst> {
  const deltas: [number, number][] = [];
  for (const dx of [20, 60, 110, 140]) deltas.push([dir * dx, 0]);
  for (let dx = 140; dx >= 1; dx = Math.floor(dx * 0.93)) deltas.push([dir * dx, 0]);
  return swipe(page, deltas, { ...o, step: 12 });
}

/** A small sideways movement that stays under the threshold. */
export function shortSwipe(page: Page, dir: SwipeDir, o: { t?: number } = {}): Promise<Burst> {
  return swipe(
    page,
    [4, 8, 12, 12, 8, 5, 3].map((dx) => [dir * dx, 0]), // 52 px
    o,
  );
}

/**
 * Lets the swipe's idle time pass (a swipe that stopped short settles back on a timer), then
 * waits for any motion to finish.
 */
export async function swipeIdle(page: Page): Promise<void> {
  await page.clock.runFor(SWIPE_GAP);
  await settled(page);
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

/** Adds a task through the API as the last subtask of `parent` (on its day); returns its ID. */
export async function seedSubtask(page: Page, title: string, parent: string): Promise<string> {
  const res = await rpc<{ task: { id: string } }>(page, "AddTask", {
    clientId: SEED,
    title,
    parentTaskId: parent,
  });
  return res.task.id;
}

/** Sets task `id`'s reminder through the API under the seed client (`at` in RFC 3339). */
export async function seedReminder(page: Page, id: string, at: string): Promise<void> {
  await rpc(page, "SetReminder", { clientId: SEED, taskId: id, remindAt: at });
}

/** Task `id`'s pending reminder as the core has it (RFC 3339, in UTC), or null. */
export async function remindAt(
  page: Page,
  id: string,
  day = NOW.slice(0, 10),
): Promise<string | null> {
  const date = pbDate(day);
  const res = await rpc<{ tasks?: { id: string; remindAt?: string }[] }>(page, "GetSnapshot", {
    from: date,
    to: date,
  });
  return res.tasks?.find((t) => t.id === id)?.remindAt ?? null;
}

/** A task status as the API's Phase JSON name. */
export type PhaseName =
  | "PHASE_TODO"
  | "PHASE_DOING"
  | "PHASE_WAITING_FOR_FEEDBACK"
  | "PHASE_WAITING_FOR_REVIEW"
  | "PHASE_NEEDS_FOLLOW_UP"
  | "PHASE_BLOCKED"
  | "PHASE_DONE";

/** Sets a task's status through the API under the seed client (no UI undo history). */
export async function setPhase(page: Page, id: string, phase: PhaseName): Promise<void> {
  await rpc(page, "SetPhase", { clientId: SEED, taskId: id, phase });
}

/** Sets a task's status note through the API under the seed client (no UI undo history). */
export async function setStatusNote(page: Page, id: string, note: string): Promise<void> {
  await rpc(page, "SetStatusNote", { clientId: SEED, taskId: id, note });
}

/** The open status picker, named after its task ("Status of …"). */
export function statusMenu(page: Page): Locator {
  return page.getByRole("menu", { name: /^Status of/ });
}

/** The status picker's item for the status named `name` (e.g. "Waiting for review"). */
export function statusItem(page: Page, name: string): Locator {
  return page.getByRole("menuitemradio", { name, exact: true });
}

/** Sets a task's notes through the API under the seed client (no UI undo history). */
export async function setNotes(page: Page, id: string, notes: string): Promise<void> {
  await rpc(page, "UpdateTask", { clientId: SEED, task: { id, notes }, updateMask: "notes" });
}

/** Adds a task (on `day`, or today) with `notes` through the API, and returns its ID. */
export async function seedNotes(
  page: Page,
  title: string,
  notes: string,
  day?: string,
): Promise<string> {
  const id = await seedTask(page, title, day);
  if (notes !== "") await setNotes(page, id, notes);
  return id;
}

// Link helpers (links.spec.ts and link-click.spec.ts; seedLink is below).

/**
 * The blocked and link glyphs of the day list's row titled `title`. The blocked glyph is named
 * "Blocked by N task(s)", apart from a Blocked status's tag button, "Blocked".
 */
export function glyphs(page: Page, title: string): { blocked: Locator; linked: Locator } {
  const r = page
    .getByRole("listbox", { name: "Tasks" })
    .getByRole("option")
    .filter({ hasText: title });
  return {
    blocked: r.getByRole("button", { name: /^Blocked by/ }),
    linked: r.getByRole("button", { name: "Linked" }),
  };
}

// Notes locators. The notes glyph is the button "Show notes", and role names match substrings
// by default, so the disclosure "Notes" (and its neighbours) always match the name exactly.

/** The rendered notes of the expanded row (inside `scope`: the page, a row or a cell). */
export function renderedNotes(scope: Page | Locator): Locator {
  return scope.getByRole("group", { name: "Notes", exact: true });
}

/** The raw-text notes field of the expanded row (inside `scope`: the page, a row or a cell). */
export function notesField(scope: Page | Locator): Locator {
  return scope.getByRole("textbox", { name: "Notes", exact: true });
}

/** The notes disclosure (chevron) of `row`. */
export function disclosure(row: Locator): Locator {
  return row.getByRole("button", { name: "Notes", exact: true });
}

/** Completes a task through the API, at the core's current time. */
export async function seedComplete(page: Page, id: string): Promise<void> {
  await rpc(page, "CompleteTask", { clientId: SEED, taskId: id });
}

/** A task's priority level, as the rows and the counter name it. */
export type Level = "none" | "low" | "medium" | "high";

/** Each level as the API's Priority enum JSON. */
const PRIORITY: Record<Level, string> = {
  none: "PRIORITY_UNSPECIFIED",
  low: "PRIORITY_LOW",
  medium: "PRIORITY_MEDIUM",
  high: "PRIORITY_HIGH",
};

/** Sets a task's priority through the API. */
export async function seedPriority(page: Page, id: string, level: Level): Promise<void> {
  await rpc(page, "SetPriority", { clientId: SEED, taskId: id, priority: PRIORITY[level] });
}

/** Adds a task through the API on `day` (or today) with `level`, and returns its ID. */
export async function seedWith(
  page: Page,
  title: string,
  level: Level,
  day?: string,
): Promise<string> {
  const id = await seedTask(page, title, day);
  if (level !== "none") await seedPriority(page, id, level);
  return id;
}

/** Links `dependent` to `prereq` through the API: "dependent <kind> prereq". */
export async function seedLink(
  page: Page,
  dependent: string,
  prereq: string,
  kind: "LINK_KIND_BLOCKED_BY" | "LINK_KIND_DEPENDS_ON",
): Promise<void> {
  await rpc(page, "LinkTasks", {
    clientId: SEED,
    taskId: dependent,
    prerequisiteTaskId: prereq,
    kind,
  });
}

/**
 * Selects the row named `title` (exactly) from the keyboard: j down to the last row, then k up,
 * so the row may sit above or below the selection (or there may be none yet).
 */
export async function selectRow(page: Page, title: string): Promise<void> {
  const selected = page.getByRole("option", { selected: true });
  const target = page.getByRole("option", { name: title, exact: true, selected: true });
  const current = async () =>
    (await selected.count()) ? await selected.first().getAttribute("id") : null;
  for (const key of ["j", "k"]) {
    for (let i = 0; i < 20; i++) {
      if (await target.count()) return;
      const before = await current();
      await page.keyboard.press(key);
      if ((await current()) === before) break;
    }
  }
  await expect(target).toHaveCount(1);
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

/** A notification the app showed for a due reminder (notify.Notification). */
export type Notification = { id: string; title: string; body: string; day: string };

/** The reminders delivered since the last reset: shown, withdrawn, and permission requests. */
export type Notifications = { sent: Notification[]; withdrawn: string[]; authorizations: number };

/** What the server's notifier recorded since the last reset, as macOS would have shown it. */
export async function notifications(page: Page): Promise<Notifications> {
  const res = await page.request.get("/__e2e/notifications");
  if (!res.ok()) throw new Error(`/__e2e/notifications: ${res.status()}`);
  return (await res.json()) as Notifications;
}

/** Answers task `id`'s notification with a Snooze choice, as from the alert's Options menu. */
export async function respond(
  page: Page,
  id: string,
  snooze: "10m" | "1h" | "tomorrow",
): Promise<void> {
  const res = await page.request.post("/__e2e/respond", { data: { taskId: id, snooze } });
  if (!res.ok()) throw new Error(`/__e2e/respond: ${res.status()} ${await res.text()}`);
}

/** The first server instance's port; worker i talks to the instance on port + i. */
const port = Number(process.env.E2E_PORT ?? 4791);

export const test = base.extend<{ fakeClock: boolean; fresh: void; noErrors: void }>({
  // Each worker has its own server instance (playwright.config.ts), so its tests reset and
  // seed a database no other worker sees. parallelIndex stays below `workers`, even when a
  // worker restarts after a failure.
  // eslint-disable-next-line no-empty-pattern
  baseURL: async ({}, use, testInfo) => {
    await use(`http://127.0.0.1:${port + testInfo.parallelIndex}`);
  },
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

/**
 * Asserts that `rows` are the tasks titled `titles`, in order. Rows are named by their title, so
 * this ignores the other text a row shows (an expanded row's reminder line, a chip's time).
 */
export async function expectTitles(rows: Locator, titles: string[]): Promise<void> {
  await expect(rows).toHaveCount(titles.length);
  for (const [i, title] of titles.entries()) {
    await expect(rows.nth(i)).toHaveAccessibleName(title);
  }
}

/**
 * Sends the UI a Wails event as the desktop shell would (e.g. "notifications:status"): through
 * the runtime's own dispatcher, so the app's ShellBridge receives it as in the app.
 */
export async function shellEvent(page: Page, name: string, data?: unknown): Promise<void> {
  await page.evaluate(
    ([name, data]) => {
      const w = window as unknown as {
        _wails: { dispatchWailsEvent(e: { name: unknown; data: unknown }): void };
      };
      w._wails.dispatchWailsEvent({ name, data });
    },
    [name, data] as const,
  );
}

/**
 * Records the events the UI sends to the desktop shell (Wails runtime Events.Emit), by name, in
 * order; the e2e server has no shell, so each is answered here. Other runtime calls go on.
 */
export async function shellEmits(page: Page): Promise<() => string[]> {
  const names: string[] = [];
  await page.route("**/wails/runtime", async (route) => {
    const body = route.request().postDataJSON() as { object: number; args?: { name?: string } };
    if (body.object !== 3) return route.fallback(); // 3 = Events
    names.push(body.args?.name ?? "");
    await route.fulfill({ json: true });
  });
  return () => [...names];
}
