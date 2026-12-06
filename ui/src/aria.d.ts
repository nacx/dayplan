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

// aria-description (ARIA 1.3, supported by WebKit) is missing from Svelte's element typings.
import "svelte/elements";

declare module "svelte/elements" {
  interface AriaAttributes {
    /** A plain-text description of the element, read after its name. */
    "aria-description"?: string | undefined | null;
  }
}
