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

// AC-1..AC-19 of markdown-notes: an expanded row's notes rendered as Markdown, edited as raw text
// in place, with links handed to the system's default handler, task-list checkboxes that toggle,
// and nothing unsafe or remote. AC-20's frame budgets are in markdown-notes-perf.spec.ts.
//
// Accessible names these specs rely on (the UI slices implement them):
// - the rendered notes are the group "Notes"; the editing field stays the textbox "Notes" with
//   the "Notes" placeholder; the row's disclosure is the button "Notes" (aria-expanded);
// - a task-list item's checkbox is the checkbox "Done", inside the item's list item;
// - an allowed link is a link (an `a` with an href); a denied one is plain text, with no `a`.
//
// Opening a link is observed at the Wails runtime's HTTP transport: the UI posts
// `{object: 9 (Browser), method: 0 (OpenURL), args: {url}}` to /wails/runtime, which the specs
// intercept and answer, so nothing leaves the test.
import type { Locator, Page } from "@playwright/test";
import { cell, cellRow, hints, listRows, open, tab, TUE } from "./calendar";
import { expect, pbDate, rpc, SEED, seedTask, test } from "./fixtures";

/** Sets a task's notes through the API under the seed client (no UI undo history). */
async function setNotes(page: Page, id: string, notes: string): Promise<void> {
  await rpc(page, "UpdateTask", { clientId: SEED, task: { id, notes }, updateMask: "notes" });
}

/** Adds a task on `day` (today by default) with `notes`, through the API, and returns its ID. */
async function seedNotes(page: Page, title: string, notes: string, day = TUE): Promise<string> {
  const id = await seedTask(page, title, day);
  if (notes !== "") await setNotes(page, id, notes);
  return id;
}

/** The notes of task `id` (on `day`) as the core stores them. */
async function storedNotes(page: Page, id: string, day = TUE): Promise<string> {
  const res = await rpc<{ tasks?: { id: string; notes?: string }[] }>(page, "GetSnapshot", {
    from: pbDate(day),
    to: pbDate(day),
  });
  const task = res.tasks?.find((t) => t.id === id);
  if (!task) throw new Error(`task ${id} not in the snapshot of ${day}`);
  return task.notes ?? "";
}

/** The rendered notes of the expanded row (inside `scope`, the page by default). */
function rendered(scope: Page | Locator): Locator {
  return scope.getByRole("group", { name: "Notes", exact: true });
}

/** The raw-text notes field of the expanded row (inside `scope`, the page by default). */
function field(scope: Page | Locator): Locator {
  return scope.getByRole("textbox", { name: "Notes", exact: true });
}

/** The notes disclosure of `row`. */
function disclosure(row: Locator): Locator {
  return row.getByRole("button", { name: "Notes", exact: true });
}

/** Opens the list, selects its first row and expands it with Shift+Enter. */
async function openExpanded(page: Page): Promise<void> {
  await open(page);
  await page.keyboard.press("j");
  await page.keyboard.press("Shift+Enter");
}

/** Puts the caret at the end of the notes field. */
async function caretToEnd(f: Locator): Promise<void> {
  await f.evaluate((el) => {
    const t = el as HTMLTextAreaElement;
    t.setSelectionRange(t.value.length, t.value.length);
  });
}

/** Leaves the focused field with a click on the key hints (static text, outside any row). */
async function clickElsewhere(page: Page): Promise<void> {
  await hints(page).click();
}

/**
 * Intercepts the runtime's Browser.OpenURL calls and returns the URLs handed over, in order.
 * Each call is answered with `status` (200: opened). Other runtime calls go on as usual.
 */
async function handedOff(page: Page, status = 200): Promise<string[]> {
  const urls: string[] = [];
  await page.route("**/wails/runtime", async (route) => {
    let body: { object?: number; method?: number; args?: { url?: string } } | null = null;
    try {
      body = route.request().postDataJSON();
    } catch {
      body = null;
    }
    if (body?.object === 9 && body.method === 0) {
      urls.push(body.args?.url ?? "");
      if (status === 200) await route.fulfill({ status: 200, body: "" });
      else {
        await route.fulfill({
          status,
          contentType: "application/json",
          body: JSON.stringify({ kind: "RuntimeError", message: "no application for the URL" }),
        });
      }
      return;
    }
    await route.fallback();
  });
  return urls;
}

// AC-1: Shift+Enter shows the notes rendered (heading, bold, emphasis, a two-item list), with no
// raw markers and no editing field, and the rendered notes have keyboard focus.
test("AC-1: notes are rendered on expand with Shift+Enter and focused", async ({ page }) => {
  await seedNotes(page, "Plan the week", "# Plan\n\nSome **bold** and *em* text\n\n- one\n- two");
  await openExpanded(page);

  const notes = rendered(page);
  await expect(notes).toBeVisible();
  await expect(notes).toBeFocused();
  await expect(field(page)).toHaveCount(0);
  await expect(notes.getByRole("heading", { name: "Plan", exact: true })).toBeVisible();
  await expect(notes.locator("strong")).toHaveText("bold");
  await expect(notes.locator("em")).toHaveText("em");
  const list = notes.getByRole("list");
  await expect(list).toHaveCount(1);
  await expect(list.getByRole("listitem")).toHaveText(["one", "two"]);
  const text = await notes.innerText();
  expect(text).not.toContain("#");
  expect(text).not.toContain("**");
  expect(text).not.toMatch(/(^|\n)\s*- /);
});

