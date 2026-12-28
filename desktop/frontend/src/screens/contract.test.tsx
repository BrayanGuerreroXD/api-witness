import { cleanup, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { createFakeClient } from "../api/fake";
import { click, clickWhenReady, openProject, type } from "./testing";

afterEach(() => {
  cleanup();
  localStorage.clear();
});

async function openComparison(client = createFakeClient()) {
  await openProject(client);
  click("API");
  await clickWhenReady("Compare with OpenAPI");
  await screen.findByRole("heading", { name: "OpenAPI comparison" });
}

describe("OpenAPI comparison", () => {
  it("shows the three groups with both locations, then forgets the contract", async () => {
    const client = createFakeClient();
    const opened = vi.spyOn(client, "openInEditor");
    await openComparison(client);
    type("OpenAPI file", "openapi.yaml");
    click("Compare");

    const different = await screen.findByRole("region", { name: "Different (1)" });
    expect(within(different).getByText("Differs in required")).toBeTruthy();
    expect(within(different).getByText(/\/components\/schemas\/NewUser/)).toBeTruthy();
    within(different)
      .getByRole("button", { name: /CreateUserRequest\.java:16/ })
      .click();
    expect(opened).toHaveBeenCalledWith(expect.anything(), expect.stringMatching(/java$/), 16);
    expect(screen.getByRole("region", { name: "Only in code (1)" })).toBeTruthy();
    expect(screen.getByRole("region", { name: "Only in the contract (1)" })).toBeTruthy();

    click("Remove contract");
    await vi.waitFor(() =>
      expect(screen.queryByRole("region", { name: "Different (1)" })).toBeNull(),
    );
  });

  it("reports a file that is not a contract", async () => {
    await openComparison();
    click("Choose file");
    await screen.findByRole("region", { name: "Different (1)" });
    type("OpenAPI file", "notes.txt");
    click("Compare");
    expect((await screen.findByRole("alert")).textContent).toContain("OpenAPI 3.0 or 3.1");
  });

  it("returns to the operations", async () => {
    await openComparison();
    click("Back to the operations");
    expect(await screen.findByRole("searchbox")).toBeTruthy();
  });
});

describe("OpenAPI base path", () => {
  it("offers a base path and applies it only when asked", async () => {
    await openComparison();
    type("OpenAPI file", "unprefixed.yaml");
    click("Compare");
    expect(await screen.findByText(/0 in both, 5 only in code/)).toBeTruthy();
    click("Compare adding /api");
    expect(await screen.findByText(/5 in both, 0 only in code/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Compare adding /api" })).toBeNull();
  });
});
