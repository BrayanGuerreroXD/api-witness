import { cleanup, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { fixtureWorkspace } from "../fixtures";
import { variableLinks } from "./links";
import { clickWhenReady, openOperation, openProject, summary } from "./testing";

afterEach(() => {
  cleanup();
  localStorage.clear();
});

describe("screens", () => {
  it("TestAC_DK_7_shows operations together with gaps", async () => {
    await openProject();
    expect(screen.getByText(summary)).toBeDefined();
  });

  it("TestAC_DK_2_shows the evidence of a selected fact", async () => {
    await openProject();
    await openOperation("POST /api/users");
    await clickWhenReady("409");
    expect(screen.getByText(/UserService\.java:31-33$/)).toBeDefined();
    expect(screen.getByText(/ApiExceptionHandler\.java:12-13$/)).toBeDefined();
  });

  it("links a variable only to an earlier step", () => {
    const links = variableLinks(fixtureWorkspace.scenarios[0]?.scenario.steps ?? []);
    expect(links[0]?.usedBy.map((l) => l.step)).toEqual(["fetch-user", "delete-user"]);
  });
});