// AC-1: a click on the disclosure expands the row with its notes rendered too.
test("AC-1: notes are rendered on expand with the disclosure", async ({ page }) => {
  await seedNotes(page, "Plan the week", "Some **bold** text");
  await open(page);
  const row = listRows(page).filter({ hasText: "Plan the week" });

  await disclosure(row).click();
  await expect(disclosure(row)).toHaveAttribute("aria-expanded", "true");
  await expect(rendered(row).locator("strong")).toHaveText("bold");
  await expect(field(page)).toHaveCount(0);
});

// AC-20: a collapsed row with notes renders nothing of them.
test("AC-20: collapsed rows render no notes", async ({ page }) => {
  await seedNotes(page, "First", "# Secret heading\n\n- hidden item");
  await seedNotes(page, "Second", "Some **hidden bold**");
  await open(page);
  await expect(listRows(page)).toHaveText(["First", "Second"]);

  await expect(rendered(page)).toHaveCount(0);
  await expect(page.getByText("Secret heading")).toHaveCount(0);
  await expect(page.getByText("hidden bold")).toHaveCount(0);
  await expect(listRows(page).locator("strong, h1, ul ul")).toHaveCount(0);
});

// AC-2: each supported construct renders as its element.
test("AC-2: lists, blockquote, code, rule, table, strikethrough, tasks and links render", async ({
  page,
}) => {
  const notes = [
    "1. first",
    "   - nested bullet",
    "2. second",
    "",
    "- bullet",
    "  1. nested number",
    "",
    "> quoted words",
    "",
    "Use `inline code` here.",
    "",
    "```js",
    "const fenced = 1;",
    "```",
    "",
    "---",
    "",
    "| Name | Qty |",
    "| ---- | --- |",
    "| milk | 2   |",
    "",
    "~~struck words~~",
    "",
    "- [ ] open item",
    "- [x] done item",
    "",
    "See https://example.com/page for more.",
  ].join("\n");
  await seedNotes(page, "Everything", notes);
  await openExpanded(page);

  const view = rendered(page);
  await expect(view).toBeVisible();
  await expect(view.locator("ol")).toHaveCount(2);
  await expect(view.locator("ol > li ul > li")).toHaveText("nested bullet");
  await expect(view.locator("ul > li ol > li")).toHaveText("nested number");
  await expect(view.locator("blockquote")).toHaveText("quoted words");
  await expect(view.locator(":not(pre) > code")).toHaveText("inline code");
  await expect(view.locator("pre > code")).toHaveText("const fenced = 1;");
  await expect(view.locator("hr")).toHaveCount(1);
  await expect(view.locator("table th")).toHaveText(["Name", "Qty"]);
  await expect(view.locator("table td")).toHaveText(["milk", "2"]);
  await expect(view.locator("s, del")).toHaveText("struck words");
  const checks = view.getByRole("checkbox", { name: "Done" });
  await expect(checks).toHaveCount(2);
  await expect(checks.nth(0)).not.toBeChecked();
  await expect(checks.nth(1)).toBeChecked();
  await expect(view.getByRole("listitem").filter({ hasText: "open item" })).toBeVisible();
  await expect(view.getByRole("link", { name: "https://example.com/page" })).toHaveAttribute(
    "href",
    "https://example.com/page",
  );
  const text = await view.innerText();
  for (const raw of ["```", "~~", "[ ]", "[x]", "| ---- |", "> quoted"]) {
    expect(text, `raw marker ${raw}`).not.toContain(raw);
  }
});

// AC-2 (edge): entities and backslash escapes render per CommonMark.
test("AC-2: entities and backslash escapes render per CommonMark", async ({ page }) => {
  await seedNotes(page, "Escapes", "&copy; 2026 and \\*not emphasis\\*");
  await openExpanded(page);

  const view = rendered(page);
  await expect(view).toHaveText("© 2026 and *not emphasis*");
  await expect(view.locator("em")).toHaveCount(0);
});

// AC-3: a click on the rendered text (not a link or a checkbox) edits the exact stored Markdown.
test("AC-3: a click on the rendered text edits the raw notes in place", async ({ page }) => {
  const notes = "Call **Ann** about the trip\n\n- [ ] book [hotel](https://example.com/h)";
  await seedNotes(page, "Trip", notes);
  await openExpanded(page);
  const row = listRows(page).filter({ hasText: "Trip" });
  await expect(rendered(row)).toBeVisible();

  await rendered(row).getByText("about the trip").click();
  await expect(rendered(page)).toHaveCount(0);
  await expect(field(row)).toBeVisible();
  await expect(field(row)).toHaveValue(notes);
  await expect(field(row)).toBeFocused();
});

// AC-3: a click on a link or a task-list checkbox does not enter editing.
test("AC-3: clicks on a link or a checkbox don't edit", async ({ page }) => {
  await handedOff(page);
  await seedNotes(page, "Trip", "Read [the guide](https://example.com/g)\n\n- [ ] pack");
  await openExpanded(page);
  const view = rendered(page);

  await view.getByRole("link", { name: "the guide" }).click();
  await expect(view).toBeVisible();
  await expect(field(page)).toHaveCount(0);

  await view.getByRole("checkbox", { name: "Done" }).click();
  await expect(view).toBeVisible();
  await expect(field(page)).toHaveCount(0);
});

