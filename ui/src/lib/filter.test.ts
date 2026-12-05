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

import { create } from "@bufbuild/protobuf";
import { describe, expect, it } from "vitest";
import { TaskSchema } from "../gen/dayplan/v1/planner_pb";
import { Filter } from "./filter.svelte";

const task = (title: string, notes = "") => create(TaskSchema, { id: title, title, notes });

describe("Filter", () => {
  it("has no query until it filters", () => {
    const filter = new Filter();
    filter.draft = "Milk";
    expect(filter.query).toBe("");
    expect(filter.matches(task("Bread"))).toBe(true);
  });

  it.each([
    ["  Milk ", "milk"],
    ["MILK", "milk"],
    ["   ", ""],
    ["buy milk", "buy milk"],
  ])("reads %j as the query %j", (draft, query) => {
    const filter = new Filter();
    filter.filtering = true;
    filter.draft = draft;
    expect(filter.query).toBe(query);
  });

  it.each([
    ["milk", task("Buy Milk"), true],
    ["milk", task("Bread", "and some MILK too"), true],
    ["milk", task("Bread", "eggs"), false],
    ["  ", task("Bread"), true],
    ["", task("Bread"), true],
  ])("with %j, matches is %j for %o", (draft, t, want) => {
    const filter = new Filter();
    filter.filtering = true;
    filter.draft = draft;
    expect(filter.matches(t)).toBe(want);
  });

  it("matches can be passed on its own", () => {
    const filter = new Filter();
    filter.open();
    filter.draft = "a";
    expect([task("a"), task("b")].filter(filter.matches).map((t) => t.title)).toEqual(["a"]);
  });

  it("open starts an empty filter; clear stops it", () => {
    const filter = new Filter();
    filter.draft = "Draft task";
    filter.open();
    expect(filter.filtering).toBe(true);
    expect(filter.draft).toBe("");
    filter.draft = "x";
    expect(filter.query).toBe("x");
    filter.clear();
    expect(filter.filtering).toBe(false);
    expect(filter.draft).toBe("");
    expect(filter.query).toBe("");
  });
});
