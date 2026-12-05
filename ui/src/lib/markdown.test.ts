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

import { describe, expect, it } from "vitest";
import { hasNotes, NOTES_TAGS, renderNotes, toggleTask } from "./markdown";
import { linkTarget } from "./openurl";

const VOID = new Set(["br", "hr", "input"]);

/** The rendered notes as markup, built from the nodes (attributes in order, ` checked` for a ticked box). */
function shape(node: Node): string {
  if (node.nodeType === Node.TEXT_NODE) return node.textContent ?? "";
  const kids = [...node.childNodes].map(shape).join("");
  if (!(node instanceof Element)) return kids;
  const tag = node.localName;
  const attrs = [...node.attributes].map((a) => ` ${a.name}="${a.value}"`).join("");
  const checked = node instanceof HTMLInputElement && node.checked ? " checked" : "";
  return VOID.has(tag) ? `<${tag}${attrs}${checked}>` : `<${tag}${attrs}>${kids}</${tag}>`;
}

const render = (src: string) => shape(renderNotes(src));

/** Every element in the rendered notes. */
const elements = (src: string) => [...renderNotes(src).querySelectorAll("*")];

const box = (line: number) =>
  `<input type="checkbox" class="tick" data-line="${line}" aria-label="Done" tabindex="-1">`;
const ticked = (line: number) => box(line).replace(/>$/, " checked>");

describe("renderNotes", () => {
  // AC-2: each construct renders as its element.
  const tests: { name: string; src: string; want: string }[] = [
    { name: "paragraph", src: "Hello", want: "<p>Hello</p>" },
    {
      name: "headings",
      src: "# One\n###### Six",
      want: "<h1>One</h1><h6>Six</h6>",
    },
    {
      name: "strong, em and strikethrough",
      src: "**b** *i* ~~gone~~",
      want: "<p><strong>b</strong> <em>i</em> <s>gone</s></p>",
    },
    { name: "inline code", src: "run `make <b>`", want: "<p>run <code>make <b></code></p>" },
    {
      name: "fence drops its info string",
      src: "```js\nlet x = 1;\n```",
      want: "<pre><code>let x = 1;\n</code></pre>",
    },
    { name: "indented code", src: "    code", want: "<pre><code>code\n</code></pre>" },
    { name: "thematic break", src: "a\n\n---\n\nb", want: "<p>a</p><hr><p>b</p>" },
    {
      name: "blockquote",
      src: "> quoted\n> more",
      want: "<blockquote><p>quoted\nmore</p></blockquote>",
    },
    { name: "soft break stays a newline", src: "a\nb", want: "<p>a\nb</p>" },
    { name: "hard break", src: "a  \nb", want: "<p>a<br>b</p>" },
    {
      name: "tight nested list adds no p",
      src: "- a\n  - b\n- c",
      want: "<ul><li>a<ul><li>b</li></ul></li><li>c</li></ul>",
    },
    {
      name: "loose list keeps p",
      src: "- a\n\n- b",
      want: "<ul><li><p>a</p></li><li><p>b</p></li></ul>",
    },
    {
      name: "ordered list keeps its start",
      src: "3. c\n4. d",
      want: '<ol start="3"><li>c</li><li>d</li></ol>',
    },
    { name: "ordered list from 1", src: "1) a", want: "<ol><li>a</li></ol>" },
    {
      name: "table with header cells and alignment classes",
      src: "| a | b | c | d |\n|:--|:-:|--:|---|\n| 1 | 2 | 3 | 4 |",
      want:
        '<table><thead><tr><th class="align-left">a</th><th class="align-center">b</th>' +
        '<th class="align-right">c</th><th>d</th></tr></thead><tbody><tr>' +
        '<td class="align-left">1</td><td class="align-center">2</td>' +
        '<td class="align-right">3</td><td>4</td></tr></tbody></table>',
    },
    {
      name: "task list",
      src: "- [ ] buy milk\n- [x] call *Ann*",
      want:
        `<ul><li class="task">${box(0)}<span>buy milk</span></li>` +
        `<li class="task done">${ticked(1)}<span>call <em>Ann</em></span></li></ul>`,
    },
    {
      name: "loose task list has no p",
      src: "- [X] a\n\n- [ ] b",
      want:
        `<ul><li class="task done">${ticked(0)}<span>a</span></li>` +
        `<li class="task">${box(2)}<span>b</span></li></ul>`,
    },
    {
      name: "nested and ordered tasks carry their own lines",
      src: "1) [ ] a\n   - [x] b\n\n   more",
      want:
        `<ol><li class="task">${box(0)}<span>a</span>` +
        `<ul><li class="task done">${ticked(1)}<span>b</span></li></ul><p>more</p></li></ol>`,
    },
    {
      name: "task in a blockquote",
      src: "> note\n>\n> - [ ] a",
      want: `<blockquote><p>note</p><ul><li class="task">${box(2)}<span>a</span></li></ul></blockquote>`,
    },
    { name: "a box with no text is no task", src: "- [ ]", want: "<ul><li>[ ]</li></ul>" },
    {
      name: "a box not on the item's line is no task",
      src: "-\n  [ ] a",
      want: "<ul><li>[ ] a</li></ul>",
    },
    {
      name: "a box mid-text is no task",
      src: "- see [ ] here",
      want: "<ul><li>see [ ] here</li></ul>",
    },
    {
      name: "bare URL",
      src: "see https://example.com/a",
      want: '<p>see <a href="https://example.com/a" draggable="false">https://example.com/a</a></p>',
    },
    { name: "entities decode to text", src: "a &amp; b", want: "<p>a & b</p>" },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      expect(render(tt.src)).toBe(tt.want);
    });
  }

  it("renders nothing for blank notes", () => {
    expect(renderNotes("").childNodes).toHaveLength(0);
    expect(renderNotes("  \n\t").childNodes).toHaveLength(0);
  });

  it("builds nodes in the given document", () => {
    const doc = document.implementation.createHTMLDocument();
    const out = renderNotes("**a**", doc);
    expect(out.ownerDocument).toBe(doc);
    expect(out.firstChild?.ownerDocument).toBe(doc);
  });
});

