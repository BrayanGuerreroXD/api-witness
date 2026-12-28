import { cleanup, fireEvent, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { fixtureWorkspace } from "../fixtures";
import { variableLinks } from "./links";
import { click, clickWhenReady, openOperation, openProject, summary } from "./testing";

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

  it("shows a scenario as steps and as its file", async () => {
    await openProject();
    click("Scenarios");
    expect(screen.getByRole("article", { name: "1. create-user" })).toBeDefined();
    expect(screen.getAllByText("uses userId from create-user")).toHaveLength(2);
    click("YAML");
    expect(await screen.findByRole("textbox", { name: "Scenario file" })).toBeDefined();
    click(/Reject a duplicate email/);
    click("Approve draft");
    expect(screen.getByText("Approve draft: not connected in the prototype.")).toBeDefined();
  });

  it("opens a run on its failure, with diagnosis and evidence", async () => {
    await openProject();
    click("Runs");
    expect(screen.getByRole("region", { name: "Diagnosis" })).toBeDefined();
    expect(screen.getByText(/UserService\.java:31-33$/)).toBeDefined();
  });

  it("approves a run only after the code is typed", async () => {
    await openProject();
    click(/^Approvals/);
    const approve = screen.getByRole("button", { name: "Approve run" });
    expect((approve as HTMLButtonElement).disabled).toBe(true);
    fireEvent.change(screen.getByLabelText("Type K7Q2 to approve"), { target: { value: "k7q2" } });
    fireEvent.click(approve);
    expect(screen.getByText("No run is waiting for approval.")).toBeDefined();
  });

  it("links a variable only to an earlier step", () => {
    const links = variableLinks(fixtureWorkspace.scenarios[0]?.scenario.steps ?? []);
    expect(links[0]?.usedBy.map((l) => l.step)).toEqual(["fetch-user", "delete-user"]);
  });
});
