import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { App } from "./App";
import { createFakeClient, fakeSystemInfo } from "./api/fake";

afterEach(cleanup);

describe("App", () => {
  it("shows the five sections and the version from the client", async () => {
    render(<App client={createFakeClient()} />);

    const nav = screen.getByRole("navigation", { name: "Sections" });
    const names = within(nav)
      .getAllByRole("button")
      .map((button) => button.textContent);
    expect(names).toEqual(["Overview", "API", "Scenarios", "Runs", "Settings"]);
    expect(await screen.findByText(`Version ${fakeSystemInfo.version}`)).toBeDefined();
  });

  it("says so when the version cannot be read", async () => {
    const client = { ...createFakeClient(), info: () => Promise.reject(new Error("offline")) };
    render(<App client={client} />);

    expect(await screen.findByText("Version unavailable")).toBeDefined();
  });
});