describe("renderNotes links", () => {
  // AC-9: allowed targets are links; denied ones keep their text, with no link element.
  const tests: { name: string; src: string; want: string }[] = [
    {
      name: "mailto",
      src: "[mail](mailto:a@example.com)",
      want: '<a href="mailto:a@example.com" draggable="false">mail</a>',
    },
    {
      name: "app scheme",
      src: "[s](slack://open)",
      want: '<a href="slack://open" draggable="false">s</a>',
    },
    {
      name: "https, normalised",
      src: "[w](<HTTPS://Example.com/a b>)",
      want: '<a href="https://example.com/a%20b" draggable="false">w</a>',
    },
    { name: "javascript", src: "[j](javascript:alert(1))", want: '<span class="dead">j</span>' },
    { name: "JAVASCRIPT", src: "[j](JAVASCRIPT:alert(1))", want: '<span class="dead">j</span>' },
    { name: "vbscript", src: "[v](vbscript:x)", want: '<span class="dead">v</span>' },
    { name: "data", src: "[d](data:text/html,x)", want: '<span class="dead">d</span>' },
    { name: "file", src: "[f](file:///etc/hosts)", want: '<span class="dead">f</span>' },
    { name: "blob", src: "[b](blob:x)", want: '<span class="dead">b</span>' },
    { name: "relative", src: "[r](./relative)", want: '<span class="dead">r</span>' },
    { name: "scheme-less", src: "[r](relative)", want: '<span class="dead">r</span>' },
    { name: "protocol-relative", src: "[h](//host/x)", want: '<span class="dead">h</span>' },
    { name: "empty", src: "[e]()", want: '<span class="dead">e</span>' },
    {
      name: "URL-looking text, denied target",
      src: "[https://example.com](javascript:alert(2))",
      want: '<span class="dead">https://example.com</span>',
    },
    {
      name: "autolink with a denied scheme",
      src: "<javascript:alert(1)>",
      want: '<span class="dead">javascript:alert(1)</span>',
    },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      expect(render(tt.src)).toBe(`<p>${tt.want}</p>`);
    });
  }

  // AC-10: bare URLs, www. hosts and email addresses become links.
  const autolinks: { src: string; href: string }[] = [
    { src: "https://example.com", href: "https://example.com/" },
    { src: "HTTP://example.com/a", href: "http://example.com/a" },
    { src: "www.example.com", href: "https://www.example.com/" },
    { src: "me@example.com", href: "mailto:me@example.com" },
  ];
  for (const tt of autolinks) {
    it(`autolinks ${tt.src}`, () => {
      expect(render(`x ${tt.src} y`)).toBe(
        `<p>x <a href="${tt.href}" draggable="false">${tt.src}</a> y</p>`,
      );
    });
  }

  // AC-10: as GFM, a host without a scheme links only with `www.`, so file names stay text.
  const plain = ["README.md", "example.com", "notes.sh", "foo.io/bar", "//example.com"];
  for (const src of [...plain, "ftp://example.com/f"]) {
    it(`leaves ${src} as text`, () => {
      expect(render(`x ${src} y`)).toBe(`<p>x ${src} y</p>`);
    });
  }

  // AC-12: an image is a link to its source, labelled by its alt text; nothing loads.
  const images: { name: string; src: string; want: string }[] = [
    {
      name: "alt text",
      src: "![logo](https://example.com/logo.png)",
      want: '<a href="https://example.com/logo.png" draggable="false">logo</a>',
    },
    {
      name: "alt markup dropped",
      src: "![**big** `logo`](https://example.com/logo.png)",
      want: '<a href="https://example.com/logo.png" draggable="false">big logo</a>',
    },
    {
      name: "empty alt shows the source",
      src: "![](https://example.com/bare.png)",
      want: '<a href="https://example.com/bare.png" draggable="false">https://example.com/bare.png</a>',
    },
    {
      name: "denied source",
      src: "![x](javascript:alert(1))",
      want: '<span class="dead">x</span>',
    },
  ];
  for (const tt of images) {
    it(`image: ${tt.name}`, () => {
      expect(render(tt.src)).toBe(`<p>${tt.want}</p>`);
      expect(elements(tt.src).filter((e) => e.localName === "img")).toHaveLength(0);
    });
  }
});

