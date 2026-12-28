import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { createFakeClient } from "../api/fake";
import { click, clickWhenReady, openProject, type } from "./testing";

afterEach(() => {
  cleanup();
  localStorage.clear();
  vi.useRealTimers();
});

const first = "Register a user and fetch it";

async function openScenarios(client = createFakeClient()) {
  await openProject(client);
  click("Scenarios");
  await screen.findByRole("article", { name: "1. create-user" });
  return client;
}

async function edit() {
  const client = await openScenarios();
  click("Edit");
  return client;
}

const value = (label: string) => (screen.getByLabelText(label) as HTMLInputElement).value;
const step = (name: string) => within(screen.getByRole("region", { name }));

describe("scenario editor", () => {
  it("shows steps, variable links, evidence and the file", async () => {
    await openScenarios();
    expect(screen.getAllByText("uses userId from create-user")).toHaveLength(2);
    click("status is 201");
    expect(await screen.findByText(/UserController\.java:49$/)).toBeDefined();
    click("YAML");
    expect(value("Scenario file")).toContain("apiwitness.scenario/v1");
  });

  it("edits with undo and redo, and saves", async () => {
    const client = await edit();
    type("Name", "Renamed");
    expect(screen.getByText("Unsaved changes")).toBeDefined();
    click("Undo");
    expect(value("Name")).toBe(first);
    click("Redo");
    expect(value("Name")).toBe("Renamed");
    click("Save");
    await waitFor(() => expect(screen.queryByText("Unsaved changes")).toBeNull());
    expect(client.state.scenarios[0]?.name).toBe("Renamed");
  });

  it("validates while editing and suggests evidence", async () => {
    await edit();
    const createStep = step("1. create-user");
    fireEvent.change(createStep.getByLabelText("Evidence of assertion 1"), {
      target: { value: "" },
    });
    await clickWhenReady("Use suggested evidence outcome:POST /api/users:success:201");
    await waitFor(() => expect(screen.queryByText("Nothing proves this assertion.")).toBeNull());
    fireEvent.change(createStep.getByLabelText("Expected value of assertion 1"), {
      target: { value: "202" },
    });
    expect(await screen.findByText("the fact says 201")).toBeDefined();
    expect(screen.getByText("1 problem")).toBeDefined();
  });

  it("keeps a number typed into a new equals assertion a number", async () => {
    const client = await edit();
    const createStep = step("1. create-user");
    fireEvent.click(createStep.getByRole("button", { name: "Add assertion" }));
    fireEvent.change(createStep.getByLabelText("Kind of assertion 3"), {
      target: { value: "equals" },
    });
    fireEvent.change(createStep.getByLabelText("Expected value of assertion 3"), {
      target: { value: "200" },
    });
    click("Save");
    await waitFor(() => expect(screen.queryByText("Unsaved changes")).toBeNull());
    expect(client.state.scenarios[0]?.scenario.steps[0]?.assert?.[2]?.equals).toBe(200);
  });

  it("asks before unsaved changes are lost", async () => {
    await edit();
    type("Name", "Half done");
    click("Runs");
    click("Keep editing");
    expect(value("Name")).toBe("Half done");
    click("Runs");
    click("Discard changes");
    expect(await screen.findByRole("region", { name: "Diagnosis" })).toBeDefined();
  });

  it("asks before the window closes with unsaved changes", async () => {
    const client = await edit();
    const quit = vi.spyOn(client, "quit");
    type("Name", "Half done");
    act(() => client.requestClose());
    click("Discard changes");
    expect(quit).toHaveBeenCalled();
  });

  it("shows both versions when the file changes outside (SC-11)", async () => {
    const client = await edit();
    type("Name", "Mine");
    client.editScenario("register-and-fetch-user", "Theirs");
    click("Save");
    const dialog = within(await screen.findByRole("dialog"));
    await waitFor(() => expect(dialog.getAllByRole("textbox")).toHaveLength(2));
    const [disk, mine] = dialog.getAllByRole("textbox");
    expect(disk?.textContent).toContain("Theirs");
    expect(mine?.textContent).toContain("Mine");
    fireEvent.click(dialog.getByRole("button", { name: "Overwrite with my changes" }));
    await waitFor(() => expect(client.state.scenarios[0]?.name).toBe("Mine"));
  });

  it("picks up an outside edit when nothing is unsaved", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const client = await openScenarios();
    client.editScenario("register-and-fetch-user", "Edited elsewhere");
    await act(() => vi.advanceTimersByTimeAsync(2100));
    expect(await screen.findByRole("heading", { name: "Edited elsewhere" })).toBeDefined();
  });

  it("warns before comments are lost (SC-5)", async () => {
    const client = createFakeClient();
    const [scenario] = client.state.scenarios;
    if (scenario) scenario.yaml += "\n# keep me\n";
    await openScenarios(client);
    click("Edit");
    type("Name", "Renamed");
    expect(await screen.findByText(/would lose comments/)).toBeDefined();
    const save = screen.getByRole("button", { name: "Save" }) as HTMLButtonElement;
    expect(save.disabled).toBe(true);
    fireEvent.click(screen.getByLabelText("Save anyway and lose those comments"));
    expect(save.disabled).toBe(false);
  });

  it("creates a scenario from chosen operations", async () => {
    const client = await openScenarios();
    click("New scenario");
    type("Scenario name", "Fetch users");
    fireEvent.click(await screen.findByLabelText("GET /api/users"));
    click("Create");
    await clickWhenReady("Save");
    await waitFor(() => expect(client.state.scenarios.map((s) => s.id)).toContain("fetch-users"));
  });

  it("approves a draft with the content that was read", async () => {
    const client = await openScenarios();
    const approve = vi.spyOn(client, "approveDraft");
    click(/Reject a duplicate email/);
    await clickWhenReady("Approve draft");
    expect(approve).toHaveBeenCalledWith("users-mvc", "reject-duplicate-email", "sha256:91d4e7c2");
    await waitFor(() => expect(client.state.scenarios[1]?.draft).toBe(false));
  });

  it("rejects a draft only after a confirmation", async () => {
    const client = await openScenarios();
    click(/Reject a duplicate email/);
    await clickWhenReady("Reject draft");
    const dialog = within(screen.getByRole("dialog"));
    fireEvent.click(dialog.getByRole("button", { name: "Reject draft" }));
    await waitFor(() => expect(client.state.scenarios).toHaveLength(1));
  });
});