// AC-4: Enter on the focused rendered notes edits the stored Markdown, focused.
test("AC-4: Enter on the rendered notes edits the raw notes", async ({ page }) => {
  const notes = "# Plan\n\n- one\n- two";
  await seedNotes(page, "Plan", notes);
  await openExpanded(page);
  await expect(rendered(page)).toBeFocused();

  await page.keyboard.press("Enter");
  await expect(rendered(page)).toHaveCount(0);
  await expect(field(page)).toHaveValue(notes);
  await expect(field(page)).toBeFocused();
  // Enter edited the notes and did nothing else: the title isn't being edited.
  await expect(page.getByRole("textbox", { name: "Title" })).toHaveCount(0);
});

// AC-5: leaving the field saves the change and renders the notes again.
test("AC-5: leaving the field saves and renders the notes", async ({ page }) => {
  const id = await seedNotes(page, "List", "- one\n- two");
  await openExpanded(page);
  await page.keyboard.press("Enter");
  const f = field(page);
  await expect(f).toBeFocused();

  await caretToEnd(f);
  for (let i = 0; i < 3; i++) await page.keyboard.press("Backspace");
  await page.keyboard.type("**two**");
  await expect(f).toHaveValue("- one\n- **two**");

  await clickElsewhere(page);
  await expect(field(page)).toHaveCount(0);
  const view = rendered(page);
  await expect(view).toBeVisible();
  await expect(view.locator("strong")).toHaveText("two");
  await expect(view.getByRole("listitem")).toHaveText(["one", "two"]);
  await expect.poll(() => storedNotes(page, id)).toBe("- one\n- **two**");
});

// AC-6: Esc while editing saves, renders, keeps the row expanded with the rendered notes
// focused; a second Esc collapses the row.
test("AC-6: Esc while editing renders the notes, a second Esc collapses", async ({ page }) => {
  const id = await seedNotes(page, "List", "- one");
  await openExpanded(page);
  const row = listRows(page).filter({ hasText: "List" });
  await page.keyboard.press("Enter");
  await caretToEnd(field(page));
  await page.keyboard.type("\n- three");

  await page.keyboard.press("Escape");
  await expect(field(page)).toHaveCount(0);
  const view = rendered(row);
  await expect(view).toBeVisible();
  await expect(view).toBeFocused();
  await expect(view.getByRole("listitem")).toHaveText(["one", "three"]);
  await expect(disclosure(row)).toHaveAttribute("aria-expanded", "true");
  await expect.poll(() => storedNotes(page, id)).toBe("- one\n- three");

  await page.keyboard.press("Escape");
  await expect(rendered(page)).toHaveCount(0);
  await expect(field(page)).toHaveCount(0);
  await expect(disclosure(row)).toHaveAttribute("aria-expanded", "false");
  await expect(row).toBeFocused();
  await expect(listRows(page)).toHaveText(["List"]);
});

// AC-7: empty or whitespace-only notes open straight into the empty field with its placeholder,
// focused, and leaving it untouched keeps the field.
for (const [kind, notes] of [
  ["empty", ""],
  ["whitespace-only", "  \n\t\n "],
] as const) {
  test(`AC-7: ${kind} notes open the editing field directly`, async ({ page }) => {
    const id = await seedNotes(page, "Errand", notes);
    await openExpanded(page);

    const f = field(page);
    await expect(f).toBeVisible();
    await expect(f).toBeFocused();
    await expect(f).toHaveAttribute("placeholder", "Notes");
    await expect(f).toHaveValue(notes);
    await expect(rendered(page)).toHaveCount(0);

    await clickElsewhere(page);
    await expect(f).toBeVisible();
    await expect(f).not.toBeFocused();
    await expect(f).toHaveAttribute("placeholder", "Notes");
    await expect(rendered(page)).toHaveCount(0);
    expect((await storedNotes(page, id)).trim()).toBe("");
  });
}

// AC-8: a click on a link hands its URL to the default handler; the app window stays on the
// planner and the notes stay rendered. A Cmd+click and Enter on the focused link do the same.
test("AC-8: links open outside the app", async ({ page }) => {
  const urls = await handedOff(page);
  await seedNotes(page, "Read", "Go to [site](https://example.com/a) today");
  await openExpanded(page);
  const start = page.url();
  const view = rendered(page);
  const link = view.getByRole("link", { name: "site", exact: true });
  await expect(link).toHaveAttribute("href", "https://example.com/a");

  await link.click();
  await expect.poll(() => urls).toEqual(["https://example.com/a"]);
  expect(page.url()).toBe(start);
  expect(page.context().pages()).toHaveLength(1);
  await expect(view).toBeVisible();
  await expect(field(page)).toHaveCount(0);

  await link.click({ modifiers: ["Meta"] });
  await expect.poll(() => urls).toEqual(["https://example.com/a", "https://example.com/a"]);

  await link.focus();
  await page.keyboard.press("Enter");
  await expect
    .poll(() => urls)
    .toEqual(["https://example.com/a", "https://example.com/a", "https://example.com/a"]);

  expect(page.url()).toBe(start);
  expect(page.context().pages()).toHaveLength(1);
  await expect(view).toBeVisible();
  await expect(field(page)).toHaveCount(0);
  await expect(listRows(page)).toHaveCount(1);
  await expect(listRows(page)).toHaveAccessibleName("Read");
});

