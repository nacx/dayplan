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

// Task notes are Markdown (ADR 0023): rendered when an expanded row shows them, edited as raw text.
// The renderer builds DOM nodes from markdown-it's tokens, never parsing HTML, so the rendered
// notes hold only the NOTES_TAGS elements with fixed attributes, and links go through the
// openurl.ts policy.

import MarkdownIt, { type Token } from "markdown-it";
import { linkTarget } from "./openurl";

/** Elements renderNotes may create (AC-14). */
export const NOTES_TAGS: ReadonlySet<string> = new Set([
  "p",
  "h1",
  "h2",
  "h3",
  "h4",
  "h5",
  "h6",
  "blockquote",
  "ul",
  "ol",
  "li",
  "hr",
  "table",
  "thead",
  "tbody",
  "tr",
  "th",
  "td",
  "pre",
  "code",
  "strong",
  "em",
  "s",
  "br",
  "a",
  "span",
  "input",
]);

/** True when the notes have something to render (not empty or whitespace only). */
export function hasNotes(src: string): boolean {
  return src.trim() !== "";
}

/** Renders notes as sanitized DOM nodes (no HTML parsing). Task checkboxes carry data-line. */
export function renderNotes(src: string, doc: Document = document): DocumentFragment {
  const out = doc.createDocumentFragment();
  append(parser().parse(src, {}), out, { doc, lines: src.split(LINE_BREAK) });
  return out;
}

/** Flips the task-list checkbox on source line `line` (0-based); src unchanged if none. */
export function toggleTask(src: string, line: number): string {
  // Splitting with a capture group keeps the separators at odd indices, so join restores them.
  const parts = src.split(/(\r\n?|\n)/);
  const at = line * 2;
  if (!Number.isInteger(line) || line < 0 || at >= parts.length) return src;
  const m = TASK_LINE.exec(parts[at]);
  if (!m) return src;
  parts[at] = m[1] + (m[2] === " " ? "x" : " ") + parts[at].slice(m[1].length + 1);
  return parts.join("");
}

/** Source lines as markdown-it numbers them (its token maps index these). */
const LINE_BREAK = /\r\n?|\n/;

/** A task item's source line: the list marker (in any blockquote or indent), then `[ ]` or `[x]`. */
const TASK_LINE = /^([ \t>]*(?:[-+*]|\d{1,9}[.)])[ \t]+\[)([ xX])\]/;

/** A list item's text that starts with a task box, and its length to strip. */
const TASK_TEXT = /^\[([ xX])\][ \t]/;
const TASK_PREFIX = 4;

/** The parser, created on the first render so rows that never show notes never pay for it. */
let md: MarkdownIt | null = null;

function parser(): MarkdownIt {
  if (md) return md;
  md = new MarkdownIt({ html: false, linkify: true, typographer: false });
  // Every link is parsed; linkTarget decides at render whether it is clickable (one policy).
  md.validateLink = () => true;
  // Both linkify entry points: the inline rule (a scheme found mid-text) and the core rule.
  const { linkify } = md;
  const match = linkify.match.bind(linkify);
  const matchAtStart = linkify.matchAtStart.bind(linkify);
  linkify.match = (text) => match(text)?.filter(gfmAutolink) ?? null;
  linkify.matchAtStart = (text) => {
    const m = matchAtStart(text);
    return m && gfmAutolink(m) ? m : null;
  };
  md.linkify.normalize = secureFuzzy;
  return md;
}

/** Schemes GFM autolinks in bare text (an email is linkify's `mailto:`). */
const AUTOLINK_SCHEMES = new Set(["http:", "https:", "mailto:"]);

/**
 * GFM's autolinks: an http(s) URL, an email, or a host starting `www.`. linkify-it also links
 * bare domains, which would turn `README.md` or `notes.sh` into links (`.md` is a TLD), plus
 * `ftp://` and protocol-relative `//host` text.
 */
function gfmAutolink(match: LinkifyMatch): boolean {
  return AUTOLINK_SCHEMES.has(match.schema.toLowerCase()) || /^www\./i.test(match.text);
}

type LinkifyMatch = Parameters<MarkdownIt["linkify"]["normalize"]>[0];

/** linkify-it's normalizer, except that a `www.` link (no scheme) gets https, not http. */
function secureFuzzy(match: LinkifyMatch): void {
  if (!match.schema) match.url = `https://${match.url}`;
  if (match.schema === "mailto:" && !/^mailto:/i.test(match.url)) match.url = `mailto:${match.url}`;
}

/** Elements for the paired tokens that map one to one (`<type>_open` … `<type>_close`). */
const PAIRED = new Map([
  ["paragraph", "p"],
  ["blockquote", "blockquote"],
  ["bullet_list", "ul"],
  ["ordered_list", "ol"],
  ["list_item", "li"],
  ["table", "table"],
  ["thead", "thead"],
  ["tbody", "tbody"],
  ["tr", "tr"],
  ["th", "th"],
  ["td", "td"],
  ["strong", "strong"],
  ["em", "em"],
  ["s", "s"],
]);

const HEADINGS = new Set(["h1", "h2", "h3", "h4", "h5", "h6"]);
const ALIGN = /text-align:(left|center|right)/;

interface Context {
  doc: Document;
  lines: string[];
}

