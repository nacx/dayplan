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

// Calendar-day helpers. Days are plain dates without time zone, as in the API.
import { create } from "@bufbuild/protobuf";
import { DateSchema, type Date as PbDate } from "../gen/google/type/date_pb";

export function toPbDate(d: Date): PbDate {
  return create(DateSchema, { year: d.getFullYear(), month: d.getMonth() + 1, day: d.getDate() });
}

export function dayKey(d: PbDate | undefined): string {
  if (!d) return "";
  const p = (n: number, w = 2) => String(n).padStart(w, "0");
  return `${p(d.year, 4)}-${p(d.month)}-${p(d.day)}`;
}

/** The local midnight of day `key` ("2026-12-01", as dayKey writes it); undefined if it isn't one. */
export function fromDayKey(key: string): Date | undefined {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(key);
  if (!m) return undefined;
  const d = new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
  return dayKey(toPbDate(d)) === key ? d : undefined;
}

/** The day as "Thu, Dec 3", in the user's locale. */
export function shortDay(d: PbDate): string {
  return new Date(d.year, d.month - 1, d.day).toLocaleDateString(undefined, {
    weekday: "short",
    month: "short",
    day: "numeric",
  });
}

/** Day `d` as "Thu, Dec 3", or "" when it is the `viewed` day (or there is no day). */
export function otherDayLabel(d: PbDate | undefined, viewed: Date): string {
  return !d || dayKey(d) === dayKey(toPbDate(viewed)) ? "" : shortDay(d);
}

export function addDays(d: Date, n: number): Date {
  const out = new Date(d);
  out.setDate(out.getDate() + n);
  return out;
}

/** Whether two times fall on the same local calendar day. */
export function isSameDay(a: Date, b: Date): boolean {
  return (
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate()
  );
}

/** Milliseconds from `now` to the next local midnight (days can be 23 or 25 hours long). */
export function msUntilNextDay(now: Date): number {
  const next = new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1);
  return next.getTime() - now.getTime();
}

/** The Monday on or before `d`: weeks start on Monday. */
export function startOfWeek(d: Date): Date {
  return addDays(d, -((d.getDay() + 6) % 7));
}

/** `d` moved `n` months, on the same day of the month, clamped to the month's last day. */
export function addMonths(d: Date, n: number): Date {
  const out = new Date(d);
  const last = new Date(d.getFullYear(), d.getMonth() + n + 1, 0).getDate();
  out.setFullYear(d.getFullYear(), d.getMonth() + n, Math.min(d.getDate(), last));
  return out;
}

/** The seven days, Monday to Sunday, of `d`'s week. */
export function weekDays(d: Date): Date[] {
  const monday = startOfWeek(d);
  return Array.from({ length: 7 }, (_, i) => addDays(monday, i));
}

/** The month grid of `d`'s month: the Monday on or before the 1st to the Sunday on or after the
 *  last day, 28–42 days. */
export function monthGrid(d: Date): Date[] {
  const first = startOfWeek(new Date(d.getFullYear(), d.getMonth(), 1));
  const last = addDays(startOfWeek(new Date(d.getFullYear(), d.getMonth() + 1, 0)), 6);
  const out: Date[] = [];
  for (let day = first; !isSameDay(day, last); day = addDays(day, 1)) out.push(day);
  out.push(last);
  return out;
}

/** The day as "Tuesday, December 1", in the user's locale (a cell's listbox label). */
export function longDay(d: Date): string {
  return d.toLocaleDateString(undefined, { weekday: "long", month: "long", day: "numeric" });
}

/** `d`'s week as "Nov 30 – Dec 6, 2026", in the user's locale. */
export function weekLabel(d: Date): string {
  const monday = startOfWeek(d);
  return new Intl.DateTimeFormat(undefined, {
    month: "short",
    day: "numeric",
    year: "numeric",
  }).formatRange(monday, addDays(monday, 6));
}

/** `d`'s month as "December 2026", in the user's locale. */
export function monthLabel(d: Date): string {
  return d.toLocaleDateString(undefined, { month: "long", year: "numeric" });
}

/** `d`'s month label split into its parts ("December", " ", "2026"), so the header can set the
 *  year apart; in the locale's order. */
export function monthParts(d: Date): Intl.DateTimeFormatPart[] {
  return new Intl.DateTimeFormat(undefined, { month: "long", year: "numeric" }).formatToParts(d);
}

/** The ISO 8601 week number of `d` (1–53): weeks start Monday, and week 1 holds the year's
 *  first Thursday. */
export function isoWeek(d: Date): number {
  const thursday = addDays(startOfWeek(d), 3);
  const day = Date.UTC(thursday.getFullYear(), thursday.getMonth(), thursday.getDate());
  const jan1 = Date.UTC(thursday.getFullYear(), 0, 1);
  return Math.floor(Math.round((day - jan1) / 86_400_000) / 7) + 1;
}
