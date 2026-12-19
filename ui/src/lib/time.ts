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

// Times of day for reminders: labels, the picker's quick choices, and combining a picked day
// with a typed time. All in local time.
import { addDays, isSameDay } from "./day";

/** The hour "tomorrow" choices use; mirror of domain.TomorrowMorning. Change both together. */
export const TOMORROW_MORNING = 9;

const HOUR_MS = 60 * 60_000;

/** How far ahead a reminder is "soon": its chip takes the accent. */
const SOON_MS = HOUR_MS;

/** Up to this many days ahead a reminder's label names the weekday rather than the date. */
const WEEKDAY_DAYS = 6;

/** One of the picker's quick choices. */
export type QuickChoice = { key: "hour" | "later" | "tomorrow" | "week"; label: string; at: Date };

/** From this hour on, "Later today" isn't offered: it would be too close, or past. */
const LATER_UNTIL = 17;

/** The hour "Later today" reminds at. */
const LATER_HOUR = 18;

/**
 * The quick choices at now, in order: in an hour (to the minute), later today at 18:00 (only
 * before 17:00), tomorrow at 09:00 and next week, the next Monday at 09:00 (a week later on a
 * Monday).
 */
export function quickChoices(now: Date): QuickChoice[] {
  const at = (days: number, hour: number) =>
    new Date(now.getFullYear(), now.getMonth(), now.getDate() + days, hour);
  const hour = new Date(now.getTime() + HOUR_MS);
  hour.setSeconds(0, 0);
  const choices: QuickChoice[] = [{ key: "hour", label: "In 1 hour", at: hour }];
  if (now.getHours() < LATER_UNTIL) {
    choices.push({ key: "later", label: "Later today", at: at(0, LATER_HOUR) });
  }
  choices.push({ key: "tomorrow", label: "Tomorrow", at: at(1, TOMORROW_MORNING) });
  // getDay is 0 on Sunday: Monday is 1 day away then, and 7 on a Monday.
  const toMonday = (8 - now.getDay()) % 7 || 7;
  choices.push({ key: "week", label: "Next week", at: at(toMonday, TOMORROW_MORNING) });
  return choices;
}

/**
 * A time of day, "09:00" (locale, 2-digit), always on a 24-hour clock like the notification's
 * "Was due 09:00" (notify.Body).
 */
export function shortTime(d: Date): string {
  return d.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit", hourCycle: "h23" });
}

/**
 * A reminder's chip label seen on today: "15:00" today, "Tue 09:00" in the next six days,
 * "Dec 8, 09:00" otherwise (later, or a past day).
 */
export function reminderLabel(at: Date, today: Date): string {
  const time = shortTime(at);
  if (isSameDay(at, today)) return time;
  for (let n = 1; n <= WEEKDAY_DAYS; n++) {
    if (isSameDay(at, addDays(today, n))) {
      return `${at.toLocaleDateString(undefined, { weekday: "short" })} ${time}`;
    }
  }
  return `${at.toLocaleDateString(undefined, { month: "short", day: "numeric" })}, ${time}`;
}

/** A reminder's full date and time, "Tue, Dec 8 at 09:00" (the chip's name, the expanded row). */
export function reminderWhen(at: Date): string {
  const day = at.toLocaleDateString(undefined, {
    weekday: "short",
    month: "short",
    day: "numeric",
  });
  return `${day} at ${shortTime(at)}`;
}

/** Whether at is within the next hour of now. */
export function isSoon(at: Date, now: Date): boolean {
  const ms = at.getTime() - now.getTime();
  return ms > 0 && ms <= SOON_MS;
}

/** The local instant of day at "HH:MM"; an invalid date when hhmm isn't a time. */
export function combine(day: Date, hhmm: string): Date {
  const m = /^(\d{2}):(\d{2})$/.exec(hhmm);
  const [h, min] = m ? [Number(m[1]), Number(m[2])] : [NaN, NaN];
  if (!(h < 24 && min < 60)) return new Date(NaN);
  return new Date(day.getFullYear(), day.getMonth(), day.getDate(), h, min);
}

/** The time of day of d as "HH:MM", the value of a time field. */
export function hhmm(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/**
 * The time of day hhmm ("HH:MM") moved by minutes, around the clock: "23:50" + 15 is "00:05".
 * Anything that isn't a time stays as it is.
 */
export function addMinutes(time: string, minutes: number): string {
  const t = combine(new Date(2000, 0, 1), time);
  if (Number.isNaN(t.getTime())) return time;
  const day = 24 * 60;
  const total = (((t.getHours() * 60 + t.getMinutes() + minutes) % day) + day) % day;
  return hhmm(new Date(2000, 0, 1, Math.floor(total / 60), total % 60));
}

/**
 * The time typed in a time field as "HH:MM", on a 24-hour clock: "9", "09", "9:30", "0930",
 * "930" and "09:30" all read; null when it isn't a time of day ("24:00", "9:75", "abc").
 */
export function parseTime(text: string): string | null {
  const t = text.trim();
  const m = /^(\d{1,2})(?::?(\d{2}))?$/.exec(t) ?? /^(\d{1,2}):(\d{1,2})$/.exec(t);
  if (!m) return null;
  const h = Number(m[1]);
  const min = Number(m[2] ?? 0);
  if (h > 23 || min > 59) return null;
  return hhmm(new Date(2000, 0, 1, h, min));
}

/** A part of a time field: the hour ("HH") or the minute ("MM"). */
export type TimePart = "hour" | "minute";

/**
 * The time hhmm ("HH:MM") with one part stepped by `by`, wrapping within the part like a native
 * time field: the hour around 00–23, the minute around 00–59 without carrying into the hour.
 * Anything that isn't a time stays as it is.
 */
export function stepTime(time: string, part: TimePart, by: number): string {
  const t = combine(new Date(2000, 0, 1), time);
  if (Number.isNaN(t.getTime())) return time;
  const wrap = (n: number, size: number) => ((n % size) + size) % size;
  const h = part === "hour" ? wrap(t.getHours() + by, 24) : t.getHours();
  const min = part === "minute" ? wrap(t.getMinutes() + by, 60) : t.getMinutes();
  return hhmm(new Date(2000, 0, 1, h, min));
}

/**
 * How long ago `then` was, for a status line: "just now" under a minute, "5 min ago", "3 h ago",
 * then "2 days ago". A time in the future (clock skew) reads "just now".
 */
export function relativeTime(then: Date, now: Date): string {
  const minutes = Math.floor((now.getTime() - then.getTime()) / 60_000);
  if (minutes < 1) return "just now";
  if (minutes < 60) return `${minutes} min ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours} h ago`;
  const days = Math.floor(hours / 24);
  return days === 1 ? "1 day ago" : `${days} days ago`;
}
