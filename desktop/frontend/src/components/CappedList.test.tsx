import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { CappedList } from "./CappedList";

afterEach(cleanup);

describe("CappedList", () => {
  it("shows twenty more on each request until all are shown", () => {
    const items = Array.from({ length: 45 }, (_, i) => i);
    render(
      <CappedList
        items={items}
        render={(i) => <li key={i}>item {i}</li>}
        more={(n) => `More (${n})`}
      />,
    );
    expect(screen.getAllByRole("listitem")).toHaveLength(20);
    fireEvent.click(screen.getByRole("button", { name: "More (25)" }));
    fireEvent.click(screen.getByRole("button", { name: "More (5)" }));
    expect(screen.getAllByRole("listitem")).toHaveLength(45);
    expect(screen.queryByRole("button")).toBeNull();
  });
});
