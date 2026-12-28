import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { History } from "lucide-react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { EmptyState } from "./EmptyState";

afterEach(cleanup);

describe("EmptyState", () => {
  it("names the next action and runs it", () => {
    const run = vi.fn();
    const action = { label: "Open Scenarios", run };
    render(<EmptyState icon={History} title="No runs" text="Run one." action={action} />);
    fireEvent.click(screen.getByRole("button", { name: "Open Scenarios" }));
    expect(run).toHaveBeenCalledOnce();
  });
});
