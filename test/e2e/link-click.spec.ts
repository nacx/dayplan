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

// Link tasks by click and color the link glyphs (link-ui AC-1..AC-10, AC-12..AC-17; AC-11 is
// links.spec.ts).
//
// What these specs rely on in the UI:
// - each full row has at most one link glyph, a button out of the Tab order named by its state:
//   "Blocked by N task(s)" (an unfinished blocker), "Linked to N task(s)" (any other live link)
//   or "Link task" (no links: faint, shown only while the row is hovered or selected). Its
//   tooltip repeats the name and mentions the `l` key. Unselected compact (month) rows have none;
// - the blocked and linked glyphs are drawn in the tokens --link-blocked and --link-linked;
// - clicking the glyph selects the row and toggles the link popover (the dialog of links.spec.ts)
//   on it, as `l` does, in the day list and in the week and month cells.
import type { Locator, Page } from "@playwright/test";
import {
  cell,
  cellRow,
  header,
  shortcuts,
  listRows,
  open,
  selectedRow,
  MON,
  SUN,
  tab,
  TUE,
} from "./calendar";
import {
  disclosure,
  expect,
  glyphs,
  renderedNotes,
  rpc,
  SEED,
  seedLink,
  seedNotes,
  seedTask,
  settled,
  swipeIdle,
  swipeOnce,
  test,
} from "./fixtures";

type Scheme = "light" | "dark";
const SCHEMES: Scheme[] = ["light", "dark"];

/** The row titled `title` in the day list. */
function row(page: Page, title: string): Locator {
  return page
    .getByRole("listbox", { name: "Tasks" })
    .getByRole("option")
    .filter({ hasText: title });
}

/**
 * The link glyph of `r`, whatever its state. Anchored names, so the expanded row's "Unlink"
 * buttons never match.
 */
function linkGlyph(r: Locator): Locator {
  return r.getByRole("button", { name: /^(Blocked|Linked|Link task)/ });
}

/** The glyph of a row with no links. */
function quietGlyph(r: Locator): Locator {
  return r.getByRole("button", { name: "Link task", exact: true });
}

/** The Blocked glyph of `r`. */
function blockedGlyph(r: Locator): Locator {
  return r.getByRole("button", { name: /^Blocked/ });
}

/** The Linked glyph of `r`. */
function linkedGlyph(r: Locator): Locator {
  return r.getByRole("button", { name: /^Linked/ });
}

/** The priority dot of `r`. */
function dot(r: Locator): Locator {
  return r.getByRole("button", { name: /^Priority: / });
}

/** The link popover and its parts. */
function popover(page: Page) {
  const dialog = page.getByRole("dialog");
  return {
    dialog,
    filter: dialog.getByRole("combobox"),
    blockedBy: dialog.getByRole("radio", { name: "Blocked by" }),
    dependsOn: dialog.getByRole("radio", { name: "Depends on" }),
    candidates: dialog.getByRole("option"),
    candidate: (title: string) => dialog.getByRole("option").filter({ hasText: title }),
  };
}

/** Moves the mouse off every row. */
async function away(page: Page): Promise<void> {
  await page.mouse.move(1, 1);
}

/**
 * Moves the selection with j (then k) until the row named `title` is selected on the shown page
 * (in the list, or in the focused calendar cell).
 */
async function selectTitled(page: Page, title: string): Promise<void> {
  const selected = selectedRow(page);
  const isIt = async () =>
    (await selected.count()) === 1 && ((await selected.textContent()) ?? "").includes(title);
  for (const key of ["j", "k"]) {
    for (let i = 0; i < 12; i++) {
      if (await isIt()) return;
      await page.keyboard.press(key);
    }
  }
  await expect(selected).toContainText(title);
}

/**
 * Whether `r` shows a link glyph: one is laid out, not hidden, and not fully transparent (its
 * own opacity times its ancestors').
 */
function glyphShown(r: Locator): Promise<boolean> {
  return r.evaluate((li) => {
    const name = /^(Blocked|Linked|Link task)/;
    for (const b of li.querySelectorAll("button")) {
      if (!name.test(b.getAttribute("aria-label") ?? "")) continue;
      const box = b.getBoundingClientRect();
      if (box.width === 0 || box.height === 0) continue;
      if (getComputedStyle(b).visibility === "hidden") continue;
      let opacity = 1;
      for (let e: Element | null = b; e && e !== li.parentElement; e = e.parentElement) {
        opacity *= Number(getComputedStyle(e).opacity);
      }
      if (opacity > 0.05) return true;
    }
    return false;
  });
}