/** Raw HTML inputs (AC-13) and their element names. */
const RAW_HTML: { src: string; tags: string[] }[] = [
  { src: "<b>hi</b>", tags: ["b"] },
  { src: "<script>window.__x=1</script>", tags: ["script"] },
  { src: '<img src=x onerror="window.__y=1">', tags: ["img"] },
  { src: '<iframe src="https://example.com"></iframe>', tags: ["iframe"] },
];

describe("renderNotes raw HTML", () => {
  // AC-13: raw HTML is literal text, inline or as a block.
  for (const tt of RAW_HTML) {
    for (const [where, src] of [
      ["block", tt.src],
      ["inline", `text ${tt.src} text`],
    ]) {
      it(`${tt.src} (${where})`, () => {
        const out = renderNotes(src);
        expect(out.textContent).toBe(src);
        for (const tag of tt.tags) expect(out.querySelector(tag)).toBeNull();
      });
    }
  }
});

describe("renderNotes sanitized output", () => {
  // AC-14: hostile notes render only NOTES_TAGS, with no handlers or styles, and every href
  // obeys the link policy.
  const HOSTILE = [
    "- [ ] a\n  1. b\n> c `d`\n\n```\ne\n```\n\n---\n\n| f | g |\n|:-:|--:|\n| ~~h~~ | **i** |",
    "[m](mailto:a@example.com) [s](slack://open) [j](javascript:alert(1)) [v](vbscript:x)",
    "[d](data:text/html,x) [f](file:///etc/hosts) [b](blob:x) [r](./relative) <https://example.com>",
    '![logo](https://example.com/logo.png) ![](javascript:alert(1)) ![x" onerror="y](https://e.com)',
    ...RAW_HTML.map((r) => r.src),
    '<a href="javascript:alert(1)" onclick="x()">a</a> <svg onload=alert(1)> <style>*{}</style>',
    '<div style="color:red">x</div>\n\n<p onmouseover="x">y</p>',
    '[t](javascript:alert(1) "title") [u](  JaVaScRiPt:alert(1)) [w](java&#x09;script:x)',
    "[x](&#106;avascript:alert(1)) [y](data:text/html;base64,PHNjcmlwdD4=) <vbscript:x>",
    "| <img src=x onerror=y> | `<b>` |\n|---|---|\n| [z](file:///x) | www.example.com |",
    "<!-- comment --> <?php x ?> <![CDATA[x]]> &lt;b&gt; &#0; \u0000",
  ];
  const ATTRS = new Set([
    "href",
    "draggable",
    "class",
    "start",
    "type",
    "data-line",
    "aria-label",
    "tabindex",
  ]);

  for (const [i, src] of HOSTILE.entries()) {
    it(`fixture ${i + 1}`, () => {
      for (const el of elements(src)) {
        expect(NOTES_TAGS, el.localName).toContain(el.localName);
        for (const a of el.attributes) {
          expect(ATTRS, `${el.localName}[${a.name}]`).toContain(a.name);
          expect(a.name).not.toMatch(/^on/i);
        }
        const href = el.getAttribute("href");
        if (href !== null) expect(linkTarget(href)).toBe(href);
      }
    });
  }
});

