import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { type Status, StatusBadge } from "./StatusBadge";

afterEach(cleanup);

describe("StatusBadge", () => {
  it.each<[Status, string]>([
    ["passed", "Passed"],
    ["assertion_failed", "Assertion failed"],
    ["blocked", "Blocked"],
    ["skipped", "Skipped"],
    ["draft", "Draft"],
    ["needs_approval", "Needs approval"],
  ])("shows %s as icon and text", (status, text) => {
    render(<StatusBadge status={status} />);
    expect(screen.getByText(text).querySelector("svg")).not.toBeNull();
  });
});
