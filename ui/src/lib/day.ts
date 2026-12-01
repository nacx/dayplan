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

export function addDays(d: Date, n: number): Date {
  const out = new Date(d);
  out.setDate(out.getDate() + n);
  return out;
}