// AC-8 (edge): when the default handler can't open the URL, nothing happens in the app and no
// error is shown (the noErrors fixture also checks that the UI reported none).
test("AC-8: a URL the system can't open shows no error", async ({ page }) => {
  const urls = await handedOff(page, 500);
  await seedNotes(page, "Chat", "Ping [team](slack://open) now");
  await openExpanded(page);
  const start = page.url();

  await rendered(page).getByRole("link", { name: "team" }).click();
  await expect.poll(() => urls).toEqual(["slack://open"]);
  expect(page.url()).toBe(start);
  await expect(rendered(page)).toBeVisible();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByRole("alert")).toHaveCount(0);
});

// AC-9: mailto and app-scheme links are clickable and open like AC-8; javascript, vbscript,
// data, file, blob and relative targets render as plain text with no link element.
test("AC-9: allowed and denied link targets", async ({ page }) => {
  const urls = await handedOff(page);
  const notes = [
    "- [mail](mailto:a@example.com)",
    "- [slack](slack://open)",
    "- [js](javascript:alert(1))",
    "- [vb](vbscript:x)",
    "- [data](data:text/html,x)",
    "- [file](file:///etc/hosts)",
    "- [blob](blob:x)",
    "- [rel](./relative)",
    "- [https://example.com/looks-safe](javascript:alert(2))",
  ].join("\n");
  await seedNotes(page, "Links", notes);
  await openExpanded(page);
  const start = page.url();
  const view = rendered(page);
  await expect(view).toBeVisible();

  await expect(view.locator("a")).toHaveCount(2);
  await expect(view.getByRole("link")).toHaveCount(2);
  await expect(view.getByRole("link", { name: "mail" })).toHaveAttribute(
    "href",
    "mailto:a@example.com",
  );
  await expect(view.getByRole("link", { name: "slack" })).toHaveAttribute("href", "slack://open");
  for (const text of [
    "js",
    "vb",
    "data",
    "file",
    "blob",
    "rel",
    "https://example.com/looks-safe",
  ]) {
    const item = view.getByRole("listitem").filter({ hasText: new RegExp(`^${text}$`) });
    await expect(item, `denied link "${text}" keeps its text`).toHaveCount(1);
    await expect(item.locator("a"), `denied link "${text}" has no a`).toHaveCount(0);
  }

  await view.getByRole("link", { name: "mail" }).click();
  await view.getByRole("link", { name: "slack" }).click();
  await expect.poll(() => urls).toEqual(["mailto:a@example.com", "slack://open"]);
  expect(page.url()).toBe(start);
  await expect(view).toBeVisible();

  // Clicking a denied link's text hands nothing over and never navigates.
  await view.getByText("js", { exact: true }).click();
  expect(urls).toEqual(["mailto:a@example.com", "slack://open"]);
  expect(page.url()).toBe(start);
});

// AC-10: bare URLs, www. hosts and email addresses become links.
test("AC-10: autolinks", async ({ page }) => {
  await seedNotes(
    page,
    "Autolinks",
    "Site https://example.com here\n\nHost www.example.com here\n\nMail me@example.com here",
  );
  await openExpanded(page);
  const view = rendered(page);

  await expect(view.getByRole("link")).toHaveCount(3);
  await expect(view.getByRole("link", { name: "https://example.com" })).toHaveAttribute(
    "href",
    /^https:\/\/example\.com\/?$/,
  );
  await expect(view.getByRole("link", { name: "www.example.com" })).toHaveAttribute(
    "href",
    /^https:\/\/www\.example\.com\/?$/,
  );
  await expect(view.getByRole("link", { name: "me@example.com" })).toHaveAttribute(
    "href",
    "mailto:me@example.com",
  );
});

// AC-11: a click on a task-list checkbox flips that item in the stored notes at once, the notes
// stay rendered, and Cmd+Z restores it.
test("AC-11: a task-list checkbox toggles its line and undoes", async ({ page }) => {
  const id = await seedNotes(page, "Shopping", "- [ ] buy milk\n- [x] call Ann");
  await openExpanded(page);
  const view = rendered(page);
  const milk = view.getByRole("listitem").filter({ hasText: "buy milk" }).getByRole("checkbox");
  const ann = view.getByRole("listitem").filter({ hasText: "call Ann" }).getByRole("checkbox");
  await expect(milk).not.toBeChecked();
  await expect(ann).toBeChecked();

  await milk.click();
  await expect(milk).toBeChecked();
  await expect(ann).toBeChecked();
  await expect(view).toBeVisible();
  await expect(field(page)).toHaveCount(0);
  await expect.poll(() => storedNotes(page, id)).toBe("- [x] buy milk\n- [x] call Ann");

  await page.keyboard.press("Meta+z");
  await expect.poll(() => storedNotes(page, id)).toBe("- [ ] buy milk\n- [x] call Ann");
  await expect(milk).not.toBeChecked();
  await expect(ann).toBeChecked();
  await expect(rendered(page)).toBeVisible();
});

