// Copyright 2026 Ignasi Barrera
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Draws the README's phone: the Android Today screenshot inside the same slim frame the docs site
// draws in CSS (src/components/Screenshots), as a PNG with a transparent background, since GitHub
// can't style the README. android.sh runs it; it uses the e2e tests' Playwright (make e2e-deps).
import { readFileSync } from "node:fs";
import path from "node:path";
import { webkit } from "../../test/e2e/node_modules/playwright/index.mjs";
const root = path.resolve(import.meta.dirname, "../static/img");
const b = await webkit.launch();
for (const t of ["light", "dark"]) {
  const p = await b.newPage({ viewport: { width: 400, height: 760 }, deviceScaleFactor: 2 });
  const [bezel, edge, shadow] = t === "light" ? ["#1c1c1f", "#3a3a40", "rgb(24 24 27 / 22%)"] : ["#0b0b0d", "#4a4a52", "rgb(0 0 0 / 55%)"];
  await p.setContent(`<style>html,body{margin:0;background:transparent}
    #s{display:inline-block;padding:16px 28px 40px}
    .ph{position:relative;display:flex;width:300px;padding:4px;border-radius:18px;background:${bezel};box-shadow:0 0 0 1px ${edge},0 18px 36px -18px ${shadow}}
    .ph img{display:block;width:100%;border-radius:14px}
    .cam{position:absolute;top:11px;left:50%;width:7px;height:7px;margin-left:-3.5px;border-radius:50%;background:#000}</style>
    <div id="s"><div class="ph"><span class="cam"></span><img src="data:image/png;base64,${readFileSync(`${root}/screenshots/android/today-${t}.png`).toString("base64")}"></div></div>`);
  await p.waitForTimeout(500);
  await p.locator("#s").screenshot({ path: `${root}/readme/android-today-${t}.png`, omitBackground: true });
  await p.close();
}
await b.close();