/** The opacity `el` is drawn with: its own times its ancestors' up to the row. */
function drawnOpacity(el: Locator): Promise<number> {
  return el.evaluate((e) => {
    let opacity = 1;
    for (let n: Element | null = e; n && n.getAttribute("role") !== "option"; n = n.parentElement) {
      opacity *= Number(getComputedStyle(n).opacity);
    }
    return opacity;
  });
}

/** The text color of `el`, as the browser computes it ("rgb(…)"). */
function colorOf(el: Locator): Promise<string> {
  return el.evaluate((e) => getComputedStyle(e).color);
}

/** Resolves CSS custom properties as colors in the current scheme ("" when one isn't defined). */
function tokens(page: Page, names: string[]): Promise<Record<string, string>> {
  return page.evaluate((names) => {
    const sentinel = "rgb(1, 2, 3)";
    const host = document.createElement("div");
    host.style.cssText = `position:absolute;visibility:hidden;color:${sentinel}`;
    document.body.append(host);
    const out: Record<string, string> = {};
    for (const name of names) {
      const probe = document.createElement("div");
      probe.style.setProperty("color", `var(${name})`);
      host.append(probe);
      const v = getComputedStyle(probe).color;
      out[name] = v && v !== sentinel ? v : "";
      probe.remove();
    }
    host.remove();
    return out;
  }, names);
}

/**
 * Waits until the page has applied `scheme`: the app follows the system's appearance through
 * the root's data-theme (theme-switch, ADR 0027), set on the media query's change event; before
 * the app is loaded, only the media query.
 */
