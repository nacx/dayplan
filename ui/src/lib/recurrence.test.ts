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
import { RecurrenceSchema } from "../gen/dayplan/v1/planner_pb";
import { DayOfWeek } from "../gen/google/type/dayofweek_pb";
import { cadenceLabel, cadenceText, ruleFromProto, ruleToProto, type Rule } from "./recurrence";

const { MONDAY, TUESDAY, THURSDAY, SATURDAY, SUNDAY } = DayOfWeek;

describe("cadenceLabel", () => {
  it.each<[Rule, string]>([
    [{ kind: "daily" }, "↻ daily"],
    [{ kind: "weekdays" }, "↻ weekdays"],
    [{ kind: "weekly", days: [MONDAY, THURSDAY] }, "↻ Mon Thu"],
    [{ kind: "weekly", days: [SUNDAY, THURSDAY, MONDAY, THURSDAY] }, "↻ Mon Thu Sun"],
    [{ kind: "weekly", days: [SATURDAY] }, "↻ Sat"],
    [{ kind: "everyNDays", n: 3 }, "↻ every 3d"],
    [{ kind: "everyNWeeks", n: 2 }, "↻ every 2w"],
    [{ kind: "monthly", day: 15 }, "↻ monthly 15"],
  ])("labels %o as %s", (rule, label) => {
    expect(cadenceLabel(rule)).toBe(label);
    expect(cadenceText(rule)).toBe(label.slice(2)); // without the glyph
  });
});

describe("ruleToProto / ruleFromProto", () => {
  it.each<Rule>([
    { kind: "daily" },
    { kind: "weekdays" },
    { kind: "weekly", days: [MONDAY, TUESDAY, SUNDAY] },
    { kind: "everyNDays", n: 365 },
    { kind: "everyNWeeks", n: 1 },
    { kind: "monthly", day: 31 },
  ])("round-trips %o", (rule) => {
    expect(ruleFromProto(ruleToProto(rule))).toEqual(rule);
  });

  it("maps each kind onto its oneof case and fields", () => {
    expect(ruleToProto({ kind: "everyNDays", n: 3 }).cadence).toMatchObject({
      case: "everyNDays",
      value: { n: 3 },
    });
    expect(ruleToProto({ kind: "monthly", day: 15 }).cadence).toMatchObject({
      case: "monthly",
      value: { dayOfMonth: 15 },
    });
  });

  it("lists weekly days Monday to Sunday, each once, as the core answers", () => {
    const r = ruleToProto({ kind: "weekly", days: [SUNDAY, THURSDAY, MONDAY, THURSDAY] });
    expect(r.cadence).toMatchObject({
      case: "weekly",
      value: { days: [MONDAY, THURSDAY, SUNDAY] },
    });
  });

  it("has no rule for a recurrence without a cadence", () => {
    expect(ruleFromProto(undefined)).toBeUndefined();
    expect(ruleFromProto(create(RecurrenceSchema))).toBeUndefined();
  });
});
