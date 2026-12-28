import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type { Label } from "../api/types";
import { EvidenceLabel } from "./EvidenceLabel";

afterEach(cleanup);

const labels: Label[] = [
  "Declared",
  "Derived",
  "Framework rule",
  "Traced by agent",
  "Needs review",
  "User limit",
];

describe("EvidenceLabel", () => {
  it("TestAC_DK_5_gives each label its own icon and text", () => {
    const icons = labels.map((label) => {
      const { unmount } = render(<EvidenceLabel label={label} />);
      const icon = screen.getByText(label).querySelector("svg")?.innerHTML;
      unmount();
      return icon;
    });
    expect(icons.every(Boolean)).toBe(true);
    expect(new Set(icons).size).toBe(labels.length);
  });
});
