import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { fixtureWorkspace } from "../fixtures";
import { FactTable } from "./FactTable";

afterEach(cleanup);

const create = fixtureWorkspace.operations.find((o) => o.id === "POST /api/users");

describe("FactTable", () => {
  it("shows each fact with its label and marks, and selects it", () => {
    const onSelect = vi.fn();
    const facts = create?.outcomes ?? [];
    render(
      <FactTable caption="Outcomes" facts={facts} selected={facts[0]?.id} onSelect={onSelect} />,
    );
    expect(screen.getByRole("table", { name: "Outcomes" })).toBeDefined();
    expect(screen.getByText("throws DuplicateEmailException")).toBeDefined();
    expect(screen.getByText("Derived")).toBeDefined();
    expect(screen.getByText(/Contradicted in local/)).toBeDefined();
    expect(screen.getByRole("button", { name: "201" }).getAttribute("aria-pressed")).toBe("true");
    fireEvent.click(screen.getByRole("button", { name: "409" }));
    expect(onSelect).toHaveBeenCalledWith(facts[2]);
  });
});