async function useScheme(page: Page, scheme: Scheme): Promise<void> {
  await page.emulateMedia({ colorScheme: scheme });
  await expect
    .poll(() =>
      page.evaluate(
        () =>
          document.documentElement.dataset.theme ??
          (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light"),
      ),
    )
    .toBe(scheme);
}

/** Parses "rgb(r, g, b)" / "rgba(r, g, b, a)" into [r, g, b, a]. */
function rgba(css: string): [number, number, number, number] {
  const n = css.match(/[\d.]+/g)?.map(Number) ?? [];
  if (n.length < 3) throw new Error(`not a color: ${css}`);
  return [n[0], n[1], n[2], n.length > 3 ? n[3] : 1];
}

/** `top` (possibly translucent) painted over the opaque `under`. */
function over(top: string, under: string): [number, number, number] {
  const [r, g, b, a] = rgba(top);
  const [ur, ug, ub] = rgba(under);
  return [r * a + ur * (1 - a), g * a + ug * (1 - a), b * a + ub * (1 - a)];
}

/** The WCAG contrast ratio between two opaque colors. */
function contrast(x: [number, number, number], y: [number, number, number]): number {
  const lum = ([r, g, b]: [number, number, number]) => {
    const c = [r, g, b].map((v) => {
      const s = v / 255;
      return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2];
  };
  const [hi, lo] = [lum(x), lum(y)].sort((a, b) => b - a);
  return (hi + 0.05) / (lo + 0.05);
}

/**
 * Asserts the open popover hangs from `r`: right below it or right above it (flipped), not from
 * another row.
 */
async function expectAnchoredTo(page: Page, r: Locator): Promise<void> {
  await settled(page);
  await expect
    .poll(async () => {
      const d = await page.getByRole("dialog").boundingBox();
      const a = await r.boundingBox();
      if (!d || !a) return false;
      const below = d.y - (a.y + a.height);
      const above = a.y - (d.y + d.height);
      const horizontal = d.x < a.x + a.width && d.x + d.width > a.x;
      return horizontal && ((below >= 0 && below <= 12) || (above >= 0 && above <= 12));
    }, "the popover hangs from the row")
    .toBe(true);
}

/** What the open popover shows: the checked kind, the filter, and the candidates. */
async function contents(page: Page) {
  const p = popover(page);
  await expect(p.candidates.first()).toBeVisible();
  return {
    blockedBy: await p.blockedBy.isChecked(),
    dependsOn: await p.dependsOn.isChecked(),
    filter: await p.filter.inputValue(),
    filterFocused: await p.filter.evaluate((e) => e === document.activeElement),
    candidates: await p.candidates.allTextContents(),
  };
}

/** Counts the requests the UI sends that change a task. */
function writes(page: Page): () => number {
  const rpcs = [
    "UpdateTask",
    "SetPriority",
    "MoveTask",
    "CompleteTask",
    "UncompleteTask",
    "StartTask",
    "StopTask",
    "DeleteTask",
    "LinkTasks",
    "UnlinkTasks",
  ];
  let n = 0;
  page.on("request", (r) => {
    if (rpcs.some((m) => r.url().endsWith(`/${m}`))) n++;
  });
  return () => n;
}

/** Sets a task's priority through the API under the seed client. */
async function seedPriority(
  page: Page,
  id: string,
  priority: "PRIORITY_LOW" | "PRIORITY_MEDIUM" | "PRIORITY_HIGH",
): Promise<void> {
  await rpc(page, "SetPriority", { clientId: SEED, taskId: id, priority });
}

/** Completes a task through the API under the seed client. */
async function seedComplete(page: Page, id: string): Promise<void> {
  await rpc(page, "CompleteTask", { clientId: SEED, taskId: id });
}

// ---------------------------------------------------------------------------------------------
// Glyph colors and states (day list)

// AC-1: A blocked by unfinished B shows the Blocked glyph in --link-blocked, apart from the
// high-priority dot's color, in light and in dark.
test("AC-1: the blocked glyph is drawn in the blocked token's color", async ({ page }) => {
  const b = await seedTask(page, "Order the parts");
  const a = await seedTask(page, "Assemble the desk");
  const hot = await seedTask(page, "Pay the rent");
  await seedLink(page, a, b, "LINK_KIND_BLOCKED_BY");
  await seedPriority(page, hot, "PRIORITY_HIGH");

  for (const scheme of SCHEMES) {
    await useScheme(page, scheme);
    await open(page);
    const glyph = blockedGlyph(row(page, "Assemble the desk"));
    await expect(glyph).toBeVisible();
    const { "--link-blocked": blocked } = await tokens(page, ["--link-blocked"]);
    expect(blocked, `--link-blocked is defined in ${scheme}`).not.toBe("");
    await expect.poll(() => colorOf(glyph), `blocked glyph color in ${scheme}`).toBe(blocked);
    const high = await dot(row(page, "Pay the rent"))
      .locator("circle")
      .evaluate((c) => getComputedStyle(c).fill);
    expect(blocked, `blocked vs high-priority dot in ${scheme}`).not.toBe(high);
  }
});

// AC-2: A that depends on B, A that blocks B, and A whose only blocker is finished each show the
// Linked glyph in --link-linked, which is neither the blocked, a priority nor the accent color.
test("AC-2: the linked glyph is drawn in the linked token's color", async ({ page }) => {
  const b1 = await seedTask(page, "Book the venue");
  const a1 = await seedTask(page, "Send invitations");
  await seedLink(page, a1, b1, "LINK_KIND_DEPENDS_ON"); // A depends on B
  const a2 = await seedTask(page, "Buy the paint");
  const b2 = await seedTask(page, "Paint the wall");
  await seedLink(page, b2, a2, "LINK_KIND_BLOCKED_BY"); // A blocks B
  const b3 = await seedTask(page, "Get the keys");
  const a3 = await seedTask(page, "Open the office");
  await seedLink(page, a3, b3, "LINK_KIND_BLOCKED_BY");
  await seedComplete(page, b3); // A's only blocker is finished
  const linked = ["Send invitations", "Buy the paint", "Open the office"];

  for (const scheme of SCHEMES) {
    await useScheme(page, scheme);
    await open(page);
    const t = await tokens(page, [
      "--link-linked",
      "--link-blocked",
      "--priority-low",
      "--priority-med",
      "--priority-high",
      "--accent",
    ]);
    expect(t["--link-linked"], `--link-linked is defined in ${scheme}`).not.toBe("");
    for (const other of [
      "--link-blocked",
      "--priority-low",
      "--priority-med",
      "--priority-high",
      "--accent",
    ]) {
      expect(t["--link-linked"], `linked vs ${other} in ${scheme}`).not.toBe(t[other]);
    }
    for (const title of linked) {
      const r = row(page, title);
      await expect(linkedGlyph(r), `${title} is Linked`).toBeVisible();
      await expect(blockedGlyph(r)).toHaveCount(0);
      await expect
        .poll(() => colorOf(linkedGlyph(r)), `${title} glyph color in ${scheme}`)
        .toBe(t["--link-linked"]);
    }
  }
});

// AC-3: A blocked by unfinished B that also depends on C shows exactly one link glyph: Blocked.
test("AC-3: a blocked task shows only the blocked glyph", async ({ page }) => {
  const b = await seedTask(page, "Draft the report");
  const c = await seedTask(page, "Gather the numbers");
  const a = await seedTask(page, "Send the report");
  await seedLink(page, a, b, "LINK_KIND_BLOCKED_BY");
  await seedLink(page, a, c, "LINK_KIND_DEPENDS_ON");
  await open(page);
  const r = row(page, "Send the report");

  await expect(linkGlyph(r)).toHaveCount(1);
  await expect(linkGlyph(r)).toHaveAccessibleName(/^Blocked/);
  await expect(glyphs(page, "Send the report").blocked).toHaveCount(1);
  await expect(glyphs(page, "Send the report").linked).toHaveCount(0);
});

// AC-4: the Blocked and Linked glyphs differ in shape and in accessible name, the blocked tooltip
// counts the unfinished blockers (a finished one isn't counted), both tooltips mention `l`, and
// the glyph buttons stay out of the Tab order.
test("AC-4: blocked and linked glyphs differ by shape and name, not only color", async ({
  page,
}) => {
  const b1 = await seedTask(page, "Pick the colors");
  const b2 = await seedTask(page, "Buy the brushes");
  const b3 = await seedTask(page, "Clear the room");
  const a = await seedTask(page, "Paint the hall");
  for (const b of [b1, b2, b3]) await seedLink(page, a, b, "LINK_KIND_BLOCKED_BY");
  await seedComplete(page, b3);
  const c = await seedTask(page, "Plan the trip");
  const d = await seedTask(page, "Book the hotel");
  await seedLink(page, d, c, "LINK_KIND_DEPENDS_ON");
  await open(page);

  const blocked = blockedGlyph(row(page, "Paint the hall"));
  const linked = linkedGlyph(row(page, "Book the hotel"));
  await expect(blocked).toBeVisible();
  await expect(linked).toBeVisible();
  await expect(blocked).toHaveAccessibleName(/^Blocked/);
  await expect(linked).toHaveAccessibleName(/^Linked/);
  await expect(blocked).toHaveAttribute("title", /Blocked by 2 tasks/);
  for (const g of [blocked, linked]) {
    await expect(g).toHaveAttribute("title", /\bl\b/);
    await expect(g).toHaveAttribute("tabindex", "-1");
  }
  const shape = (g: Locator) => g.locator("svg").evaluate((s) => s.innerHTML);
  expect(await shape(blocked)).not.toBe(await shape(linked));
});

// AC-5: a done task's link glyph is dimmed like that row's priority dot; an open task's isn't.
test("AC-5: a done row dims its link glyph like its priority dot", async ({ page }) => {
  const b = await seedTask(page, "Find a plumber");
  const a = await seedTask(page, "Fix the sink");
  const c = await seedTask(page, "Call the landlord");
  await seedLink(page, a, b, "LINK_KIND_DEPENDS_ON");
  await seedLink(page, c, b, "LINK_KIND_DEPENDS_ON");
  await seedPriority(page, a, "PRIORITY_HIGH");
  await seedPriority(page, c, "PRIORITY_HIGH");
  await seedComplete(page, a);
  await open(page);
  await page.keyboard.press("h"); // show the tasks completed today
  await away(page);

  const done = row(page, "Fix the sink");
  await expect(done.getByRole("checkbox", { name: "Done" })).toBeChecked();
  const doneGlyph = linkedGlyph(done).locator("svg");
  const doneDot = dot(done).locator("circle");
  const dotOpacity = await drawnOpacity(doneDot);
  expect(dotOpacity, "the done row's dot is dimmed").toBeLessThan(1);
  await expect.poll(() => drawnOpacity(doneGlyph)).toBeCloseTo(dotOpacity, 2);

  const openGlyph = linkedGlyph(row(page, "Call the landlord")).locator("svg");
  await expect.poll(() => drawnOpacity(openGlyph)).toBe(1);
});

// AC-17: --link-blocked and --link-linked are defined in light and in dark, and each has at least
// 3:1 contrast over the window, row, selected-row and hovered-row backgrounds.
test("AC-17: the link tokens are defined in both themes with readable contrast", async ({
  page,
}) => {
  for (const scheme of SCHEMES) {
    await useScheme(page, scheme);
    await open(page);
    const t = await tokens(page, [
      "--link-blocked",
      "--link-linked",
      "--bg",
      "--surface",
      "--surface-selected",
      "--surface-hover",
    ]);
    for (const name of Object.keys(t)) {
      expect(t[name], `${name} is defined in ${scheme}`).not.toBe("");
    }
    const bases = [t["--bg"], t["--surface"]];
    const backgrounds: [string, [number, number, number]][] = [];
    for (const base of bases) {
      backgrounds.push([base, over(base, base)]);
      backgrounds.push([`selected over ${base}`, over(t["--surface-selected"], base)]);
      backgrounds.push([`hover over ${base}`, over(t["--surface-hover"], base)]);
      backgrounds.push([
        `selected and hover over ${base}`,
        over(t["--surface-hover"], `rgb(${over(t["--surface-selected"], base).join(", ")})`),
      ]);
    }
    for (const fg of ["--link-blocked", "--link-linked"]) {
      const color = over(t[fg], t["--surface"]);
      for (const [label, bg] of backgrounds) {
        expect(contrast(color, bg), `${fg} over ${label} in ${scheme}`).toBeGreaterThanOrEqual(3);
      }
    }
  }
});

// ---------------------------------------------------------------------------------------------
// Click entry point (day list)

// AC-6: with no row selected, a click on A's link glyph selects A and opens the popover anchored
// to A, showing what `l` on A shows.
test("AC-6: a click on the link glyph selects the row and opens the popover", async ({ page }) => {
  const b = await seedTask(page, "Collect the keys");
  const a = await seedTask(page, "Move in");
  await seedTask(page, "Order a sofa");
  await seedLink(page, a, b, "LINK_KIND_DEPENDS_ON");
  await open(page);
  const p = popover(page);
  const r = row(page, "Move in");
  await expect(selectedRow(page)).toHaveCount(0);

  await linkGlyph(r).click();
  await expect(p.dialog).toBeVisible();
  await expect(selectedRow(page)).toHaveAccessibleName("Move in");
  await expectAnchoredTo(page, r);
  const byClick = await contents(page);

  await page.keyboard.press("Escape");
  await expect(p.dialog).toHaveCount(0);
  await expect(selectedRow(page)).toHaveAccessibleName("Move in");
  await page.keyboard.press("l");
  await expect(p.dialog).toBeVisible();
  await expectAnchoredTo(page, r);
  expect(await contents(page)).toEqual(byClick);
});

// AC-6 (edge case): a click on a glyph while another row's title is edited ends that edit like
// any row click, then opens the popover on the clicked row.
test("AC-6: a glyph click during another row's title edit ends the edit and opens", async ({
  page,
}) => {
  const b = await seedTask(page, "Collect the keys");
  const a = await seedTask(page, "Move in");
  await seedLink(page, a, b, "LINK_KIND_DEPENDS_ON");
  await open(page);
  const p = popover(page);

  await selectTitled(page, "Collect the keys");
  await page.keyboard.press("Enter");
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await page.keyboard.press("End");
  await page.keyboard.type(" today");

  const r = row(page, "Move in");
  await linkGlyph(r).click();
  await expect(title).toHaveCount(0);
  await expect(row(page, "Collect the keys today")).toHaveCount(1);
  await expect(p.dialog).toBeVisible();
  await expect(selectedRow(page)).toHaveAccessibleName("Move in");
  await expectAnchoredTo(page, r);
});

// AC-6 (edge case): a click on the link glyph of the row being edited, its title cleared: the
// commit deletes the task and the selection moves to the next row; the click then finds no task
// (TaskList's unknown-ID guard), so no popover opens and nothing throws (the noErrors fixture
// fails the test on any page error).
test("AC-6: a glyph click on a row whose title was cleared deletes it and opens nothing", async ({
  page,
}) => {
  const b = await seedTask(page, "Collect the keys");
  const a = await seedTask(page, "Move in");
  await seedTask(page, "Unpack");
  await seedLink(page, a, b, "LINK_KIND_DEPENDS_ON");
  await open(page);
  const p = popover(page);
  const rows = listRows(page);

  await selectTitled(page, "Move in");
  await page.keyboard.press("Enter");
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toBeFocused();
  await title.fill("");

  // The edited row's title is the field's value, so the row is found by its place.
  await linkGlyph(rows.nth(1)).click();
  await expect(rows).toHaveText(["Collect the keys", "Unpack"]);
  await expect(selectedRow(page)).toHaveAccessibleName("Unpack");
  await expect(p.dialog).toHaveCount(0);
});

// AC-7: a row with no links shows no glyph at rest; hovered or selected it shows a faint (not
// colored) one, and clicking it opens the popover on that row.
test("AC-7: an unlinked row shows a faint link glyph only when hovered or selected", async ({
  page,
}) => {
  await seedTask(page, "Water the plants");
  await seedTask(page, "Feed the cat");
  await open(page);
  const p = popover(page);
  const r = row(page, "Feed the cat");
  await away(page);
  await expect(selectedRow(page)).toHaveCount(0);

  await expect.poll(() => glyphShown(r), "at rest").toBe(false);

  await r.hover();
  await expect.poll(() => glyphShown(r), "hovered").toBe(true);
  const t = await tokens(page, ["--link-blocked", "--link-linked"]);
  const faint = await colorOf(quietGlyph(r));
  expect(faint).not.toBe(t["--link-blocked"]);
  expect(faint).not.toBe(t["--link-linked"]);

  await away(page);
  await expect.poll(() => glyphShown(r), "no longer hovered").toBe(false);

  await selectTitled(page, "Feed the cat");
  await away(page);
  await expect.poll(() => glyphShown(r), "selected").toBe(true);
  await expect.poll(() => glyphShown(row(page, "Water the plants")), "other row").toBe(false);

  await quietGlyph(r).click();
  await expect(p.dialog).toBeVisible();
  await expect(selectedRow(page)).toHaveAccessibleName("Feed the cat");
  await expectAnchoredTo(page, r);
});

// AC-8: link by mouse alone: click A's glyph, pick "Blocked by", click unfinished B: A shows the
// Blocked glyph without a reload, and one undo removes the link.
test("AC-8: links by mouse end to end and one undo removes the link", async ({ page }) => {
  await seedTask(page, "Get the permit");
  await seedTask(page, "Build the shed");
  await open(page);
  const p = popover(page);
  const r = row(page, "Build the shed");
  await expect(linkGlyph(r)).toHaveAccessibleName("Link task");

  await r.hover();
  await quietGlyph(r).click();
  await expect(p.dialog).toBeVisible();
  await p.blockedBy.click();
  await expect(p.blockedBy).toBeChecked();
  await p.candidate("Get the permit").click();

  await expect(blockedGlyph(r)).toBeVisible();
  await expect(glyphs(page, "Build the shed").blocked).toHaveCount(1);
  await expect(linkedGlyph(row(page, "Get the permit"))).toBeVisible();

  await page.keyboard.press("Escape");
  await expect(p.dialog).toHaveCount(0);
  await page.keyboard.press("Meta+z");
  await expect(blockedGlyph(r)).toHaveCount(0);
  await expect(linkedGlyph(row(page, "Get the permit"))).toHaveCount(0);

  await page.reload(); // the core has no link either
  await expect(row(page, "Build the shed")).toHaveCount(1);
  await expect(blockedGlyph(row(page, "Build the shed"))).toHaveCount(0);
  await expect(linkedGlyph(row(page, "Build the shed"))).toHaveCount(0);
});

// AC-9: a click on the glyph of the row whose popover is open closes it for good; a click on
// another row's glyph then opens it there, with that row selected.
test("AC-9: a second click on the glyph closes the popover", async ({ page }) => {
  const a = await seedTask(page, "Write the draft");
  const b = await seedTask(page, "Review the draft");
  await seedLink(page, b, a, "LINK_KIND_DEPENDS_ON");
  await open(page);
  const p = popover(page);
  const ra = row(page, "Write the draft");
  const rb = row(page, "Review the draft");

  await linkGlyph(ra).click();
  await expect(p.dialog).toBeVisible();
  await expectAnchoredTo(page, ra);

  await linkGlyph(ra).click();
  await expect(p.dialog).toHaveCount(0);
  await page.clock.runFor(1000);
  await expect(p.dialog).toHaveCount(0); // stays closed
  await expect(selectedRow(page)).toHaveAccessibleName("Write the draft");

  await linkGlyph(rb).click();
  await expect(p.dialog).toBeVisible();
  await expect(selectedRow(page)).toHaveAccessibleName("Review the draft");
  await expectAnchoredTo(page, rb);

  // From one open row straight to another: the popover moves.
  await linkGlyph(ra).click();
  await expect(p.dialog).toHaveCount(1);
  await expect(selectedRow(page)).toHaveAccessibleName("Write the draft");
  await expectAnchoredTo(page, ra);
});

// AC-10: a click on a collapsed row's link glyph doesn't expand it, doesn't edit its title and
// changes none of its status, priority or title.
test("AC-10: a click on the link glyph changes nothing on the row", async ({ page }) => {
  const b = await seedTask(page, "Find the receipt");
  const a = await seedNotes(page, "Return the lamp", "Store on Main St");
  await seedLink(page, a, b, "LINK_KIND_BLOCKED_BY");
  const sent = writes(page);
  await open(page);
  const r = row(page, "Return the lamp");
  await expect(disclosure(r)).toHaveAttribute("aria-expanded", "false");

  await linkGlyph(r).click();
  await expect(popover(page).dialog).toBeVisible();
  await expect(disclosure(r)).toHaveAttribute("aria-expanded", "false");
  await expect(renderedNotes(page)).toHaveCount(0);
  await expect(r.getByRole("group", { name: "Blocked by" })).toHaveCount(0);
  await expect(page.getByRole("textbox", { name: "Title" })).toHaveCount(0);
  await expect(r).toHaveAccessibleName("Return the lamp");
  await expect(r.getByRole("checkbox", { name: "Done" })).not.toBeChecked();
  await expect(dot(r)).toHaveAccessibleName("Priority: none");
  expect(sent()).toBe(0);

  await page.keyboard.press("Escape");
  await page.reload();
  const after = row(page, "Return the lamp");
  await expect(after).toHaveAccessibleName("Return the lamp");
  await expect(after.getByRole("checkbox", { name: "Done" })).not.toBeChecked();
  await expect(dot(after)).toHaveAccessibleName("Priority: none");
  await expect(blockedGlyph(after)).toBeVisible();
});

// ---------------------------------------------------------------------------------------------
// Calendar views

// AC-12: in the week view, `l` on the selected task opens the popover anchored to it; choosing B
// links them and the glyph updates in the cell.
test("AC-12: l links the selected task in the week view", async ({ page }) => {
  await seedTask(page, "Buy flour", TUE);
  await seedTask(page, "Bake bread", TUE);
  await open(page);
  const p = popover(page);
  await page.keyboard.press("w");
  await expect(cell(page, TUE)).toHaveClass(/\bselected\b/);
  await selectTitled(page, "Bake bread");
  const r = cellRow(page, TUE, "Bake bread");

  await page.keyboard.press("l");
  await expect(p.dialog).toBeVisible();
  await expect(p.filter).toBeFocused();
  await expectAnchoredTo(page, r);
  await page.keyboard.type("flour");
  await expect(p.candidate("Buy flour")).toBeVisible();
  await page.keyboard.press("Enter");
  await expect(blockedGlyph(r)).toBeVisible();

  await page.keyboard.press("Escape");
  await expect(p.dialog).toHaveCount(0);
  await expect(selectedRow(page)).toHaveAccessibleName("Bake bread");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
});

// AC-12: the same in the month view, on the selected compact row.
test("AC-12: l links the selected task in the month view", async ({ page }) => {
  await seedTask(page, "Buy flour", TUE);
  await seedTask(page, "Bake bread", TUE);
  await open(page);
  const p = popover(page);
  await page.keyboard.press("m");
  await expect(cell(page, TUE)).toHaveClass(/\bselected\b/);
  await selectTitled(page, "Bake bread");
  const r = cellRow(page, TUE, "Bake bread");

  await page.keyboard.press("l");
  await expect(p.dialog).toBeVisible();
  await expectAnchoredTo(page, r);
  await page.keyboard.type("flour");
  await expect(p.candidate("Buy flour")).toBeVisible();
  await page.keyboard.press("Enter");
  await expect(blockedGlyph(r)).toBeVisible();

  await page.keyboard.press("Escape");
  await expect(p.dialog).toHaveCount(0);
  await expect(selectedRow(page)).toHaveAccessibleName("Bake bread");
});

// AC-12: a task carried over from Monday is linked from its row in today's week cell, and the
// popover hangs from that row.
test("AC-12: l links a carried-over task from today's week cell", async ({ page }) => {
  await seedTask(page, "Renew the passport", MON); // unfinished: carried into today
  await seedTask(page, "Book the flights", TUE);
  await open(page);
  const p = popover(page);
  await page.keyboard.press("w");
  await expect(cell(page, TUE)).toHaveClass(/\bselected\b/);
  const r = cellRow(page, TUE, "Renew the passport");
  await expect(r).toHaveCount(1);
  await selectTitled(page, "Renew the passport");
  await expect(cell(page, TUE).getByRole("option", { selected: true })).toHaveCount(1);

  await page.keyboard.press("l");
  await expect(p.dialog).toBeVisible();
  await expectAnchoredTo(page, r);
  await page.keyboard.type("flights");
  await page.keyboard.press("Tab"); // Depends on
  await expect(p.dependsOn).toBeChecked();
  await page.keyboard.press("Enter");
  await expect(linkedGlyph(r)).toBeVisible();
  await expect(linkedGlyph(cellRow(page, TUE, "Book the flights"))).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(p.dialog).toHaveCount(0);
});

// AC-12 (edge case): Shift+L still switches the calendar to the list view; it doesn't link.
test("AC-12: Shift+L still switches to the list view", async ({ page }) => {
  await seedTask(page, "Bake bread", TUE);
  await open(page);
  await page.keyboard.press("w");
  await expect(selectedRow(page)).toHaveAccessibleName("Bake bread");

  await page.keyboard.press("Shift+L");
  await expect(tab(page, "List view")).toHaveAttribute("aria-selected", "true");
  await expect(popover(page).dialog).toHaveCount(0);
});

// AC-13: in the week view, a click on linked task A's glyph selects A and opens the popover on it.
test("AC-13: a click on the link glyph in a week cell opens the popover", async ({ page }) => {
  const b = await seedTask(page, "Call the bank", TUE);
  const a = await seedTask(page, "Sign the loan", TUE);
  await seedLink(page, a, b, "LINK_KIND_BLOCKED_BY");
  await open(page);
  const p = popover(page);
  await page.keyboard.press("w");
  await expect(cell(page, TUE)).toHaveClass(/\bselected\b/);
  const r = cellRow(page, TUE, "Sign the loan");
  await selectTitled(page, "Call the bank");

  await blockedGlyph(r).click();
  await expect(p.dialog).toBeVisible();
  await expect(selectedRow(page)).toHaveAccessibleName("Sign the loan");
  await expectAnchoredTo(page, r);
  await expect(p.candidate("Call the bank")).toBeVisible();

  await blockedGlyph(r).click(); // and closes it again, as in the list
  await expect(p.dialog).toHaveCount(0);
});

// AC-14: in the month view an unselected compact row shows no link glyph, hovered or not; once
// selected its glyph shows and a click on it opens the popover.
test("AC-14: compact month rows show the link glyph only when selected", async ({ page }) => {
  await seedTask(page, "Pack the bags", TUE);
  const b = await seedTask(page, "Print the tickets", TUE);
  const a = await seedTask(page, "Catch the train", TUE);
  await seedLink(page, a, b, "LINK_KIND_DEPENDS_ON");
  await open(page);
  const p = popover(page);
  await page.keyboard.press("m");
  await expect(cell(page, TUE)).toHaveClass(/\bselected\b/);
  await selectTitled(page, "Pack the bags");
  const r = cellRow(page, TUE, "Catch the train");
  await away(page);

  await expect.poll(() => glyphShown(r), "unselected, at rest").toBe(false);
  await r.hover();
  await expect.poll(() => glyphShown(r), "unselected, hovered").toBe(false);
  await away(page);

  await selectTitled(page, "Catch the train");
  await expect.poll(() => glyphShown(r), "selected").toBe(true);
  await linkedGlyph(r).click();
  await expect(p.dialog).toBeVisible();
  await expect(selectedRow(page)).toHaveAccessibleName("Catch the train");
  await expectAnchoredTo(page, r);
});

// AC-15: the calendar's popover closes when its task goes away (deleted by another client).
test("AC-15: the calendar popover closes when its task goes away", async ({ page }) => {
  await seedTask(page, "Water the plants", TUE);
  const a = await seedTask(page, "Feed the cat", TUE);
  await open(page);
  const p = popover(page);
  await page.keyboard.press("w");
  await selectTitled(page, "Feed the cat");
  await page.keyboard.press("l");
  await expect(p.dialog).toBeVisible();

  await rpc(page, "DeleteTask", { clientId: SEED, taskId: a });
  await expect(cellRow(page, TUE, "Feed the cat")).toHaveCount(0);
  await expect(p.dialog).toHaveCount(0);
});

// AC-15: the calendar's popover closes when the period changes (a swipe to the next week).
test("AC-15: the calendar popover closes when the period changes", async ({ page }) => {
  await seedTask(page, "Feed the cat", TUE);
  await open(page);
  const p = popover(page);
  await page.keyboard.press("w");
  await expect(header(page)).toContainText("Nov 30 – Dec 6, 2026");
  await selectTitled(page, "Feed the cat");
  await page.keyboard.press("l");
  await expect(p.dialog).toBeVisible();

  await swipeOnce(page, 1, { on: cell(page, SUN) });
  await swipeIdle(page);
  await expect(header(page)).toContainText("Dec 7 – 13, 2026");
  await expect(p.dialog).toHaveCount(0);
});

// AC-16: the week and month views' shortcuts list `l` → link (in the shortcuts panel since
// shortcut-help).
test("AC-16: the calendar shortcuts list l for link", async ({ page }) => {
  await open(page);
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  expect(await shortcuts(page)).toContain("l link");
  await page.keyboard.press("m");
  await expect(tab(page, "Month view")).toHaveAttribute("aria-selected", "true");
  expect(await shortcuts(page)).toContain("l link");
});
