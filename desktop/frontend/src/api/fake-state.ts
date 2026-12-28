/* What the fake remembers: a copy of the fixtures that it changes. */
import type { Workspace } from "../fixtures";
import { ApiError } from "./errors";
import type { ApprovalView, GapView, Run, ScenarioView, SettingsView } from "./types";

export interface FakeState {
  workspace: Workspace;
  stepMs: number;
  scenarios: ScenarioView[];
  runs: Run[];
  approvals: ApprovalView[];
  settings: SettingsView;
  /** The program each project file of an agent starts. */
  connected: Map<string, { program: string; missing: boolean }>;
  /** Names of the stored secrets; their values are not kept. */
  secrets: Set<string>;
  looseGaps: GapView[];
  /** Makes the next investigation end with no trace and these words of the agent. */
  silentAgent?: string;
  /** Makes the next investigation end with a rejected trace. */
  rejectTraces: boolean;
  changes: { id: number; topic: string; at: string }[];
  /** Records a change, as every write of the core does. */
  touch: (topic: string) => void;
  next: () => number;
}

export function createFakeState(workspace: Workspace, stepMs: number): FakeState {
  let counter = 0;
  const next = () => ++counter;
  const changes: FakeState["changes"] = [];
  const soon = new Date(Date.now() + 14 * 60_000).toISOString();
  const environment = { name: "local", base_url: "http://localhost:8080", auth: { type: "none" } };
  return {
    workspace: { ...workspace, operations: structuredClone(workspace.operations) },
    stepMs,
    scenarios: structuredClone(workspace.scenarios),
    runs: structuredClone(workspace.runs),
    approvals: structuredClone(workspace.approvals).map((a) => ({ ...a, expires_at: soon })),
    settings: {
      scenario_folder: {
        dir: "C:\\Users\\demo\\ApiWitness\\users-mvc\\scenarios",
        source: "default",
        files: workspace.scenarios.length,
      },
      exports_dir: "C:\\Users\\demo\\ApiWitness\\users-mvc\\exports",
      exclude: [],
      environments: [environment],
      history_max_runs: 50,
      history_max_days: 30,
      agent_timeout_seconds: 300,
      agent_billing: "subscription",
      editor: "",
      theme: "system",
    },
    secrets: new Set(),
    connected: new Map(),
    rejectTraces: false,
    looseGaps: [
      {
        id: "gap:limit",
        reason: "limit_reached",
        message: "The search for implementations stopped at its limit.",
        source: {
          path: "src/main/java/com/example/users/service/UserService.java",
          start_line: 31,
          end_line: 33,
        },
      },
    ],
    changes,
    touch: (topic) => changes.push({ id: next(), topic, at: new Date().toISOString() }),
    next,
  };
}

export const pause = (ms: number, signal?: AbortSignal) =>
  new Promise<void>((resolve, reject) => {
    const cancelled = () => reject(new ApiError("cancelled", "the analysis was cancelled"));
    if (signal?.aborted) return cancelled();
    const timer = setTimeout(resolve, ms);
    signal?.addEventListener("abort", () => {
      clearTimeout(timer);
      cancelled();
    });
  });
