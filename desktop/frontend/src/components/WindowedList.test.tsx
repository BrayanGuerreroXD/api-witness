import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it } from "vitest";
import { WindowedList } from "./WindowedList";

afterEach(cleanup);

const many = Array.from({ length: 5000 }, (_, i) => `scenario-${i}`);

function Harness() {
  const [current, setCurrent] = useState<string>();
  return (
    <WindowedList
      label="Scenarios"
      items={many}
      keyOf={(s) => s}
      current={current}
      onSelect={setCurrent}
      rowRem={3}
    >
      {(s) => <span>{s}</span>}
    </WindowedList>
  );
}

describe("WindowedList", () => {
  it("builds only the visible rows of 5000 and takes one Tab stop", () => {
    render(<Harness />);
    const rows = screen.getAllByRole("button");
    expect(rows.length).toBeLessThan(50);
    expect(rows.filter((r) => r.tabIndex === 0)).toHaveLength(1);
  });

  it("moves with the arrows, Home and End, and the focus follows", () => {
    render(<Harness />);
    const list = screen.getByRole("list", { name: "Scenarios" });
    fireEvent.keyDown(list, { key: "ArrowDown" });
    expect(document.activeElement?.textContent).toBe("scenario-1");
    fireEvent.keyDown(list, { key: "End" });
    expect(document.activeElement?.textContent).toBe("scenario-4999");
    fireEvent.keyDown(list, { key: "Home" });
    expect(document.activeElement?.textContent).toBe("scenario-0");
  });
});
