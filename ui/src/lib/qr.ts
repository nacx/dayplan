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
// A pairing link as a QR code (docs/adr/0036-hub-mode-and-sync-control.md): its modules as one SVG
// path, drawn by the pair view. The link is encoded on this device; it never leaves it as an
// image.
import { encode } from "uqr";

/** A QR code: `size` modules a side, the dark ones as one SVG path in module units. */
export interface QrCode {
  size: number;
  path: string;
  /** The modules, rows of columns, for tests and decoders. */
  modules: boolean[][];
}

/** Encodes text as a QR code with medium error correction and no quiet zone (the view adds it). */
export function qrCode(text: string): QrCode {
  const { size, data } = encode(text, { ecc: "M", border: 0 });
  let path = "";
  data.forEach((row, y) =>
    row.forEach((dark, x) => {
      if (dark) path += `M${x} ${y}h1v1h-1z`;
    }),
  );
  return { size, path, modules: data };
}