// AC-11 (edge): with several identical task lines, only the clicked one flips.
test("AC-11: only the clicked one of identical task lines flips", async ({ page }) => {
  const id = await seedNotes(page, "Twins", "- [ ] same\n- [ ] same\n- [ ] same");
  await openExpanded(page);
  const checks = rendered(page).getByRole("checkbox", { name: "Done" });
  await expect(checks).toHaveCount(3);

  await checks.nth(1).click();
  await expect(checks.nth(0)).not.toBeChecked();
  await expect(checks.nth(1)).toBeChecked();
  await expect(checks.nth(2)).not.toBeChecked();
  await expect.poll(() => storedNotes(page, id)).toBe("- [ ] same\n- [x] same\n- [ ] same");
});

// AC-11 + AC-16 (edge): a toggle after another client changed the notes applies to the notes as
// shown, and saves like any edit.
test("AC-11: a toggle applies to the notes as changed by another client", async ({ page }) => {
  const id = await seedNotes(page, "Chores", "- [ ] a\n- [ ] b");
  await openExpanded(page);
  const view = rendered(page);
  await expect(view.getByRole("checkbox", { name: "Done" })).toHaveCount(2);

  await setNotes(page, id, "- [ ] a\n- [ ] b\n- [ ] c");
  const c = view.getByRole("listitem").filter({ hasText: /^c$/ }).getByRole("checkbox");
  await expect(c).toBeVisible();
  await c.click();
  await expect(c).toBeChecked();
  await expect.poll(() => storedNotes(page, id)).toBe("- [ ] a\n- [ ] b\n- [x] c");
});

// AC-12: an image renders as its alt text (or URL) linked to the image URL; nothing is fetched.
test("AC-12: images render as links and never load", async ({ page }) => {
  const fetched: string[] = [];
  page.on("request", (r) => {
    if (r.url().startsWith("https://example.com/")) fetched.push(r.url());
  });
  await page.route("https://example.com/**", (route) => route.abort());
  await seedNotes(
    page,
    "Pictures",
    "![logo](https://example.com/logo.png)\n\n![](https://example.com/bare.png)",
  );
  await openExpanded(page);
  const view = rendered(page);

  await expect(view.getByRole("link", { name: "logo", exact: true })).toHaveAttribute(
    "href",
    "https://example.com/logo.png",
  );
  await expect(
    view.getByRole("link", { name: "https://example.com/bare.png", exact: true }),
  ).toHaveAttribute("href", "https://example.com/bare.png");
  await expect(view.locator("img, picture, svg image, object, embed")).toHaveCount(0);
  await expect(page.locator('img[src*="example.com"]')).toHaveCount(0);
  await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => r(null))));
  expect(fetched).toEqual([]);
});

// AC-13: raw HTML shows literally as text; no element is created and no script runs.
test("AC-13: raw HTML is literal text", async ({ page }) => {
  const html = [
    "<b>hi</b>",
    "<script>window.__x=1</script>",
    '<img src=x onerror="window.__y=1">',
    '<iframe src="https://example.com"></iframe>',
  ];
  await page.route("https://example.com/**", (route) => route.abort());
  await seedNotes(page, "Markup", `Inline ${html[0]} here\n\n${html.slice(1).join("\n\n")}`);
  await openExpanded(page);
  const view = rendered(page);

  await expect(view).toBeVisible();
  for (const s of html) await expect(view).toContainText(s);
  await expect(view.locator("b, script, img, iframe")).toHaveCount(0);
  await expect(page.locator("iframe")).toHaveCount(0);
  await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => r(null))));
  const ran = await page.evaluate(() => {
    const w = window as unknown as { __x?: unknown; __y?: unknown };
    return { x: typeof w.__x, y: typeof w.__y };
  });
  expect(ran).toEqual({ x: "undefined", y: "undefined" });
});

// AC-14 (e2e check; the allowlist walk over hostile inputs is a unit test): the rendered notes of
// the AC-2, AC-9, AC-12 and AC-13 inputs hold only allowed elements, with no event handler or
// inline style, and every link target obeys AC-9.
test("AC-14: rendered notes hold only allowed elements and links", async ({ page }) => {
  const notes = [
    "# Head\n\n- [ ] task\n- [x] done\n\n1. one\n   - two\n\n> quote\n\n`code`\n\n```\npre\n```",
    "---\n\n| a | b |\n|:--|--:|\n| 1 | 2 |\n\n~~gone~~ **b** *i*  \nbreak",
    "[m](mailto:a@example.com) [s](slack://open) [j](javascript:alert(1)) [v](vbscript:x)",
    "[d](data:text/html,x) [f](file:///etc/hosts) [b](blob:x) [r](./relative) <https://example.com>",
    "![logo](https://example.com/logo.png) ![x](javascript:alert(3))",
    '<b>hi</b> <script>window.__x=1</script>\n\n<img src=x onerror="window.__y=1">',
    '<iframe src="https://example.com"></iframe>\n\n<div style="color:red" onclick="x()">d</div>',
  ].join("\n\n");
  await page.route("https://example.com/**", (route) => route.abort());
  await seedNotes(page, "Hostile", notes);
  await openExpanded(page);
  const view = rendered(page);
  await expect(view.locator("h1, h2, h3, h4, h5, h6").first()).toBeVisible();

  const found = await view.evaluate((root) => {
    const allowed = new Set(
      (
        "p h1 h2 h3 h4 h5 h6 blockquote ul ol li hr table thead tbody tr th td pre code " +
        "strong em s del br a span input"
      ).split(" "),
    );
    const denied = /^(javascript|vbscript|data|file|blob):/i;
    const bad: string[] = [];
    for (const el of root.querySelectorAll("*")) {
      const tag = el.tagName.toLowerCase();
      if (!allowed.has(tag)) bad.push(`element <${tag}>`);
      if (tag === "input" && (el as HTMLInputElement).type !== "checkbox") bad.push("input type");
      for (const a of el.attributes) {
        if (/^on/i.test(a.name)) bad.push(`<${tag} ${a.name}>`);
        if (a.name.toLowerCase() === "style") bad.push(`<${tag} style>`);
      }
      if (tag === "a") {
        const href = el.getAttribute("href") ?? "";
        if (!/^[a-z][a-z0-9+.-]*:/i.test(href) || denied.test(href)) bad.push(`href ${href}`);
      }
    }
    return bad;
  });
  expect(found).toEqual([]);
});

