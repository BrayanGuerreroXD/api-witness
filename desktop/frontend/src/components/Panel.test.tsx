import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Panel } from "./Panel";

afterEach(cleanup);

function open(side: "left" | "right") {
  render(
    <Panel title="List" side={side} initialWidth={260} minWidth={200} maxWidth={300}>
      content
    </Panel>,
  );
  const handle = screen.getByRole("separator", { name: "Resize List" });
  const width = () => screen.getByRole("region", { name: "List" }).style.width;
  return { handle, width };
}

describe("Panel", () => {
  it.each([
    ["left", "ArrowRight", "276px"],
    ["right", "ArrowLeft", "276px"],
    ["left", "ArrowLeft", "244px"],
    ["left", "Home", "200px"],
    ["left", "End", "300px"],
  ] as const)("on the %s, %s sets %s", (side, key, want) => {
    const { handle, width } = open(side);
    fireEvent.keyDown(handle, { key });
    expect(width()).toBe(want);
    expect(handle.getAttribute("aria-valuenow")).toBe(want.replace("px", ""));
  });

  it("follows the pointer within its limits", () => {
    const { handle, width } = open("left");
    fireEvent(handle, new MouseEvent("pointerdown", { bubbles: true, clientX: 100 }));
    fireEvent(handle, new MouseEvent("pointermove", { bubbles: true, clientX: 500 }));
    expect(width()).toBe("300px");
    fireEvent(handle, new MouseEvent("pointerup", { bubbles: true }));
    fireEvent(handle, new MouseEvent("pointermove", { bubbles: true, clientX: 0 }));
    expect(width()).toBe("300px");
  });
});
