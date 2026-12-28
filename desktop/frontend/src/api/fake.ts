import { fixtureWorkspace, type Workspace } from "../fixtures";
import type { ApiClient, SystemInfo } from "./client";
import { ApiError } from "./errors";
import type { GapReason, OperationSummary, ProjectView } from "./types";

export const fakeSystemInfo: SystemInfo = {
  version: "0.0.0-fake",
  commit: "fake",
  os: "browser",
};

export interface FakeOptions {
  info?: SystemInfo;
  workspace?: Workspace;
  /** Pause between the progress events of an analysis. */
  stepMs?: number;
}

const stages = ["checking", "reading", "analyzing", "saving"];

/** The overview the core would compute from the fixture. */
function overview({ project, operations, runs }: Workspace): ProjectView {
  const byReason: Partial<Record<GapReason, number>> = {};
  for (const gap of operations.flatMap((o) => o.gaps ?? [])) {
    byReason[gap.reason] = (byReason[gap.reason] ?? 0) + 1;
  }
  return {
    ...project,
    gaps_by_reason: byReason,
    next_action: project.stale_facts
      ? "analyse again: some facts no longer match the source"
      : "review the gaps",
    last_runs: runs.map(({ id, scenario_id, environment, state, started_at }) => ({
      id,
      scenario_id,
      environment,
      state,
      started_at,
    })),
  };
}

const pause = (ms: number, signal: AbortSignal) =>
  new Promise<void>((resolve, reject) => {
    const cancelled = () => reject(new ApiError("cancelled", "the analysis was cancelled"));
    if (signal.aborted) return cancelled();
    const timer = setTimeout(resolve, ms);
    signal.addEventListener("abort", () => {
      clearTimeout(timer);
      cancelled();
    });
  });

/** In-memory client for browser development and tests. */
export function createFakeClient(options: FakeOptions = {}): ApiClient {
  const { info = fakeSystemInfo, workspace = fixtureWorkspace, stepMs = 0 } = options;
  const { id, name, root } = workspace.project;
  const find = (operation: string) => {
    const found = workspace.operations.find((o) => o.id === operation);
    if (!found) throw new ApiError("not_found", `the project has no operation ${operation}`);
    return found;
  };
  return {
    info: async () => ({ ...info }),
    chooseFolder: async () => root,
    listProjects: async () => [{ id, name, root }],
    getProject: async () => overview(workspace),
    analyze: async (_path, { onProgress, signal }) => {
      for (const [i, stage] of stages.entries()) {
        onProgress({ stage, done: i + 1, total: stages.length });
        await pause(stepMs, signal);
      }
      return overview(workspace);
    },
    listOperations: async () =>
      workspace.operations.map(
        (o): OperationSummary => ({
          id: o.id,
          method: o.method,
          path: o.path,
          handler: o.handler,
          facts: o.facts,
          stale_facts: o.stale_facts,
          gaps: o.gaps?.length ?? 0,
        }),
      ),
    getOperation: async (_project, operation) => find(operation),
    getSource: async (_project, ref) => {
      const view = workspace.source(ref);
      if (!view) throw new ApiError("not_found", `the project has no file ${ref.path}`);
      return view;
    },
    openInEditor: async () => {},
    changes: async (_project, since) => ({ last_id: since }),
  };
}
