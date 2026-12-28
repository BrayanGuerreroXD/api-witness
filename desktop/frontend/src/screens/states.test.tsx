import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "../App";
import type { ApiClient } from "../api/client";
import { ApiError } from "../api/errors";
import { createFakeClient } from "../api/fake";
import type { ProjectView } from "../api/types";
import { fixtureWorkspace } from "../fixtures";
import { click, clickWhenReady, openOperation, openProject, summary } from "./testing";

afterEach(() => {
  cleanup();
  localStorage.clear();
  vi.useRealTimers();
});

const emptyProject = async (): Promise<ProjectView> => ({
  ...(await createFakeClient().getProject("users-mvc")),
  frameworks: [],
  operations: 0,
  gaps: 0,
});

function renderWith(patch: Partial<ApiClient>) {
  render(<App client={{ ...createFakeClient(), ...patch }} />);
}

describe("project picker", () => {
  it("says what to do when there is no project", async () => {
    renderWith({ listProjects: async () => [] });
    expect(await screen.findByText(/No project yet/)).toBeDefined();
    expect(screen.getByRole("button", { name: "Open a folder" })).toBeDefined();
  });

  it("shows why the projects cannot be listed", async () => {
    const error = new ApiError("invalid_input", "bad config file", "correct the file");
    renderWith({ listProjects: () => Promise.reject(error) });
    expect((await screen.findByRole("alert")).textContent).toContain("Next step: correct the file");
  });

  it("opens the last project again", async () => {
    await openProject();
    cleanup();
    renderWith({});
    expect(await screen.findByText(summary)).toBeDefined();
  });
});

describe("analysis", () => {
  it("shows progress and can be cancelled", async () => {
    let signal: AbortSignal | undefined;
    renderWith({
      analyze: (_path, options) => {
        signal = options.signal;
        options.onProgress({ stage: "reading", message: "src/A.java", done: 1, total: 4 });
        return new Promise(() => {});
      },
    });
    await clickWhenReady("Open a folder");
    expect(await screen.findByText("Reading files")).toBeDefined();
    expect(screen.getByRole("progressbar").getAttribute("value")).toBe("1");
    click("Cancel analysis");
    expect(signal?.aborted).toBe(true);
  });

  it("shows why it failed", async () => {
    renderWith({ analyze: () => Promise.reject(new ApiError("internal", "disk full")) });
    await clickWhenReady("Open a folder");
    expect((await screen.findByRole("alert")).textContent).toContain("disk full");
  });

  it("opens the analysed project", async () => {
    renderWith({});
    await clickWhenReady("Open a folder");
    expect(await screen.findByText(summary)).toBeDefined();
  });
});

describe("overview", () => {
  it("shows framework, gaps by reason, partial results and the next action", async () => {
    await openProject();
    expect(screen.getByText("Spring Boot 3.3.4")).toBeDefined();
    expect(screen.getByText(/: 1$/)).toBeDefined();
    expect(screen.getByText(/^Partial results: 1 gap/)).toBeDefined();
    expect(screen.getByRole("region", { name: "Next action" })).toBeDefined();
  });

  it("is empty with a next action when nothing was found", async () => {
    renderWith({ getProject: emptyProject });
    await clickWhenReady(/^users-mvc/);
    expect(await screen.findByText("No supported framework was detected.")).toBeDefined();
    expect(screen.getByRole("button", { name: "Analyze again" })).toBeDefined();
  });

  it("shows an error with a retry", async () => {
    renderWith({ getProject: () => Promise.reject(new ApiError("busy", "in use")) });
    await clickWhenReady(/^users-mvc/);
    expect((await screen.findByRole("alert")).textContent).toContain("in use");
    expect(screen.getByRole("button", { name: "Try again" })).toBeDefined();
  });
});

describe("the app window", () => {
  it("says when its data is made up, and only then", async () => {
    render(<App client={createFakeClient()} demo />);
    expect(await screen.findByText("Demo data")).toBeDefined();
    cleanup();
    render(<App client={createFakeClient()} />);
    expect(screen.queryByText("Demo data")).toBeNull();
  });

  it("opens the lines of a gap, also of one outside any operation", async () => {
    await openProject();
    click("API");
    await clickWhenReady("Gaps without an operation (1)");
    await clickWhenReady(/UserService\.java:31-33$/);
    const panel = screen.getByRole("region", { name: "Evidence" });
    await waitFor(() => expect(panel.querySelector(".cm-cited")).not.toBeNull());
  });

  it("opens the cited file in the editor, or says why not", async () => {
    const openInEditor = vi.fn(async () => {});
    await openProject({ ...createFakeClient(), openInEditor });
    await openOperation("POST /api/users");
    await clickWhenReady("409");
    fireEvent.click(screen.getAllByRole("button", { name: "Open in editor" })[0] as HTMLElement);
    expect(openInEditor).toHaveBeenCalledWith("users-mvc", expect.stringContaining(".java"), 31);
    expect(await screen.findByText(/^Opened .*in the editor\.$/)).toBeDefined();
  });
});

describe("changes by another process", () => {
  it("TestAC_AR_5_reads the project again without losing the selection", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    let changed = false;
    const fake = createFakeClient();
    const getOperation = vi.fn(fake.getOperation);
    await openProject({
      ...fake,
      getOperation,
      changes: async (_id, since) =>
        changed && since === 0
          ? { last_id: 1, changes: [{ id: 1, topic: "knowledge", at: "" }] }
          : { last_id: since },
    });
    await openOperation("PUT /api/users/{id}");
    const list = screen.getByRole("listbox");
    const calls = getOperation.mock.calls.length;

    changed = true;
    await act(() => vi.advanceTimersByTimeAsync(1100));
    expect(getOperation.mock.calls.length).toBeGreaterThan(calls);
    expect(screen.getByRole("listbox")).toBe(list);
    expect(screen.getByRole("heading", { level: 1 }).textContent).toContain("PUT");
    expect(fixtureWorkspace.operations.length).toBe(5);
  });
});
