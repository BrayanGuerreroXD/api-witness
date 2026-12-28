import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { createFakeClient } from "../api/fake";
import { click, clickWhenReady, openProject, type } from "./testing";

afterEach(() => {
  cleanup();
  localStorage.clear();
  vi.useRealTimers();
});

describe("runs", () => {
  it("opens a run on its failure, with diagnosis and evidence", async () => {
    await openProject();
    click("Runs");
    expect(await screen.findByRole("region", { name: "Diagnosis" })).toBeDefined();
    expect(screen.getByText(/UserService\.java:31-33$/)).toBeDefined();
  });

  it("TestAC_DK_7_shows a response that holds a script as text", async () => {
    const view = await openProject();
    click("Runs");
    const response = await screen.findByRole("region", { name: "Response" });
    await waitFor(() => expect(response.textContent).toContain("<script>alert(1)</script>"));
    expect(view.container.querySelector("main script")).toBeNull();
  });

  it("shows the plan with the unproven text before anything is sent", async () => {
    const client = createFakeClient();
    const run = vi.spyOn(client, "run");
    await openProject(client);
    click("Scenarios");
    await clickWhenReady("Run");
    const dialog = within(await screen.findByRole("dialog"));
    expect(await dialog.findByText(/fetch-user: body name equals/)).toBeDefined();
    expect(dialog.getByText("local · http://localhost:8080")).toBeDefined();
    expect(run).not.toHaveBeenCalled();
    fireEvent.click(dialog.getByRole("button", { name: "Send these requests" }));
    expect(run).toHaveBeenCalled();
    expect(await screen.findByRole("region", { name: "Timeline" })).toBeDefined();
  });

  it("stops a run, and on the second time everything", async () => {
    const client = createFakeClient({ stepMs: 40 });
    const cancel = vi.spyOn(client, "cancelRun");
    await openProject(client);
    click("Scenarios");
    await clickWhenReady("Run");
    await clickWhenReady("Send these requests");
    const stop = await screen.findByRole("button", { name: "Stop" });
    await waitFor(() => expect((stop as HTMLButtonElement).disabled).toBe(false));
    fireEvent.click(stop);
    click("Stop everything");
    expect(cancel).toHaveBeenCalledTimes(2);
  });

  it("exports to Postman and says what was left out", async () => {
    await openProject();
    click("Scenarios");
    await clickWhenReady("Export to Postman");
    click("Write files");
    expect(await screen.findByRole("region", { name: "Files written" })).toBeDefined();
    expect(screen.getByRole("region", { name: "Not represented in Postman" })).toBeDefined();
  });
});

describe("assertions without recorded values", () => {
  it("shows no empty expected and received line", async () => {
    const client = createFakeClient();
    const [step] = client.state.runs[0]?.steps ?? [];
    client.state.runs.splice(1);
    const [run] = client.state.runs;
    if (run && step) {
      const passed = { assertion: { body: "code", equals: 200 }, passed: true, label: "Declared" };
      run.steps = [{ ...step, message: "", assertions: [passed as never] }];
    }
    await openProject(client);
    click("Runs");
    const list = await screen.findByRole("region", { name: "Assertions" });
    expect(list.textContent).toContain("body code equals 200");
    expect(list.textContent).not.toContain("Expected");
  });
});

describe("approvals", () => {
  it("approves a run only after the code is typed", async () => {
    const client = createFakeClient();
    await openProject(client);
    await clickWhenReady("Approvals1");
    const dialog = within(screen.getByRole("dialog"));
    expect(await dialog.findByText(/fetch-user: body name equals/)).toBeDefined();
    const approve = dialog.getByRole("button", { name: "Approve run" }) as HTMLButtonElement;
    expect(approve.disabled).toBe(true);
    type("Type K7Q2 to approve", "k7q2");
    expect(approve.disabled).toBe(false);
    fireEvent.click(approve);
    expect(await screen.findByRole("region", { name: "Timeline" })).toBeDefined();
    expect(client.state.approvals[0]?.state).toBe("finished");
  });

  it("TestAC_DK_3_shows a request of an agent within two seconds and runs it", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const client = createFakeClient();
    await openProject(client);
    await screen.findByRole("button", { name: "Approvals1" });
    client.requestRun("register-and-fetch-user", "local");
    await act(() => vi.advanceTimersByTimeAsync(2000));
    click("Approvals2");
    const dialog = within(screen.getByRole("dialog"));
    await waitFor(() => expect(dialog.getAllByRole("article")).toHaveLength(2));
    const request = within(dialog.getAllByRole("article")[1] as HTMLElement);
    fireEvent.change(request.getByLabelText("Type M4T9QX to approve"), {
      target: { value: "M4T9QX" },
    });
    fireEvent.click(request.getByRole("button", { name: "Approve run" }));
    expect(await screen.findByRole("region", { name: "Timeline" })).toBeDefined();
  });

  it("rejects a request", async () => {
    const client = createFakeClient();
    await openProject(client);
    await clickWhenReady("Approvals1");
    await clickWhenReady("Reject");
    expect(await screen.findByText("No run is waiting for approval.")).toBeDefined();
  });
});

describe("the whole path", () => {
  it("TestAC_DK_1_goes from a folder to a run and an export", async () => {
    const client = createFakeClient();
    client.state.settings.environments = [];
    await openProject(client);
    click("Settings");
    await clickWhenReady("New environment");
    type("Environment name", "local");
    click("Save environment");
    await screen.findByRole("button", { name: "Edit local" });

    click("Scenarios");
    await clickWhenReady("New scenario");
    type("Scenario name", "Create one");
    fireEvent.click(await screen.findByLabelText("POST /api/users"));
    click("Create");
    await clickWhenReady("Save");
    await clickWhenReady("Run");
    await clickWhenReady("Send these requests");
    expect(await screen.findByRole("region", { name: "Timeline" })).toBeDefined();

    click("Scenarios");
    await clickWhenReady(/Create one/);
    await clickWhenReady("Export to Postman");
    click("Write files");
    expect(await screen.findByRole("region", { name: "Files written" })).toBeDefined();
  });
});
