/* Shared by the screen tests. */
// Loaded up front, so that a busy machine does not time out on the lazy chunk.
import "../components/CodeView";
import { fireEvent, render, screen } from "@testing-library/react";
import { App } from "../App";
import type { ApiClient } from "../api/client";
import { createFakeClient } from "../api/fake";
import { fixtureWorkspace, type Workspace } from "../fixtures";

export const summary = "Spring Boot 3.3.4 · 5 operations · 1 gap";

export const click = (name: string | RegExp) =>
  fireEvent.click(screen.getByRole("button", { name }));

export const clickWhenReady = async (name: string | RegExp) =>
  fireEvent.click(await screen.findByRole("button", { name }));

/** The window with the fake project open. */
export async function openProject(
  client: ApiClient = createFakeClient(),
  workspace: Workspace | undefined = fixtureWorkspace,
) {
  const view = render(<App client={client} workspace={workspace} />);
  await clickWhenReady(/^users-mvc/);
  await screen.findByText(summary);
  return view;
}

/** Opens the API list and waits for one operation to be shown. */
export async function openOperation(id: string) {
  click("API");
  fireEvent.click(await screen.findByTitle(id));
  await screen.findByRole("region", { name: "Gaps" });
  await screen.findByRole("heading", { level: 1, name: new RegExp(`${id.split(" ")[1]}$`) });
}
