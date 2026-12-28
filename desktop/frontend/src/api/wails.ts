import { type ApiClient, sourceContext, type WindowClient } from "./client";
import { ApiError } from "./errors";
import type { GapView, OperationSummary, ProjectSummary, ProjectView, SourceView } from "./types";
import { createInvestigationClient } from "./wails-agents";
import { all, call, pageSize, services } from "./wails-call";
import { createContractClient } from "./wails-contract";
import { createScenarioClient, createSettingsClient } from "./wails-files";
import { createRunClient } from "./wails-runs";

function createWindowClient(): WindowClient {
  return {
    info: async () => (await services()).System.Info(),
    setDirty: (dirty) => void services().then(({ Window }) => Window.SetDirty(dirty)),
    quit: () => void services().then(({ Window }) => Window.Quit()),
    onCloseRequested: (callback) => {
      let off: (() => void) | undefined;
      let done = false;
      Promise.all([import("../../bindings/events"), import("@wailsio/runtime")]).then(
        ([{ CloseRequested }, { Events }]) => {
          if (!done) off = Events.On(CloseRequested, () => callback());
        },
      );
      return () => {
        done = true;
        off?.();
      };
    },
  };
}

/** Client backed by the generated Wails bindings. */
export function createWailsClient(): ApiClient {
  return {
    ...createWindowClient(),
    ...createScenarioClient(),
    ...createRunClient(),
    ...createSettingsClient(),
    ...createInvestigationClient(),
    ...createContractClient(),
    chooseFolder: () => call(async () => (await services()).Projects.ChooseFolder()),
    listProjects: async () => {
      const { Projects } = await services();
      return all<ProjectSummary>((cursor) => Projects.ListProjects({ cursor, limit: pageSize }));
    },
    getProject: (id) =>
      call(async () =>
        (await services()).Projects.GetProject({ project_id: id }),
      ) as Promise<ProjectView>,
    analyze: async (path, { onProgress, signal }) => {
      const [{ Projects }, { AnalyzeProgress }, { Events }] = await Promise.all([
        services(),
        import("../../bindings/events"),
        import("@wailsio/runtime"),
      ]);
      signal.throwIfAborted();
      const operation = crypto.randomUUID();
      const off = Events.On(AnalyzeProgress, ({ data }) => {
        if (data.operation_id === operation) onProgress(data.progress);
      });
      const running = Projects.Analyze(operation, { path });
      const cancel = () => void running.cancel();
      signal.addEventListener("abort", cancel);
      try {
        return (await call(() => running)) as ProjectView;
      } catch (error) {
        // Wails rejects a cancelled call without the answer of the core.
        if (signal.aborted) throw new ApiError("cancelled", "the analysis was cancelled");
        throw error;
      } finally {
        signal.removeEventListener("abort", cancel);
        off();
      }
    },
    listOperations: async (id) => {
      const { Knowledge } = await services();
      return all<OperationSummary>((cursor) =>
        Knowledge.ListOperations({ project_id: id, cursor, limit: pageSize }),
      );
    },
    getOperation: (id, operation) =>
      call(async () => (await services()).Knowledge.GetOperation({ project_id: id, operation })),
    listGaps: async (id) => {
      const { Knowledge } = await services();
      return all<GapView>((cursor) =>
        Knowledge.ListGaps({ project_id: id, cursor, limit: pageSize }),
      );
    },
    getSource: (id, ref) =>
      call(async () => {
        const start = ref.start_line ?? 1;
        return (await services()).Knowledge.GetSource({
          project_id: id,
          path: ref.path ?? "",
          start_line: Math.max(1, start - sourceContext),
          end_line: (ref.end_line ?? start) + sourceContext,
        });
      }) as Promise<SourceView>,
    openInEditor: (id, path, line) =>
      call(async () => (await services()).Knowledge.OpenInEditor({ project_id: id, path, line })),
    changes: (id, since) =>
      call(async () => (await services()).Watcher.Changes({ project_id: id, since_id: since })),
  };
}
