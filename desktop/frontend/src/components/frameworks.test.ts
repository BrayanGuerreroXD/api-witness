import { describe, expect, it } from "vitest";
import { groupFrameworks } from "./frameworks";

describe("groupFrameworks", () => {
  it("shows a framework of several modules once", () => {
    const spring = { name: "spring-mvc", version: "3.5.14" };
    const groups = groupFrameworks([spring, { ...spring, module: "admin" }, { name: "other" }]);
    expect(groups.map((g) => [g.label, g.detections.length])).toEqual([
      ["spring-mvc 3.5.14", 2],
      ["other", 1],
    ]);
  });
});