// AC-15: in the focused cell of the week and the month views, the notes render (focused), hand
// links over, edit on a click, save and render on leaving, and Esc renders then collapses.
for (const [view, key] of [
  ["Week view", "w"],
  ["Month view", "m"],
] as const) {
  test(`AC-15: notes in the ${view.toLowerCase()} behave as in the list`, async ({ page }) => {
    const urls = await handedOff(page);
    const notes = "Plan **bold** ahead\n\nSee [site](https://example.com/a)";
    const id = await seedNotes(page, "Cell task", notes);
    await open(page);
    await page.keyboard.press(key);
    await expect(tab(page, view)).toHaveAttribute("aria-selected", "true");
    const today = cell(page, TUE);
    const row = cellRow(page, TUE, "Cell task");
    await expect(row).toBeVisible();

    // AC-1: rendered on expand, focused, no field.
    await page.keyboard.press("j");
    await page.keyboard.press("Shift+Enter");
    const shown = rendered(today);
    await expect(shown).toBeVisible();
    await expect(shown).toBeFocused();
    await expect(shown.locator("strong")).toHaveText("bold");
    await expect(field(page)).toHaveCount(0);
    const start = page.url();

    // AC-8: a link opens outside, the notes stay rendered.
    await shown.getByRole("link", { name: "site" }).click();
    await expect.poll(() => urls).toEqual(["https://example.com/a"]);
    expect(page.url()).toBe(start);
    await expect(shown).toBeVisible();
    await expect(tab(page, view)).toHaveAttribute("aria-selected", "true");

    // AC-3: a click on the text edits the raw notes in place.
    await shown.getByText("ahead").click();
    await expect(field(today)).toBeFocused();
    await expect(field(today)).toHaveValue(notes);

    // AC-5: leaving saves and renders.
    await caretToEnd(field(today));
    await page.keyboard.type("\n\nMore *later*");
    await clickElsewhere(page);
    await expect(field(page)).toHaveCount(0);
    await expect(rendered(today).locator("em")).toHaveText("later");
    await expect.poll(() => storedNotes(page, id)).toBe(`${notes}\n\nMore *later*`);

    // AC-4 + AC-6: Enter edits; Esc saves, renders and focuses the notes; Esc again collapses.
    await rendered(today).focus();
    await page.keyboard.press("Enter");
    await expect(field(today)).toBeFocused();
    await caretToEnd(field(today));
    await page.keyboard.type(" soon");
    await page.keyboard.press("Escape");
    await expect(field(page)).toHaveCount(0);
    await expect(rendered(today)).toBeFocused();
    await expect(rendered(today)).toContainText("later soon");
    await expect.poll(() => storedNotes(page, id)).toBe(`${notes}\n\nMore *later* soon`);
    await expect(disclosure(row)).toHaveAttribute("aria-expanded", "true");

    await page.keyboard.press("Escape");
    await expect(rendered(page)).toHaveCount(0);
    await expect(field(page)).toHaveCount(0);
    await expect(disclosure(row)).toHaveAttribute("aria-expanded", "false");
    await expect(tab(page, view)).toHaveAttribute("aria-selected", "true");
  });
}

// AC-16: an update through the API by another client re-renders the shown notes, no reload.
test("AC-16: another client's change re-renders the notes", async ({ page }) => {
  const id = await seedNotes(page, "Remote", "First version");
  await openExpanded(page);
  const view = rendered(page);
  await expect(view).toHaveText("First version");
  let loads = 0;
  page.on("load", () => loads++);

  await setNotes(page, id, "Second **version**");
  await expect(view.locator("strong")).toHaveText("version");
  await expect(view).toHaveText("Second version");
  await expect(field(page)).toHaveCount(0);
  expect(loads).toBe(0);
});

// AC-16: an undo of the notes re-renders the shown notes.
test("AC-16: an undo re-renders the notes", async ({ page }) => {
  const id = await seedNotes(page, "Undoable", "Before");
  await openExpanded(page);
  await page.keyboard.press("Enter");
  await caretToEnd(field(page));
  await page.keyboard.type(" and **after**");
  await page.keyboard.press("Escape");
  const view = rendered(page);
  await expect(view.locator("strong")).toHaveText("after");
  await expect(view).toBeFocused();
  await expect.poll(() => storedNotes(page, id)).toBe("Before and **after**");

  await page.keyboard.press("Meta+z");
  await expect(view).toHaveText("Before");
  await expect(view.locator("strong")).toHaveCount(0);
  await expect(field(page)).toHaveCount(0);
});

