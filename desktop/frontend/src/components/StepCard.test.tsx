import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { fixtureWorkspace } from "../fixtures";
import { assertionText } from "./assertion";
import { StepCard } from "./StepCard";

afterEach(cleanup);

const step = fixtureWorkspace.scenarios[0]?.scenario.steps[0];

describe("StepCard", () => {
  it("shows the request, the variable link, labels and issues", () => {
    const onSelect = vi.fn();
    render(
      <StepCard
        index={1}
        step={step as NonNullable<typeof step>}
        labels={["Declared", "Needs review"]}
        issues={[{ severity: "warning", code: "x", message: "Check this." }]}
        uses={[{ name: "token", step: "sign-in" }]}
        usedBy={[{ name: "userId", step: "fetch-user" }]}
        onSelect={onSelect}
      />,
    );
    expect(screen.getByRole("article", { name: "1. create-user" })).toBeDefined();
    expect(screen.getByText("userId = body.id")).toBeDefined();
    expect(screen.getByText("used by fetch-user")).toBeDefined();
    expect(screen.getByText("uses token from sign-in")).toBeDefined();
    expect(screen.getByText("Needs review")).toBeDefined();
    expect(screen.getByText("Check this.")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "body id exists" }));
    expect(onSelect).toHaveBeenCalledWith(1);
  });

  it.each([
    [{ status: 201 }, "status is 201"],
    [{ body: "id", exists: false }, "body id is absent"],
    [{ body: "role", in: ["A", "B"] }, "body role is one of A, B"],
    [{ body: "name", equals: null }, "body name equals null"],
    [{ body: "id", type: "integer" }, "body id is integer"],
    [{ header: "Location" }, "header Location is present"],
    [{ max_ms: 500 }, "answers within 500 ms"],
  ])("words %o", (assertion, want) => {
    expect(assertionText(assertion)).toBe(want);
  });
});
