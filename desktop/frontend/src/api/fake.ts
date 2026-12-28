import { fixtureWorkspace, type Workspace } from "../fixtures";
import type { ApiClient, SystemInfo } from "./client";
import { ApiError } from "./errors";
import { createFakeAgents } from "./fake-agents";
import { createFakeContracts } from "./fake-contract";
import { createFakeRuns } from "./fake-runs";
import { createFakeScenarios } from "./fake-scenarios";
import { createFakeSettings } from "./fake-settings";
import { createFakeState, type FakeState, pause } from "./fake-state";
import type { GapReason, OperationSummary, ProjectView } from "./types";

export const fakeSystemInfo: SystemInfo = {
  version: "0.0.0-fake",
  commit: "fake",
  os: "browser",
};

export interface FakeOptions {
  info?: SystemInfo;
  workspace?: Workspace;
  /** Pause between the progress events of an analysis or a run. */
  stepMs?: number;
}

/** What tests do to the fake from outside the window. */
export interface FakeClient extends ApiClient {
  state: FakeState;
  /** A file edited by another program: nothing records a change. */
  editScenario: (id: string, rename: string) => void;
  /** A run an agent asks for, as through MCP. */
  requestRun: (scenarioId: string, environment: string) => string;
  /** The window asks to close. */
  requestClose: () => void;
}

const stages = ["checking", "reading", "analyzing", "saving"];

/** The overview the core would compute from the fixture. */
function overview({ workspace, runs }: FakeState): ProjectView {
  const { project, operations } = workspace;
  const byReason: Partial<Record<GapReason, number>> = {};
  for (const gap of operations.flatMap((o) => o.gap_details)) {
    byReason[gap.reason] = (byReason[gap.reason] ?? 0) + 1;
  }
  return {
    ...project,
    gaps_by_reason: byReason,
    next_action: project.stale_facts
      ? "analyse again: some facts no longer match the source"
      : "review the gaps",
    last_runs: runs.slice(0, 5).map(({ id, scenario_id, environment, state, started_at }) => ({
      id,
      scenario_id,
      environment,
      state,
      started_at,
    })),
  };
}

/** In-memory client for browser development and tests. */
export function createFakeClient(options: FakeOptions = {}): FakeClient {
  const { info = fakeSystemInfo, workspace = fixtureWorkspace, stepMs = 0 } = options;
  const state = createFakeState(workspace, stepMs);
  const { id, name, root } = workspace.project;
  const closing = new Set<() => void>();
  const find = (operation: string) => {
    const found = state.workspace.operations.find((o) => o.id === operation);
    if (!found) throw new ApiError("not_found", `the project has no operation ${operation}`);
    return found;
  };
  const scenarios = createFakeScenarios(state);
  const runs = createFakeRuns(state);
  return {
    ...scenarios.client,
    ...runs.client,
    ...createFakeSettings(state),
    ...createFakeAgents(state),
    ...createFakeContracts(),
    state,
    editScenario: scenarios.editOutside,
    requestRun: runs.request,
    requestClose: () => {
      for (const callback of closing) callback();
    },
    info: async () => ({ ...info }),
    setDirty: () => {},
    quit: () => {},
    onCloseRequested: (callback) => {
      closing.add(callback);
      return () => closing.delete(callback);
    },
    chooseFolder: async () => root,
    listProjects: async () => [{ id, name, root }],
    getProject: async () => overview(state),
    analyze: async (_path, { onProgress, signal }) => {
      for (const [i, stage] of stages.entries()) {
        onProgress({ stage, done: i + 1, total: stages.length });
        await pause(stepMs, signal);
      }
      return overview(state);
    },
    listOperations: async () =>
      state.workspace.operations.map(
        (o): OperationSummary => ({
          id: o.id,
          method: o.method,
          path: o.path,
          handler: o.handler,
          facts: o.facts,
          stale_facts: o.stale_facts,
          gaps: o.gaps,
        }),
      ),
    getOperation: async (_project, operation) => find(operation),
    listGaps: async () => [
      ...state.workspace.operations.flatMap((o) => o.gap_details),
      ...state.looseGaps,
    ],
    getSource: async (_project, ref) => {
      const view = workspace.source(ref);
      if (!view) throw new ApiError("not_found", `the project has no file ${ref.path}`);
      return view;
    },
    openInEditor: async () => {},
    changes: async (_project, since) => {
      const changes = state.changes.filter((c) => c.id > since);
      return { changes, last_id: changes.at(-1)?.id ?? since };
    },
  };
}
