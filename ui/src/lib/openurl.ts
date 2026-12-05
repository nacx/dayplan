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

// Opening a notes link outside the app (ADR 0023): the link policy, and the shell's URL opener.
// Only the runtime's type is imported here; App.svelte installs the runtime's Browser with
// setOpener, so tests use a fake and never load the runtime.

import type { Browser } from "@wailsio/runtime";
import { errors } from "./errors.svelte";

/** The runtime call used to open URLs (`Browser` from @wailsio/runtime, installed by App). */
export type UrlOpener = Pick<typeof Browser, "OpenURL">;

/** The installed opener; none until App installs the runtime's. */
let opener: UrlOpener | null = null;

/** An absolute URL starts with its scheme; anything else is relative or scheme-less. */
const SCHEME = /^[a-z][a-z0-9+.-]*:/i;

/** Schemes that run code, embed content or reach local files: never opened, whatever the case. */
const DENIED = new Set(["javascript:", "vbscript:", "data:", "file:", "blob:"]);

/** The URL a notes link may open, or null when it must render as plain text (AC-9). */
export function linkTarget(href: string): string | null {
  const s = href.trim();
  if (!SCHEME.test(s)) return null;
  let url: URL;
  try {
    url = new URL(s);
  } catch {
    return null;
  }
  return DENIED.has(url.protocol) ? null : url.href;
}

/** Installs the shell's opener (App.svelte: setOpener(Browser)); null uninstalls (tests). */
export function setOpener(o: UrlOpener | null): void {
  opener = o;
}

/** Opens an allowed URL in its default handler; failures are logged, never shown. No opener: no-op. */
export async function openExternal(url: string): Promise<void> {
  // Rendered links are allowed already; whatever reaches here is checked again before it leaves.
  const target = linkTarget(url);
  if (!opener || target === null) return;
  try {
    await opener.OpenURL(target);
  } catch (err) {
    // No handler for the scheme, or a URL the shell refuses: nothing opens, nothing to show.
    errors.warn(err, "Couldn't open the link");
  }
}