/** Notes with a 300-character code line and a 12-column table (AC-17). */
function wideNotes(): string {
  const cols = Array.from({ length: 12 }, (_, i) => `LongHeaderNumber${i + 1}`);
  return [
    "Wide content below.",
    "",
    "```",
    "x".repeat(300),
    "```",
    "",
    `| ${cols.join(" | ")} |`,
    `|${cols.map(() => " --- ").join("|")}|`,
    `| ${cols.map((_, i) => `value${i + 1}`).join(" | ")} |`,
  ].join("\n");
}

/**
 * For the `pre` and the `table` of the rendered notes: whether an element between it and the
 * notes (itself included) scrolls horizontally and holds its overflow, and that it ends inside
 * the notes area.
 */
async function contained(view: Locator): Promise<Record<string, boolean>> {
  return view.evaluate((root) => {
    const out: Record<string, boolean> = {};
    const box = root.getBoundingClientRect();
    for (const sel of ["pre", "table"]) {
      const el = root.querySelector(sel);
      let scrolls = false;
      for (let n = el as HTMLElement | null; n && n !== root; n = n.parentElement) {
        const ox = getComputedStyle(n).overflowX;
        if ((ox === "auto" || ox === "scroll") && n.scrollWidth > n.clientWidth) {
          const r = n.getBoundingClientRect();
          scrolls = r.right <= box.right + 0.5 && r.left >= box.left - 0.5;
          break;
        }
      }
      out[sel] = scrolls;
    }
    out.notes = root.scrollWidth <= root.clientWidth + 1;
    return out;
  });
}

/** The rounded width of `el`'s box. */
async function width(el: Locator): Promise<number> {
  const box = await el.boundingBox();
  if (!box) throw new Error("no box");
  return Math.round(box.width);
}

// AC-17: in the list, a long code line and a wide table scroll inside the notes area; the row
// and the list don't widen.
test("AC-17: wide notes scroll inside the row in the list", async ({ page }) => {
  await seedNotes(page, "Wide", wideNotes());
  await open(page);
  const row = listRows(page).filter({ hasText: "Wide" });
  const list = page.getByRole("listbox", { name: "Tasks" });
  const before = { row: await width(row), list: await width(list) };

  await page.keyboard.press("j");
  await page.keyboard.press("Shift+Enter");
  const view = rendered(row);
  await expect(view.locator("pre")).toBeVisible();
  await expect(view.locator("table")).toBeVisible();

  expect(await contained(view)).toEqual({ pre: true, table: true, notes: true });
  expect({ row: await width(row), list: await width(list) }).toEqual(before);
  const pageScrolls = await page.evaluate(
    () => document.documentElement.scrollWidth > document.documentElement.clientWidth,
  );
  expect(pageScrolls).toBe(false);
});

// AC-17: in a week cell, the same notes scroll inside the notes area; the cell doesn't widen.
test("AC-17: wide notes scroll inside the week cell", async ({ page }) => {
  await seedNotes(page, "Wide", wideNotes());
  await open(page);
  await page.keyboard.press("w");
  await expect(tab(page, "Week view")).toHaveAttribute("aria-selected", "true");
  const today = cell(page, TUE);
  const row = cellRow(page, TUE, "Wide");
  await expect(row).toBeVisible();
  const before = { cell: await width(today), row: await width(row) };

  await page.keyboard.press("j");
  await page.keyboard.press("Shift+Enter");
  const view = rendered(today);
  await expect(view.locator("pre")).toBeVisible();

  expect(await contained(view)).toEqual({ pre: true, table: true, notes: true });
  expect({ cell: await width(today), row: await width(row) }).toEqual(before);
});

// AC-18: dragging across the rendered text selects it and keeps the notes rendered.
test("AC-18: dragging to select text keeps the notes rendered", async ({ page }) => {
  const sentence = "Select these words to copy them";
  await seedNotes(page, "Selectable", `${sentence}\n\nAnother paragraph`);
  await openExpanded(page);
  const view = rendered(page);
  const para = view.getByText(sentence);
  const box = await para.boundingBox();
  if (!box) throw new Error("no paragraph box");

  const y = box.y + box.height / 2;
  await page.mouse.move(box.x + 2, y);
  await page.mouse.down();
  await page.mouse.move(box.x + box.width / 2, y, { steps: 5 });
  await page.mouse.move(box.x + box.width - 2, y, { steps: 5 });
  await page.mouse.up();

  await expect(view).toBeVisible();
  await expect(field(page)).toHaveCount(0);
  const selected = await page.evaluate(() => window.getSelection()?.toString() ?? "");
  expect(selected.length).toBeGreaterThan(5);
  expect(sentence).toContain(selected.trim());
  await expect(listRows(page)).toHaveCount(1);
  await expect(listRows(page)).toHaveAccessibleName("Selectable");
});

/** The notes for AC-19: a heading, a link, inline code, a code block, a blockquote and a table. */
const STYLED = [
  "Intro line.",
  "",
  "# Heading",
  "",
  "See [site](https://example.com) and `inline` code.",
  "",
  "```",
  "block",
  "```",
  "",
  "> quoted",
  "",
  "| a | b |",
  "| - | - |",
  "| 1 | 2 |",
].join("\n");

