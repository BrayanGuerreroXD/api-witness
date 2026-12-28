/* The bindings of scenario files and settings. */
import type { ScenarioClient, SettingsClient } from "./client";
import type {
  AgentConfigView,
  AgentStatus,
  ScenarioSummary,
  ScenarioView,
  SettingsView,
} from "./types";
import { all, call, pageSize, services } from "./wails-call";

export function createScenarioClient(): ScenarioClient {
  const view = (run: () => PromiseLike<unknown>) =>
    call(run) as Promise<unknown> as Promise<ScenarioView>;
  return {
    listScenarios: async (id) => {
      const { Scenarios } = await services();
      return all<ScenarioSummary>((cursor) =>
        Scenarios.ListScenarios({ project_id: id, cursor, limit: pageSize }),
      );
    },
    getScenario: (id, scenario, draft) =>
      view(async () =>
        (await services()).Scenarios.GetScenario({ project_id: id, scenario_id: scenario, draft }),
      ),
    newScenario: (id, name, operations) =>
      view(async () =>
        (await services()).Scenarios.NewScenario({ project_id: id, name, operations }),
      ),
    validateScenario: (id, content) =>
      call(async () =>
        (await services()).Scenarios.ValidateScenario({ project_id: id, ...content } as never),
      ),
    saveScenario: (id, content, expectedHash, allowCommentLoss) =>
      view(async () =>
        (await services()).Scenarios.SaveScenario({
          project_id: id,
          ...content,
          expected_hash: expectedHash,
          allow_comment_loss: allowCommentLoss,
        } as never),
      ),
    approveDraft: (id, scenario, hash) =>
      view(async () =>
        (await services()).Scenarios.ApproveDraft({ project_id: id, scenario_id: scenario, hash }),
      ),
    rejectDraft: (id, scenario) =>
      call(async () =>
        (await services()).Scenarios.RejectDraft({ project_id: id, scenario_id: scenario }),
      ),
    setScenarioFolder: (id, dir, existing) =>
      call(async () =>
        (await services()).Scenarios.SetScenarioFolder({ project_id: id, dir, existing }),
      ),
    exportPostman: (id, scenario, environment, overwrite) =>
      call(async () =>
        (await services()).Runs.ExportPostman({
          project_id: id,
          scenario_id: scenario,
          environment,
          overwrite,
        }),
      ),
  };
}

export function createSettingsClient(): SettingsClient {
  const settings = (run: () => PromiseLike<unknown>) =>
    call(run) as Promise<unknown> as Promise<SettingsView>;
  return {
    getSettings: (id) =>
      settings(async () => (await services()).Settings.GetSettings({ project_id: id })),
    updateSettings: (id, patch) =>
      settings(async () =>
        (await services()).Settings.UpdateSettings({ project_id: id, ...patch } as never),
      ),
    saveEnvironment: (id, environment) =>
      call(async () =>
        (await services()).Settings.SaveEnvironment({ project_id: id, environment } as never),
      ),
    removeEnvironment: (id, name) =>
      call(async () => (await services()).Settings.RemoveEnvironment({ project_id: id, name })),
    setSecret: (name, value) =>
      call(async () => (await services()).Settings.SetSecret({ name, value })),
    listAgents: () =>
      call(async () => (await services()).Settings.ListAgents()) as Promise<AgentStatus[]>,
    agentConfig: (id, agent, write) =>
      call(async () =>
        (await services()).Settings.AgentConfig({ project_id: id, agent, write }),
      ) as Promise<AgentConfigView>,
  };
}
