import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it } from "vitest";
import { OperationList, type OperationRow } from "./OperationList";

afterEach(cleanup);

const many: OperationRow[] = Array.from({ length: 1000 }, (_, i) => ({
  id: `GET /api/items/${i}`,
  method: "GET",
  path: `/api/items/${i}`,
  gaps: i === 3 ? 2 : 0,
}));

function Harness() {
  const [selected, setSelected] = useState<string>();
  return <OperationList operations={many} selected={selected} onSelect={setSelected} />;
}

const current = () => screen.getByRole("option", { selected: true }).getAttribute("title");

describe("OperationList", () => {
  it("TestAC_DK_6_builds only the visible rows of 1000 operations", () => {
    render(<Harness />);
    expect(screen.getAllByRole("option").length).toBeLessThan(50);
    expect(screen.getByText("1000 of 1000 operations · 2 gaps on operations")).toBeDefined();
  });

  it("TestAC_DK_5_moves the selection with the keyboard", () => {
    render(<Harness />);
    const list = screen.getByRole("listbox", { name: "Operations" });
    fireEvent.keyDown(screen.getByRole("searchbox"), { key: "ArrowDown" });
    expect(current()).toBe("GET /api/items/0");
    fireEvent.keyDown(list, { key: "ArrowDown" });
    expect(current()).toBe("GET /api/items/1");
    fireEvent.keyDown(list, { key: "End" });
    expect(current()).toBe("GET /api/items/999");
    expect(list.getAttribute("aria-activedescendant")).toBe(
      screen.getByRole("option", { selected: true }).id,
    );
    fireEvent.keyDown(list, { key: "Home" });
    expect(current()).toBe("GET /api/items/0");
  });

  it("filters by method and path and keeps the gap count of the whole project", () => {
    render(<Harness />);
    fireEvent.change(screen.getByRole("searchbox"), { target: { value: "items/99" } });
    expect(screen.getByText("11 of 1000 operations · 2 gaps on operations")).toBeDefined();
    fireEvent.change(screen.getByRole("searchbox"), { target: { value: "nothing" } });
    expect(screen.getByText("No operation matches the filter.")).toBeDefined();
  });
});
