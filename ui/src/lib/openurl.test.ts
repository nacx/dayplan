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
import { errors } from "./errors.svelte";
import { linkTarget, openExternal, setOpener, type UrlOpener } from "./openurl";

describe("linkTarget", () => {
  // AC-9: any absolute URL opens except javascript, vbscript, data, file and blob; relative and
  // scheme-less targets don't.
  const tests: { name: string; href: string; want: string | null }[] = [
    { name: "https", href: "https://example.com/a", want: "https://example.com/a" },
    { name: "http", href: "http://example.com", want: "http://example.com/" },
    { name: "normalised", href: "HTTPS://Example.COM/a b", want: "https://example.com/a%20b" },
    { name: "trimmed", href: "  https://example.com/a\n", want: "https://example.com/a" },
    { name: "mailto", href: "mailto:a@example.com", want: "mailto:a@example.com" },
    { name: "app scheme", href: "slack://open", want: "slack://open" },
    {
      name: "app scheme with a path",
      href: "obsidian://open?vault=x",
      want: "obsidian://open?vault=x",
    },
    { name: "javascript", href: "javascript:alert(1)", want: null },
    { name: "JAVASCRIPT", href: "JAVASCRIPT:alert(1)", want: null },
    { name: "javascript, padded", href: " javascript:alert(1)", want: null },
    { name: "javascript with a tab", href: "java\tscript:alert(1)", want: null },
    { name: "javascript after a control character", href: "\u0001javascript:x", want: null },
    { name: "vbscript", href: "vbscript:x", want: null },
    { name: "VBScript", href: "VBScript:x", want: null },
    { name: "data", href: "data:text/html,x", want: null },
    { name: "file", href: "file:///etc/hosts", want: null },
    { name: "blob", href: "blob:x", want: null },
    { name: "relative ./", href: "./rel", want: null },
    { name: "relative", href: "rel", want: null },
    { name: "absolute path", href: "/rel", want: null },
    { name: "protocol-relative", href: "//host/x", want: null },
    { name: "fragment", href: "#top", want: null },
    { name: "empty", href: "", want: null },
    { name: "blank", href: "   ", want: null },
    { name: "unparseable", href: "https://exa mple.com", want: null },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      expect(linkTarget(tt.href)).toBe(tt.want);
    });
  }

  it("keeps an allowed target as it is", () => {
    // A rendered href is checked again when opened: it must still pass, unchanged.
    for (const tt of tests) if (tt.want) expect(linkTarget(tt.want)).toBe(tt.want);
  });
});

/** An opener that records the URLs it is handed, failing with `fail` when given. */
class FakeOpener implements UrlOpener {
  urls: string[] = [];
  constructor(private fail?: Error) {}
  OpenURL(url: string | URL): Promise<void> {
    this.urls.push(String(url));
    return this.fail ? Promise.reject(this.fail) : Promise.resolve();
  }
}

describe("openExternal", () => {
  afterEach(() => {
    setOpener(null);
    vi.restoreAllMocks();
  });

  it("hands the normalised URL to the opener (AC-8)", async () => {
    const opener = new FakeOpener();
    setOpener(opener);
    await openExternal("HTTPS://Example.COM/a b");
    await openExternal("slack://open");
    expect(opener.urls).toEqual(["https://example.com/a%20b", "slack://open"]);
  });

  it("never hands a denied URL over (AC-9)", async () => {
    const opener = new FakeOpener();
    setOpener(opener);
    for (const url of ["javascript:alert(1)", "data:text/html,x", "file:///etc/hosts", "./rel"]) {
      await openExternal(url);
    }
    expect(opener.urls).toEqual([]);
  });

  it("does nothing without an opener", async () => {
    const warn = vi.spyOn(errors, "warn").mockImplementation(() => {});
    await expect(openExternal("https://example.com/a")).resolves.toBeUndefined();
    expect(warn).not.toHaveBeenCalled();
  });

  it("logs a failure to open without showing it", async () => {
    const warn = vi.spyOn(errors, "warn").mockImplementation(() => {});
    const report = vi.spyOn(errors, "report").mockImplementation(() => {});
    const err = new Error("no handler");
    setOpener(new FakeOpener(err));
    await expect(openExternal("slack://open")).resolves.toBeUndefined();
    expect(warn).toHaveBeenCalledWith(err, "Couldn't open the link");
    expect(report).not.toHaveBeenCalled();
  });
});
