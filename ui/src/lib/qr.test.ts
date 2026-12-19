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
import jsQR from "jsqr";
import { describe, expect, it } from "vitest";
import { qrCode } from "./qr";

/** Decodes a QR code's modules the way a phone camera would see them, with a quiet zone. */
function decode(modules: boolean[][]): string | undefined {
  const scale = 4;
  const quiet = 4;
  const side = (modules.length + 2 * quiet) * scale;
  const pixels = new Uint8ClampedArray(side * side * 4).fill(255);
  modules.forEach((row, y) =>
    row.forEach((dark, x) => {
      if (!dark) return;
      for (let dy = 0; dy < scale; dy++) {
        for (let dx = 0; dx < scale; dx++) {
          const i = (((y + quiet) * scale + dy) * side + (x + quiet) * scale + dx) * 4;
          pixels[i] = pixels[i + 1] = pixels[i + 2] = 0;
        }
      }
    }),
  );
  return jsQR(pixels, side, side)?.data;
}

describe("qrCode", () => {
  // AC-5: the QR code and the link carry the same payload.
  it("decodes back to the pairing link", () => {
    const link =
      "dayplan://pair?v=1&f=vQr2XSFHaZKX8B3vEGzOupfnp85CxQNnewP45B0c3bY&c=I5V2VCOKRNIEZBKLAWGYDHY3M4" +
      "&k=7vQ2c1qQjQe0n3xg0r2O0a9Kf1x8Zl2pQd4mY6sT0uE&a=192.168.1.20%3A7443&a=Studio-Mac.local%3A7443" +
      "&a=studio.tail1234.ts.net&a=100.101.2.3%3A7443";
    const qr = qrCode(link);
    expect(qr.size).toBe(qr.modules.length);
    expect(qr.path).toMatch(/^M\d+ \d+h1v1h-1z/);
    expect(decode(qr.modules)).toBe(link);
  });
});
