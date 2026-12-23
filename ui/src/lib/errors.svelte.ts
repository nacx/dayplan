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

// What went wrong, where the user can see it. Every uncaught error, failed load or unhandled
// rejection is reported to the core's log (apphttp, POST /__dayplan/report) and kept here, so
// the UI can show it with the log's path instead of failing silently. Nothing here throws.

/** Where the UI posts its reports (apphttp.ReportPath). */
export const REPORT_PATH = "/__dayplan/report";

/** An error the user should see. */
export type AppError = { message: string; stack?: string; at: Date };

type Report = {
  kind: "error" | "warn" | "ready";
  message?: string;
  stack?: string;
  detail?: string;
};

class Errors {
  /** The errors so far, oldest first (at most `MAX`). */
  list = $state<AppError[]>([]);
  /** Where the log is kept, once the core has said so. */
  logPath = $state<string | null>(null);

  static readonly MAX = 20;

  /** Set once the page is going away: requests cut off by the unload are not failures. */
  unloading = false;

  /** Records an error, shows it and sends it to the log. */
  report(err: unknown, context?: string): void {
    if (this.unloading) return;
    const e = err instanceof Error ? err : null;
    const base = e ? e.message || e.name : String(err);
    const message = context ? `${context}: ${base}` : base;
    const stack = e?.stack;
    this.list = [...this.list, { message, stack, at: new Date() }].slice(-Errors.MAX);
    void this.#send({ kind: "error", message, stack });
  }

  /**
   * Sends a recoverable failure to the log without showing it (e.g. a change that was rolled
   * back with a notice, or a dropped stream that is being reconnected).
   */
  warn(err: unknown, context: string): void {
    if (this.unloading) return;
    const e = err instanceof Error ? err : null;
    void this.#send({
      kind: "warn",
      message: `${context}: ${e ? e.message : String(err)}`,
      stack: e?.stack,
    });
  }

  /** Tells the log the first view is up. */
  ready(detail: string): void {
    void this.#send({ kind: "ready", detail });
  }

  clear(): void {
    this.list = [];
  }

  async #send(report: Report): Promise<void> {
    try {
      const res = await fetch(REPORT_PATH, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(report),
      });
      if (!res.ok) return;
      const body = (await res.json()) as { log?: string };
      if (body.log) this.logPath = body.log;
    } catch {
      // The log is unreachable; the error is still shown.
    }
  }
}

export const errors = new Errors();

/**
 * WebKit's notice that a resize observer saw an element change size again in the pass that
 * delivered its last size (two updates of a popover's content landing in one frame). Nothing
 * threw and nothing is lost: the browser delivers the new size on the next frame. It comes as a
 * bare message, with no error object behind it.
 */
function isResizeObserverNotice(e: ErrorEvent): boolean {
  return e.error == null && /^ResizeObserver loop\b/.test(e.message);
}

/** Reports uncaught errors and unhandled rejections from now on. */
export function catchUncaught(target: Window = window): void {
  target.addEventListener("error", (e) => {
    if (isResizeObserverNotice(e)) {
      e.preventDefault(); // not an error: kept out of the console and the report
      return;
    }
    errors.report(e.error ?? e.message);
  });
  target.addEventListener("unhandledrejection", (e) => errors.report(e.reason));
  target.addEventListener("pagehide", () => (errors.unloading = true));
  target.addEventListener("beforeunload", () => (errors.unloading = true));
  target.addEventListener("pageshow", () => (errors.unloading = false));
}
