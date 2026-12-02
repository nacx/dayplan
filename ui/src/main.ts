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

// First: the WebKit drag guard must listen before pragmatic-drag-and-drop loads (lib/dragfix.ts).
import "./lib/dragfix";
import { mount } from "svelte";
import "./styles/tokens.css";
import App from "./App.svelte";
import { catchUncaught } from "./lib/errors.svelte";

// Before anything else runs, so no failure goes unseen.
catchUncaught();

mount(App, { target: document.getElementById("app")! });
