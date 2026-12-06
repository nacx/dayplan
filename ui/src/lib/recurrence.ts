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

// Cadences of repeating series: the UI's rule type, its mapping to the API's Recurrence and the
// short labels rows and the repeat popover show. The cadence math (the next occurrence) stays in
// the core (domain.Series.Next); the UI never predicts occurrences.
import { create } from "@bufbuild/protobuf";
import { DayOfWeek } from "../gen/google/type/dayofweek_pb";
import { RecurrenceSchema, type Recurrence } from "../gen/dayplan/v1/planner_pb";

/** The repeat glyph: compact rows show it alone, full rows before the cadence text. */
export const REPEAT_GLYPH = "↻";

/** A cadence, one kind per Recurrence oneof case, with the fields that kind uses. */
export type Rule =
  | { kind: "daily" }
  | { kind: "weekdays" }
  | { kind: "weekly"; days: DayOfWeek[] } // MONDAY..SUNDAY, at least one
  | { kind: "everyNDays"; n: number } // 1..365
  | { kind: "everyNWeeks"; n: number } // 1..52
  | { kind: "monthly"; day: number }; // 1..31

/** The kinds of cadence, in the popover's order. */
export type CadenceKind = Rule["kind"];

/** Short day names, by DayOfWeek. */
const DAY_NAMES: Partial<Record<DayOfWeek, string>> = {
  [DayOfWeek.MONDAY]: "Mon",
  [DayOfWeek.TUESDAY]: "Tue",
  [DayOfWeek.WEDNESDAY]: "Wed",
  [DayOfWeek.THURSDAY]: "Thu",
  [DayOfWeek.FRIDAY]: "Fri",
  [DayOfWeek.SATURDAY]: "Sat",
  [DayOfWeek.SUNDAY]: "Sun",
};

/** The days of a weekly rule as the core lists them: Monday to Sunday, each once, known only. */
function weekDays(days: DayOfWeek[]): DayOfWeek[] {
  return [...new Set(days)].filter((d) => DAY_NAMES[d]).sort((a, b) => a - b);
}

/**
 * The cadence without the glyph ("daily", "weekdays", "Mon Thu", "every 3d", "every 2w",
 * "monthly 15"), for accessible names ("Repeat: daily") and next to the glyph's icon.
 */
export function cadenceText(rule: Rule): string {
  switch (rule.kind) {
    case "daily":
      return "daily";
    case "weekdays":
      return "weekdays";
    case "weekly":
      return weekDays(rule.days)
        .map((d) => DAY_NAMES[d])
        .join(" ");
    case "everyNDays":
      return `every ${rule.n}d`;
    case "everyNWeeks":
      return `every ${rule.n}w`;
    case "monthly":
      return `monthly ${rule.day}`;
  }
}

/** The cadence with the glyph: "↻ daily", "↻ Mon Thu", "↻ every 3d", … */
export function cadenceLabel(rule: Rule): string {
  return `${REPEAT_GLYPH} ${cadenceText(rule)}`;
}

/** The API's Recurrence for a rule; weekly days go Monday to Sunday, as the core answers. */
export function ruleToProto(rule: Rule): Recurrence {
  switch (rule.kind) {
    case "daily":
    case "weekdays":
      return create(RecurrenceSchema, { cadence: { case: rule.kind, value: {} } });
    case "weekly":
      return create(RecurrenceSchema, {
        cadence: { case: "weekly", value: { days: weekDays(rule.days) } },
      });
    case "everyNDays":
    case "everyNWeeks":
      return create(RecurrenceSchema, { cadence: { case: rule.kind, value: { n: rule.n } } });
    case "monthly":
      return create(RecurrenceSchema, {
        cadence: { case: "monthly", value: { dayOfMonth: rule.day } },
      });
  }
}

/** The rule of an API Recurrence; undefined when it has none (no cadence set). */
export function ruleFromProto(r: Recurrence | undefined): Rule | undefined {
  const c = r?.cadence;
  switch (c?.case) {
    case "daily":
    case "weekdays":
      return { kind: c.case };
    case "weekly":
      return { kind: "weekly", days: weekDays(c.value.days) };
    case "everyNDays":
    case "everyNWeeks":
      return { kind: c.case, n: c.value.n };
    case "monthly":
      return { kind: "monthly", day: c.value.dayOfMonth };
    default:
      return undefined;
  }
}