/** Appends a token stream (block level, or an inline token's children) to `root`. */
function append(tokens: Token[], root: Node, ctx: Context): void {
  const { doc } = ctx;
  const stack: Node[] = [root];
  for (let i = 0; i < tokens.length; i++) {
    const t = tokens[i];
    const top = stack[stack.length - 1];
    if (t.nesting === -1) {
      if (stack.length > 1) stack.pop();
      continue;
    }
    if (t.nesting === 1) {
      const task = t.type === "list_item_open" ? taskAt(tokens, i, ctx.lines) : null;
      if (task) {
        // li.task > input + span: the first paragraph becomes the span, whatever the tightness.
        const li = top.appendChild(doc.createElement("li"));
        li.className = task.done ? "task done" : "task";
        const span = doc.createElement("span");
        li.append(checkbox(doc, task.line, task.done), span);
        const [first, ...rest] = tokens[i + 2].children ?? [];
        const text = first.content.slice(TASK_PREFIX);
        if (text) span.append(doc.createTextNode(text));
        append(rest, span, ctx);
        stack.push(li, span);
        i += 2; // paragraph_open and inline; paragraph_close pops the span
        continue;
      }
      // A hidden paragraph (tight list) or an unknown token adds no element: its content
      // lands in the current parent (fail closed).
      const el = opened(t, doc);
      stack.push(el ? top.appendChild(el) : top);
      continue;
    }
    switch (t.type) {
      case "inline":
        append(t.children ?? [], top, ctx);
        break;
      case "softbreak":
        top.appendChild(doc.createTextNode("\n"));
        break;
      case "hardbreak":
        top.appendChild(doc.createElement("br"));
        break;
      case "hr":
        top.appendChild(doc.createElement("hr"));
        break;
      case "code_inline":
        top.appendChild(textElement(doc, "code", t.content));
        break;
      case "code_block":
      case "fence": {
        // No highlighting, so a fence's info string is dropped.
        const pre = top.appendChild(doc.createElement("pre"));
        pre.appendChild(textElement(doc, "code", t.content));
        break;
      }
      case "image": {
        // Nothing loads (AC-12): the image is a link to its source, labelled by its alt text.
        const src = t.attrGet("src") ?? "";
        top.appendChild(link(doc, src)).textContent = plainText(t.children ?? []) || src;
        break;
      }
      default:
        // text, text_special, html_inline, html_block, entity, and any token type not known
        // here: its source as text, never markup.
        top.appendChild(doc.createTextNode(t.content));
    }
  }
}

/** The element for an opening token, or null when it adds none. */
function opened(t: Token, doc: Document): Node | null {
  if (t.type === "paragraph_open" && t.hidden) return null;
  if (t.type === "heading_open") return doc.createElement(HEADINGS.has(t.tag) ? t.tag : "p");
  if (t.type === "link_open") return link(doc, t.attrGet("href") ?? "");
  const tag = PAIRED.get(t.type.slice(0, -"_open".length));
  if (!t.type.endsWith("_open") || !tag) return null;
  const el = doc.createElement(tag);
  if (t.type === "ordered_list_open") {
    const start = t.attrGet("start");
    if (start) el.setAttribute("start", start);
  }
  if (t.type === "th_open" || t.type === "td_open") {
    const align = ALIGN.exec(t.attrGet("style") ?? "");
    if (align) el.className = `align-${align[1]}`;
  }
  return el;
}

/** A link to `href` when the policy allows it, else plain text in a span.dead (AC-9). */
function link(doc: Document, href: string): HTMLElement {
  const target = linkTarget(href);
  if (target === null) {
    const dead = doc.createElement("span");
    dead.className = "dead";
    return dead;
  }
  const a = doc.createElement("a");
  a.setAttribute("href", target);
  a.setAttribute("draggable", "false");
  return a;
}

/** The task item starting at tokens[i] (a list_item_open), or null when it isn't one. */
function taskAt(
  tokens: Token[],
  i: number,
  lines: string[],
): { line: number; done: boolean } | null {
  const first = tokens[i + 2]?.children?.[0];
  if (tokens[i + 1]?.type !== "paragraph_open" || tokens[i + 2].type !== "inline") return null;
  const box = first?.type === "text" ? TASK_TEXT.exec(first.content) : null;
  const line = tokens[i].map?.[0];
  // The box must be on the item's own source line, so toggleTask can flip it.
  if (!box || line === undefined || !TASK_LINE.test(lines[line] ?? "")) return null;
  return { line, done: box[1] !== " " };
}

function checkbox(doc: Document, line: number, done: boolean): HTMLInputElement {
  const input = doc.createElement("input");
  input.type = "checkbox";
  input.checked = done;
  input.className = "tick";
  input.setAttribute("data-line", String(line));
  input.setAttribute("aria-label", "Done");
  // Row controls are out of the Tab order; a focused checkbox would swallow the row keys.
  input.tabIndex = -1;
  return input;
}

function textElement(doc: Document, tag: string, text: string): HTMLElement {
  const el = doc.createElement(tag);
  el.textContent = text;
  return el;
}

/** An image's alt text: its label's text without the markup. */
function plainText(tokens: Token[]): string {
  return tokens
    .map((t) => {
      if (t.type === "image") return plainText(t.children ?? []);
      if (t.type === "softbreak" || t.type === "hardbreak") return "\n";
      return t.content;
    })
    .join("");
}
