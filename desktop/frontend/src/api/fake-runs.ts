/* Runs and run requests of the fake. Nothing is sent anywhere. */
import type { RunClient } from "./client";
import { ApiError } from "./errors";
import { type FakeState, pause } from "./fake-state";
import type { Progress, Run, RunPlan, RunView, ScenarioView, StepResult } from "./types";

export function createFakeRuns(state: FakeState) {
  const stops = new Map<string, number>();
  const scenario = (id: string): ScenarioView => {
    const found = state.scenarios.find((s) => s.id === id);
    if (!found) throw new ApiError("not_found", `there is no scenario ${id}`);
    return found;
  };
  const plan = (scenarioId: string, environment: string): RunPlan => {
    const view = scenario(scenarioId);
    const env = state.settings.environments?.find((e) => e.name === environment);
    if (!env) throw new ApiError("not_found", `no environment is called ${environment}`);
    return {
      scenario_id: view.id,
      scenario_name: view.name,
      scenario_hash: view.hash,
      environment,
      base_url: env.base_url,
      allow_unattended: env.allow_unattended ?? false,
      requests: view.scenario.steps.map((step) => {
        const [method = "", path = ""] = step.operation.split(" ");
        return { method, url: env.base_url + path };
      }),
      unproven: view.report.labels?.filter((l) => l.label === "Needs review"),
    };
  };

  const execute = async (
    scenarioId: string,
    environment: string,
    onProgress: (progress: Progress) => void,
  ): Promise<RunView> => {
    const view = scenario(scenarioId);
    const known = state.workspace.runs.find((r) => r.scenario_id === scenarioId);
    const id = `run-${200 + state.next()}`;
    const total = view.scenario.steps.length;
    stops.set(id, 0);
    onProgress({ id, stage: "starting", total });
    const steps: StepResult[] = [];
    for (const [i, step] of view.scenario.steps.entries()) {
      await pause(state.stepMs);
      const asked = stops.get(id) ?? 0;
      const cancelled = asked > 1 || (asked === 1 && !step.always);
      steps.push(
        cancelled
          ? { step_id: step.id, operation: step.operation, state: "cancelled" }
          : (known?.steps?.find((s) => s.step_id === step.id) ?? {
              step_id: step.id,
              operation: step.operation,
              state: "passed",
              duration_ms: 12,
              response: { status: 200 },
            }),
      );
      onProgress({ id, stage: "step", message: step.id, done: i + 1, total });
    }
    const failed = steps.some((s) => s.state !== "passed");
    const run: Run = {
      id,
      scenario_id: scenarioId,
      scenario_hash: view.hash,
      environment,
      base_url: plan(scenarioId, environment).base_url,
      state: stops.get(id) ? "cancelled" : failed ? "failed" : "passed",
      started_at: new Date().toISOString(),
      steps,
    };
    stops.delete(id);
    state.runs.unshift(run);
    state.touch("runs");
    return { status: "finished", run: structuredClone(run) };
  };

  const pending = (approvalId: string) => {
    const found = state.approvals.find((a) => a.id === approvalId && a.state === "pending");
    if (!found) throw new ApiError("conflict", "the run request was already decided");
    return found;
  };

  const client: RunClient = {
    planRun: async (_project, id, environment) => plan(id, environment),
    run: async (_project, id, environment, hash, onProgress) => {
      if (hash && hash !== scenario(id).hash) {
        throw new ApiError("conflict", "the scenario changed since the run was planned");
      }
      return execute(id, environment, onProgress);
    },
    cancelRun: async (_project, id) => {
      const asked = stops.get(id);
      if (asked === undefined) throw new ApiError("not_found", `no run in progress is ${id}`);
      stops.set(id, asked + 1);
    },
    getRun: async (_project, id) => {
      const run = state.runs.find((r) => r.id === id);
      if (!run) throw new ApiError("not_found", `there is no run ${id}`);
      return { status: "finished", run: structuredClone(run) };
    },
    listRuns: async () =>
      state.runs.map(({ id, scenario_id, environment, state: result, started_at }) => ({
        id,
        scenario_id,
        environment,
        state: result,
        started_at,
      })),
    deleteHistory: async () => {
      state.runs.length = 0;
      state.touch("runs");
    },
    listApprovals: async () =>
      structuredClone(state.approvals.filter((a) => a.state === "pending")),
    approveRun: async (_project, id, code, onProgress) => {
      const approval = pending(id);
      if (code !== approval.code) throw new ApiError("invalid_input", "the code does not match");
      approval.state = "running";
      const view = await execute(approval.plan.scenario_id, approval.plan.environment, onProgress);
      approval.state = "finished";
      state.touch("approvals");
      return view;
    },
    rejectRun: async (_project, id) => {
      pending(id).state = "rejected";
      state.touch("approvals");
    },
  };

  const request = (scenarioId: string, environment: string) => {
    const id = `request-${state.next()}`;
    state.approvals.push({
      id,
      state: "pending",
      code: "M4T9QX",
      requested_by: "agent:claude-code",
      created_at: new Date().toISOString(),
      expires_at: new Date(Date.now() + 15 * 60_000).toISOString(),
      plan: plan(scenarioId, environment),
    });
    state.touch("approvals");
    return id;
  };
  return { client, request };
}