describe("renderNotes timing", () => {
  // AC-20 (render part): parse and DOM build of a 10k-character note, averaged over runs. jsdom is
  // not WebKit (about 5 ms here, 3 ms in WebKit with layout), so the bound is generous: it catches
  // a pathological (e.g. quadratic) renderer, and the @perf e2e spec checks the frame in WebKit.
  it("renders a 10k-character note well within the bound", () => {
    const block =
      "## Plan\n\nSome **bold** and *em* text with `code` and https://example.com/x.\n\n" +
      "- [ ] task one\n- [x] task two\n  - nested [link](https://example.com)\n\n" +
      "> quote\n\n| a | b |\n|---|--:|\n| 1 | 2 |\n\n```\nlet x = 1;\n```\n\n";
    const src = block.repeat(Math.ceil(10_000 / block.length)).slice(0, 10_000);
    renderNotes(src); // warm up: the parser is created on first use
    const runs = 20;
    const start = performance.now();
    for (let i = 0; i < runs; i++) renderNotes(src);
    expect((performance.now() - start) / runs).toBeLessThan(50);
  });
});

describe("toggleTask", () => {
  const tests: { name: string; src: string; line: number; want: string }[] = [
    { name: "ticks", src: "- [ ] a", line: 0, want: "- [x] a" },
    { name: "unticks", src: "- [x] a", line: 0, want: "- [ ] a" },
    { name: "unticks X", src: "- [X] a", line: 0, want: "- [ ] a" },
    { name: "other markers", src: "* [ ] a\n+ [ ] b", line: 1, want: "* [ ] a\n+ [x] b" },
    { name: "nested", src: "- [ ] a\n  - [ ] b", line: 1, want: "- [ ] a\n  - [x] b" },
    { name: "tab indent", src: "- a\n\t- [x] b", line: 1, want: "- a\n\t- [ ] b" },
    { name: "ordered 1)", src: "1) [ ] a\n2) [ ] b", line: 1, want: "1) [ ] a\n2) [x] b" },
    { name: "ordered 1.", src: "10. [x] a", line: 0, want: "10. [ ] a" },
    { name: "blockquote", src: "> - [ ] a", line: 0, want: "> - [x] a" },
    { name: "nested blockquote", src: "> > 1. [ ] a", line: 0, want: "> > 1. [x] a" },
    {
      name: "duplicate lines flip only the given one",
      src: "- [ ] a\n- [ ] a\n- [ ] a",
      line: 1,
      want: "- [ ] a\n- [x] a\n- [ ] a",
    },
    { name: "keeps CRLF", src: "x\r\n- [ ] a\r\ny", line: 1, want: "x\r\n- [x] a\r\ny" },
    { name: "keeps CR", src: "x\r- [x] a\ry", line: 1, want: "x\r- [ ] a\ry" },
    { name: "mixed newlines", src: "a\r\nb\n- [ ] c", line: 2, want: "a\r\nb\n- [x] c" },
    { name: "only the box changes", src: "- [ ] [ ] a [x]", line: 0, want: "- [x] [ ] a [x]" },
    { name: "out of range", src: "- [ ] a", line: 1, want: "- [ ] a" },
    { name: "negative line", src: "- [ ] a", line: -1, want: "- [ ] a" },
    { name: "fractional line", src: "- [ ] a\n- [ ] b", line: 0.5, want: "- [ ] a\n- [ ] b" },
    { name: "not a task line", src: "- a\n- [ ] b", line: 0, want: "- a\n- [ ] b" },
    { name: "plain text", src: "[ ] a", line: 0, want: "[ ] a" },
    {
      name: "reference definition",
      src: "[x]: https://example.com",
      line: 0,
      want: "[x]: https://example.com",
    },
    { name: "no space after the marker", src: "-[ ] a", line: 0, want: "-[ ] a" },
    { name: "empty notes", src: "", line: 0, want: "" },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      expect(toggleTask(tt.src, tt.line)).toBe(tt.want);
    });
  }

  it("flips the line a rendered checkbox carries", () => {
    // The renderer's data-line and toggleTask agree, through blockquotes, nesting and CRLF.
    const src = "intro\r\n\r\n> 1. [ ] a\r\n>    - [x] b\r\n\r\n- [ ] c";
    const lines = [...renderNotes(src).querySelectorAll("input")].map((i) => +i.dataset.line!);
    expect(lines).toEqual([2, 3, 5]);
    const next = lines.reduce(toggleTask, src);
    expect(next).toBe("intro\r\n\r\n> 1. [x] a\r\n>    - [ ] b\r\n\r\n- [x] c");
  });
});

describe("hasNotes", () => {
  const tests: { src: string; want: boolean }[] = [
    { src: "", want: false },
    { src: " \n\t", want: false },
    { src: "a", want: true },
    { src: "\n- [ ]\n", want: true },
  ];
  for (const tt of tests) {
    it(JSON.stringify(tt.src), () => {
      expect(hasNotes(tt.src)).toBe(tt.want);
    });
  }
});
