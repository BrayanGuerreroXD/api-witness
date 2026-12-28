import { act, cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { createFakeClient } from "../api/fake";
import { click, clickWhenReady, openProject, type } from "./testing";

afterEach(() => {
  cleanup();
  localStorage.clear();
  delete document.documentElement.dataset.theme;
  vi.useRealTimers();
});

async function openSettings(client = createFakeClient()) {
  await openProject(client);
  click("Settings");
  await screen.findByRole("region", { name: "Scenario folder" });
  return client;
}

describe("settings", () => {
  it("TestAC_SC_4_changes the folder from the window, with move or keep", async () => {
    const client = await openSettings();
    type("New folder", "D:\\scenarios");
    const change = screen.getByRole("button", { name: "Change folder" }) as HTMLButtonElement;
    expect(change.disabled).toBe(true);
    fireEvent.click(screen.getByLabelText("Move them to the new folder"));
    fireEvent.click(change);
    expect(await screen.findByText(/Chosen for this project/)).toBeDefined();
    expect(client.state.settings.scenario_folder.dir).toBe("D:\\scenarios");
  });

  it("TestAC_SC_4_shows a folder changed by the command line", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const client = await openSettings();
    await client.setScenarioFolder("users-mvc", "E:\\from-cli", "keep");
    await act(() => vi.advanceTimersByTimeAsync(2000));
    expect(await screen.findByText("E:\\from-cli")).toBeDefined();
  });

  it("refuses a literal secret and never shows a stored one", async () => {
    const client = await openSettings();
    click("Edit local");
    fireEvent.change(screen.getByLabelText("Authentication"), { target: { value: "bearer" } });
    type("Token reference", "abc123");
    click("Save environment");
    expect((await screen.findByRole("alert")).textContent).toContain("literal secret");

    type("Secret name", "users-token");
    type("Secret value", "s3cr3t");
    click("Store secret");
    expect(await screen.findByText(/keyring:users-token/)).toBeDefined();
    expect((screen.getByLabelText("Secret value") as HTMLInputElement).value).toBe("");
    expect(document.body.textContent).not.toContain("s3cr3t");
    expect(client.state.secrets.has("users-token")).toBe(true);
  });

  it("saves and removes an environment with variables", async () => {
    const client = await openSettings();
    click("New environment");
    type("Environment name", "staging");
    type(/^Variables/, "tenant=acme");
    click("Save environment");
    await clickWhenReady("Remove staging");
    await waitFor(() => expect(client.state.settings.environments).toHaveLength(1));
  });

  it("applies the theme, and deletes history after a confirmation", async () => {
    const client = await openSettings();
    fireEvent.change(screen.getByLabelText("Theme"), { target: { value: "dark" } });
    click("Save settings");
    await waitFor(() => expect(document.documentElement.dataset.theme).toBe("dark"));
    click("Delete history");
    expect(client.state.runs.length).toBeGreaterThan(0);
    click("Confirm");
    await waitFor(() => expect(client.state.runs).toHaveLength(0));
  });

  it("says that agents come later", async () => {
    await openSettings();
    expect(await screen.findByText(/Agent status is available/)).toBeDefined();
  });
});
