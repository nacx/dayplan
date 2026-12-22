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

// End-to-end tests: the built UI in WebKit (the engine behind the macOS webview) against the
// real core, served over HTTP by test/e2e/server. See README.md.
import os from "node:os";
import path from "node:path";
import { defineConfig, devices } from "@playwright/test";

const port = Number(process.env.E2E_PORT ?? 4791);
const baseURL = `http://127.0.0.1:${port}`;
// The browser and the core must agree on the day, so both run in the same fixed time zone.
const timezone = "Europe/Madrid";
// One server instance per worker, on consecutive ports from `port`: the fixtures point each
// worker at its own (fixtures.ts), so tests never share a database. Frame-budget specs (@perf)
// time the machine, so `make test-e2e` runs them on their own with E2E_WORKERS=1.
const workers = Number(
  process.env.E2E_WORKERS ?? Math.max(1, Math.min(8, Math.floor(os.cpus().length / 2))),
);

export default defineConfig({
  testDir: ".",
  testMatch: "**/*.spec.ts",
  // Every test resets its worker's server, so tests in different workers never interfere.
  fullyParallel: true,
  workers,
  forbidOnly: !!process.env.CI,
  reporter: "list",
  use: {
    ...devices["Desktop Safari"],
    baseURL,
    locale: "en-US",
    timezoneId: timezone,
    trace: "retain-on-failure",
  },
  projects: [{ name: "webkit", use: { browserName: "webkit" } }],
  webServer: {
    command: `go run ./test/e2e/server -ui ui/dist -addr 127.0.0.1:${port} -instances ${workers}`,
    cwd: path.resolve(import.meta.dirname, "../.."),
    env: { TZ: timezone },
    url: `${baseURL}/`,
    reuseExistingServer: !process.env.CI,
    // The first `go run` compiles the server (and SQLite).
    timeout: 180_000,
    stdout: "pipe",
    stderr: "pipe",
  },
});
