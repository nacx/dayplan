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

// Reads the pixel size of every screenshot under static/img/screenshots at build time, so the
// pages can give each <img> its width and height. The browser then reserves the image's space
// before it loads, and the page does not reflow as the screenshots arrive.
import { readdirSync, openSync, readSync, closeSync } from "node:fs";
import { join } from "node:path";
import type { LoadContext, Plugin } from "@docusaurus/types";

/** Pixel sizes keyed by path under img/screenshots, e.g. "mac/today-light.png". */
export type ScreenshotSizes = Record<string, { width: number; height: number }>;

// A PNG starts with an 8-byte signature and the IHDR chunk, whose data opens with the width and
// height as big-endian 32-bit integers at bytes 16 and 20.
function pngSize(file: string): { width: number; height: number } {
  const buf = Buffer.alloc(24);
  const fd = openSync(file, "r");
  try {
    readSync(fd, buf, 0, 24, 0);
  } finally {
    closeSync(fd);
  }
  if (buf.toString("latin1", 12, 16) !== "IHDR") {
    throw new Error(`${file}: not a PNG`);
  }
  return { width: buf.readUInt32BE(16), height: buf.readUInt32BE(20) };
}

export default function screenshotSizes(context: LoadContext): Plugin {
  const root = join(context.siteDir, "static", "img", "screenshots");
  return {
    name: "screenshot-sizes",
    getPathsToWatch: () => [join(root, "**", "*.png")],
    async loadContent(): Promise<ScreenshotSizes> {
      const sizes: ScreenshotSizes = {};
      for (const platform of readdirSync(root, { withFileTypes: true })) {
        if (!platform.isDirectory()) continue;
        for (const f of readdirSync(join(root, platform.name))) {
          if (f.endsWith(".png")) sizes[`${platform.name}/${f}`] = pngSize(join(root, platform.name, f));
        }
      }
      return sizes;
    },
    async contentLoaded({ content, actions }) {
      actions.setGlobalData(content);
    },
  };
}