/** Computed styles of the AC-19 elements, and whether each is a token value of the scheme. */
type Styles = { values: Record<string, string>; offToken: string[] };

/**
 * Reads the computed colours, type and spacing of the rendered notes' elements, and checks each
 * against the values the design tokens (the custom properties on :root) resolve to now.
 */
async function styles(view: Locator): Promise<Styles> {
  return view.evaluate((root) => {
    const names = new Set<string>();
    const collect = (rules: CSSRuleList) => {
      for (const rule of rules) {
        if (rule instanceof CSSStyleRule && rule.selectorText === ":root") {
          for (const p of rule.style) if (p.startsWith("--")) names.add(p);
        } else if (rule instanceof CSSMediaRule) collect(rule.cssRules);
      }
    };
    for (const sheet of document.styleSheets) {
      try {
        collect(sheet.cssRules);
      } catch {
        // A sheet that can't be read holds no tokens.
      }
    }
    // Resolves every token as `prop`; an invalid one falls back to the sentinel and is dropped.
    const host = document.createElement("div");
    host.style.cssText = "position:absolute;visibility:hidden;color:rgb(1, 2, 3);font-size:7px";
    document.body.append(host);
    const resolve = (prop: string, sentinel: string) => {
      const set = new Set<string>();
      for (const name of names) {
        const probe = document.createElement("div");
        probe.style.setProperty(prop, `var(${name})`);
        host.append(probe);
        const v = getComputedStyle(probe).getPropertyValue(prop);
        if (v && v !== sentinel) set.add(v);
        probe.remove();
      }
      return set;
    };
    const colors = new Set([
      ...resolve("color", "rgb(1, 2, 3)"),
      ...resolve("background-color", "rgba(0, 0, 0, 0)"),
    ]);
    const sizes = resolve("font-size", "7px");
    const spaces = resolve("margin-top", "0px");
    const mono = document.createElement("div");
    mono.style.fontFamily = "var(--font-mono)";
    host.append(mono);
    const monoFamily = getComputedStyle(mono).fontFamily;
    host.remove();

    const q = (sel: string) => {
      const el = root.querySelector(sel);
      if (!el) throw new Error(`no ${sel} in the notes`);
      return getComputedStyle(el);
    };
    const h = q("h1, h2, h3, h4, h5, h6");
    const a = q("a");
    const code = q(":not(pre) > code");
    const pre = q("pre");
    const quote = q("blockquote");
    const th = q("th");
    const values: Record<string, string> = {
      "heading color": h.color,
      "heading font-size": h.fontSize,
      "heading margin-top": h.marginTop,
      "link color": a.color,
      "link underline": a.textDecorationColor,
      "code background": code.backgroundColor,
      "code font": code.fontFamily,
      "pre background": pre.backgroundColor,
      "pre font": pre.fontFamily,
      "blockquote color": quote.color,
      "blockquote border": quote.borderLeftColor,
      "table header color": th.color,
    };
    const offToken: string[] = [];
    for (const [k, v] of Object.entries(values)) {
      const ok = k.endsWith("font")
        ? v === monoFamily
        : k.endsWith("font-size")
          ? sizes.has(v)
          : k.endsWith("margin-top")
            ? spaces.has(v)
            : colors.has(v);
      if (!ok) offToken.push(`${k}: ${v}`);
    }
    return { values, offToken };
  });
}

// AC-19: the rendered notes' colours, type and spacing are design-token values in light and in
// dark, and the colours change with the scheme.
test("AC-19: rendered notes follow the tokens in light and dark", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light" });
  await seedNotes(page, "Styled", STYLED);
  await openExpanded(page);
  const view = rendered(page);
  await expect(view.locator("table")).toBeVisible();

  const light = await styles(view);
  expect(light.offToken, "light values off the tokens").toEqual([]);

  await page.emulateMedia({ colorScheme: "dark" });
  await expect
    .poll(async () => (await styles(view)).values["link color"])
    .not.toBe(light.values["link color"]);
  const dark = await styles(view);
  expect(dark.offToken, "dark values off the tokens").toEqual([]);

  for (const k of [
    "heading color",
    "link color",
    "code background",
    "pre background",
    "blockquote color",
    "table header color",
  ]) {
    expect(dark.values[k], `${k} changes with the scheme`).not.toBe(light.values[k]);
  }
});

// Edge case: a filter matches the raw notes text, and the notes render without highlights.
test("a filter matches the raw notes and the notes render without highlights", async ({ page }) => {
  await seedNotes(page, "Errand", "Ask about **Sunday** plans");
  await seedNotes(page, "Other", "nothing here");
  await open(page);
  await expect(listRows(page)).toHaveCount(2);

  await page.keyboard.press("/");
  await page.keyboard.type("**sunday**");
  await expect(listRows(page)).toHaveText(["Errand"]);
  await page.getByRole("textbox", { name: "New task" }).first().blur();
  await page.keyboard.press("j");
  await page.keyboard.press("Shift+Enter");

  const view = rendered(page);
  await expect(view.locator("strong")).toHaveText("Sunday");
  await expect(view.locator("mark")).toHaveCount(0);
});
