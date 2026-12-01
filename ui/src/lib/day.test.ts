import { describe, expect, it } from "vitest";
import { addDays, dayKey, toPbDate } from "./day";

describe("day helpers", () => {
  it("formats and adds days across month boundaries", () => {
    const d = new Date(2026, 11, 31);
    expect(dayKey(toPbDate(d))).toBe("2026-12-31");
    expect(dayKey(toPbDate(addDays(d, 1)))).toBe("2027-01-01");
    expect(dayKey(undefined)).toBe("");
  });
});
