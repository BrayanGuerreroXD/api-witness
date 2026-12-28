import { describe, expect, it } from "vitest";
import { formatTime } from "./format";

describe("formatTime", () => {
  it("shows the local time of the person, not UTC", () => {
    const at = new Date(2026, 11, 27, 9, 3); // built from local parts
    expect(formatTime(at.toISOString())).toBe("27 Dec 09:03");
  });
});
