import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { createFakeClient } from "../api/fake";
import { fakeNotice } from "../api/fake-agents";
import { click, clickWhenReady, openOperation, openProject } from "./testing";

afterEach(() => {
  cleanup();
  localStorage.clear();
});

async function openGap(client = createFakeClient()) {
  await openProject(client);
  await openOperation("GET /api/users");
  click("Investigate");
  const dialog = within(await screen.findByRole("dialog"));
  await dialog.findByRole("region", { name: "What happens" });
  return { client, dialog };
}

describe("investigating a gap", () => {
  it("shows the agents and why one cannot be launched", async () => {
    const { dialog } = await openGap();
    expect(dialog.getByText("version 2.1.353")).toBeDefined();
    expect(dialog.getByText(/Not launched by ApiWitness · installed as a \.cmd/)).toBeDefined();
    expect(dialog.getByText(/^Not installed/)).toBeDefined();
    const radios = dialog.getAllByRole("radio") as HTMLInputElement[];
    expect(radios.map((r) => r.disabled)).toEqual([false, true, true]);
  });

  it("starts nothing before the whole notice is accepted", async () => {
    const client = createFakeClient();
    const investigate = vi.spyOn(client, "investigate");
    const { dialog } = await openGap(client);
    expect(dialog.getByText(fakeNotice)).toBeDefined();
    expect(investigate).not.toHaveBeenCalled();
    fireEvent.click(dialog.getByRole("button", { name: "Accept and investigate" }));
    await waitFor(() => expect(investigate).toHaveBeenCalled());
  });

  it("shows the cost, then every link of the trace with its code", async () => {
    await openGap();
    click("Accept and investigate");
    expect(await screen.findByText("Reported cost: 0.0100 USD, 2 turns")).toBeDefined();
    // The text is in the page before the dialog is open, and only then has roles.
    await clickWhenReady("View trace");
    const links = await screen.findByRole("region", { name: "Links" });
    expect(links.textContent).toContain("1. UserService.register throws DuplicateEmailException");
    await waitFor(() => expect(links.querySelector(".cm-cited")).not.toBeNull());
    expect(screen.getByText(/^Traced by claude, model claude-sonnet/)).toBeDefined();
    expect(screen.getByText("One implementation of the service is active.")).toBeDefined();
  });

  it("says why a trace is rejected", async () => {
    const client = createFakeClient();
    client.state.rejectTraces = true;
    await openGap(client);
    click("Accept and investigate");
    expect(await screen.findByText(/the quote is not in the cited lines/)).toBeDefined();
    expect(screen.getByText("IN-3, step 2")).toBeDefined();
  });

  it("says the agent gave no answer, with its words as text", async () => {
    const client = createFakeClient();
    client.state.silentAgent = "<img src=x> CANNOT SHOW: a library\u202e decides it";
    await openGap(client);
    click("Accept and investigate");
    expect(await screen.findByRole("dialog", { name: "The agent gave no answer" })).toBeDefined();
    expect(screen.queryByText("Trace rejected")).toBeNull();
    const words = screen.getByRole("figure").textContent;
    expect(words).toContain("untrusted, not a fact");
    expect(words).toContain("<img src=x>");
    expect(words).toContain("<U+202E>");
    expect(document.querySelector("img")).toBeNull();
  });

  it("offers no investigation for what a library decides", async () => {
    const client = createFakeClient();
    for (const operation of client.state.workspace.operations) {
      for (const gap of operation.gap_details) gap.reason = "external_type";
    }
    await openProject(client);
    await openOperation("GET /api/users");
    expect(screen.queryByRole("button", { name: "Investigate" })).toBeNull();
    expect(screen.getAllByText(/code of a library decides it/).length).toBeGreaterThan(0);
  });

  it("stops the agent, and asks before closing while one runs", async () => {
    const client = createFakeClient({ stepMs: 200 });
    const quit = vi.spyOn(client, "quit");
    await openGap(client);
    click("Accept and investigate");
    const stop = await screen.findByRole("button", { name: "Stop investigation" });
    act(() => client.requestClose());
    expect(screen.getByText(/Closing stops the agent/)).toBeDefined();
    click("Keep running");
    expect(quit).not.toHaveBeenCalled();
    fireEvent.click(stop);
    expect((await screen.findByRole("alert")).textContent).toContain("cancelled");
  });

  it("lists the installed agents in the settings", async () => {
    await openProject();
    click("Settings");
    expect(await screen.findByText("version 2.1.353")).toBeDefined();
  });
});
