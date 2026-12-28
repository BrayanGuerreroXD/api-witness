/* The bindings of runs and approvals. */
import type { RunClient } from "./client";
import type { ApprovalView, Progress, RunPlan, RunSummary, RunView } from "./types";
import { all, call, pageSize, services } from "./wails-call";

/** Runs a call that reports progress under a new operation id. */
async function reporting(
  onProgress: (progress: Progress) => void,
  start: (operation: string) => Promise<unknown>,
): Promise<RunView> {
  const [{ RunProgress }, { Events }] = await Promise.all([
    import("../../bindings/events"),
    import("@wailsio/runtime"),
  ]);
  const operation = crypto.randomUUID();
  const off = Events.On(RunProgress, ({ data }) => {
    if (data.operation_id === operation) onProgress(data.progress);
  });
  try {
    return (await call(() => start(operation))) as RunView;
  } finally {
    off();
  }
}

export function createRunClient(): RunClient {
  return {
    planRun: (id, scenario, environment) =>
      call(async () =>
        (await services()).Runs.PlanRun({ project_id: id, scenario_id: scenario, environment }),
      ) as Promise<RunPlan>,
    run: (id, scenario, environment, hash, onProgress) =>
      reporting(onProgress, async (operation) =>
        (await services()).Runs.Run(operation, {
          project_id: id,
          scenario_id: scenario,
          environment,
          scenario_hash: hash,
        }),
      ),
    cancelRun: (id, run) =>
      call(async () => (await services()).Runs.CancelRun({ project_id: id, run_id: run })),
    getRun: (id, run) =>
      call(async () =>
        (await services()).Runs.GetRun({ project_id: id, run_id: run }),
      ) as Promise<unknown> as Promise<RunView>,
    listRuns: async (id) => {
      const { Runs } = await services();
      return all<RunSummary>((cursor) =>
        Runs.ListRuns({ project_id: id, cursor, limit: pageSize }),
      );
    },
    deleteHistory: (id) =>
      call(async () => (await services()).Runs.DeleteHistory({ project_id: id })),
    listApprovals: async (id) => {
      const { Runs } = await services();
      return all<ApprovalView>((cursor) =>
        Runs.ListApprovals({ project_id: id, state: "pending", cursor, limit: pageSize }),
      );
    },
    approveRun: (id, approval, code, onProgress) =>
      reporting(onProgress, async (operation) =>
        (await services()).Runs.ApproveRun(operation, {
          project_id: id,
          approval_id: approval,
          code,
        }),
      ),
    rejectRun: (id, approval) =>
      call(async () =>
        (await services()).Runs.RejectRun({ project_id: id, approval_id: approval }),
      ),
  };
}
