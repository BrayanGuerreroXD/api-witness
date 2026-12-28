import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Marks } from "./Marks";

afterEach(cleanup);

const observation = {
  result: "confirmed",
  run_id: "r",
  step_id: "s",
  environment: "local",
  at: "2026-12-27T14:03:11Z",
} as const;

describe("Marks", () => {
  it("renders nothing for a fact without marks", () => {
    const { container } = render(<Marks fact={{ stale: false }} />);
    expect(container.textContent).toBe("");
  });

  it("TestAC_KM_8_names the environment and date of an observation", () => {
    render(<Marks fact={{ stale: false, observation }} />);
    expect(screen.getByText("Confirmed in local, 27 Dec 14:03")).toBeDefined();
  });

  it("shows contradiction, staleness and conflict together", () => {
    const fact = {
      stale: true,
      conflicts: ["a"],
      observation: { ...observation, result: "contradicted" as const },
    };
    render(<Marks fact={fact} />);
    expect(screen.getByText(/Contradicted in local/)).toBeDefined();
    expect(screen.getByText("Stale")).toBeDefined();
    expect(screen.getByText("1 conflict")).toBeDefined();
  });
});
