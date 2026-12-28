import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { createFakeClient } from "../api/fake";
import { click, openOperation, openProject } from "./testing";

afterEach(() => {
  cleanup();
  localStorage.clear();
});

describe("who pays for an agent", () => {
  it("disables an agent the billing setting forbids and says why", async () => {
    const client = createFakeClient();
    vi.spyOn(client, "listAgents").mockResolvedValue([
      { name: "claude", installed: true, tested: true, blocked: "not launched: not signed in" },
    ]);
    await openProject(client);
    await openOperation("GET /api/users");
    click("Investigate");
    const dialog = within(await screen.findByRole("dialog"));
    expect(await dialog.findByText("not launched: not signed in")).toBeDefined();
    expect((dialog.getByRole("radio") as HTMLInputElement).disabled).toBe(true);
    expect(dialog.queryByRole("button", { name: "Accept and investigate" })).toBeNull();
  });

  it("changes the billing setting from the settings screen", async () => {
    const client = createFakeClient();
    const update = vi.spyOn(client, "updateSettings");
    await openProject(client);
    click("Settings");
    const select = await screen.findByLabelText("Agent billing");
    expect(await screen.findByText(/uses your Claude subscription/)).toBeDefined();
    fireEvent.change(select, { target: { value: "any" } });
    await waitFor(() =>
      expect(update).toHaveBeenCalledWith(expect.anything(), { agent_billing: "any" }),
    );
  });
});
