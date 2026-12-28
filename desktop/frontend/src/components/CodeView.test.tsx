import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { CodeView } from "./CodeView";

afterEach(cleanup);

describe("CodeView", () => {
  it("TestAC_DK_7_shows markup as text and never as elements", () => {
    const text = '<script>window.ran = true</script><img src=x onerror="alert(1)">';
    const { container } = render(<CodeView text={text} label="Response" language="json" />);
    expect(container.textContent).toContain("<script>");
    expect(container.querySelector("script, img[src='x']")).toBeNull();
  });

  it("is read-only and named", () => {
    render(<CodeView text="a" label="Source of A.java" />);
    const box = screen.getByRole("textbox", { name: "Source of A.java" });
    expect(box.getAttribute("contenteditable")).toBe("false");
    expect(box.getAttribute("aria-readonly")).toBe("true");
  });

  it("numbers from the first line of the excerpt and marks the cited lines", () => {
    const { container } = render(
      <CodeView text={"a\nb\nc"} label="x" firstLine={10} highlight={{ from: 11, to: 11 }} />,
    );
    expect([...container.querySelectorAll(".cm-cited")].map((l) => l.textContent)).toEqual(["b"]);
    expect(container.querySelector(".cm-gutters")?.textContent).toContain("12");
  });
});
