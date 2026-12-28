import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { createFakeClient } from "../api/fake";
import { click, openProject } from "./testing";

afterEach(() => {
  cleanup();
  localStorage.clear();
});

async function connectSection(client = createFakeClient()) {
  await openProject(client);
  click("Settings");
  const section = await screen.findByRole("region", { name: "Connect an agent to this project" });
  return { client, section: within(section) };
}

describe("connecting an agent", () => {
  it("shows the configuration and writes only after a confirmation", async () => {
    const client = createFakeClient();
    const config = vi.spyOn(client, "agentConfig");
    const { section } = await connectSection(client);
    fireEvent.click(await section.findByRole("button", { name: "Connect Claude Code" }));
    const dialog = within(await screen.findByRole("dialog"));
    expect(dialog.getByText(/ApiWitness\.exe/)).toBeDefined();
    expect(dialog.getByText(/users-mvc\\\.mcp\.json/)).toBeDefined();
    expect(config).not.toHaveBeenCalledWith(expect.anything(), "claude", true);
    fireEvent.click(dialog.getByRole("button", { name: "Write the file" }));
    expect(await section.findByRole("button", { name: "Connect Claude Code again" })).toBeDefined();
    expect(config).toHaveBeenCalledWith(expect.anything(), "claude", true);
  });

  it("offers Codex to copy and says when the stored program is gone", async () => {
    const client = createFakeClient();
    client.state.connected.set("opencode", { program: "D:\\old\\ApiWitness.exe", missing: true });
    const writeText = vi.fn(async () => {});
    Object.assign(navigator, { clipboard: { writeText } });
    const { section } = await connectSection(client);
    expect((await section.findByRole("alert")).textContent).toContain("D:\\old\\ApiWitness.exe");
    fireEvent.click(await section.findByRole("button", { name: "Copy for Codex" }));
    await waitFor(() => expect(writeText).toHaveBeenCalled());
  });
});
