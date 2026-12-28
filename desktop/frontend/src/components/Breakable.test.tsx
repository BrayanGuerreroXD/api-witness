import { cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Breakable } from "./Breakable";

afterEach(cleanup);

describe("Breakable", () => {
  it("keeps the text and offers breaks after folders", () => {
    const { container } = render(<Breakable text="src/main/App.java:3" />);
    expect(container.textContent).toBe("src/main/App.java:3");
    expect(container.querySelectorAll("wbr")).toHaveLength(3);
  });
});
