/* Scenario files of the fake, with a small validator. */
import type { ScenarioClient } from "./client";
import { ApiError } from "./errors";
import type { FakeState } from "./fake-state";
import { validate } from "./fake-validate";
import type { Scenario, ScenarioContent, ScenarioView } from "./types";

// JSON is valid YAML, and the fake needs no other writer.
const text = (s: Scenario) => JSON.stringify(s, null, 2);

export function createFakeScenarios(state: FakeState) {
  const hash = () => `sha256:fake${state.next()}`;
  const find = (id: string, draft?: boolean) => {
    const found = state.scenarios.find(
      (s) => s.id === id && (draft === undefined || s.draft === draft),
    );
    if (!found) throw new ApiError("not_found", `there is no scenario ${id}`);
    return found;
  };
  const check = (scenario: Scenario) => validate(state.workspace, scenario);
  const parse = (content: ScenarioContent, fallback?: Scenario): Scenario => {
    if ("scenario" in content) return content.scenario;
    if (content.yaml.trimStart().startsWith("{")) return JSON.parse(content.yaml);
    // The fake reads no YAML: only the name follows the text.
    const name = /^name: (.*)$/m.exec(content.yaml)?.[1];
    if (!fallback || !name) throw new ApiError("validation_failed", "the text is not a scenario");
    return { ...fallback, name };
  };
  const store = (view: ScenarioView) => {
    const at = state.scenarios.findIndex((s) => s.id === view.id);
    if (at < 0) state.scenarios.push(view);
    else state.scenarios[at] = view;
    state.settings.scenario_folder.files = state.scenarios.length;
    state.touch("scenarios");
    return structuredClone(view);
  };

  const client: ScenarioClient = {
    listScenarios: async () =>
      state.scenarios.map(({ id, name, file, created_by, draft, approved, problem }) => ({
        id,
        name,
        file,
        created_by,
        draft,
        approved,
        problem,
      })),
    getScenario: async (_project, id, draft) => structuredClone(find(id, draft)),
    newScenario: async (_project, name, operations) => {
      const id = name.toLowerCase().replace(/[^a-z0-9]+/g, "-") || "scenario";
      const scenario: Scenario = {
        schema: "apiwitness.scenario/v1",
        id,
        name,
        steps: operations.map((operation, i) => {
          const found = state.workspace.operations.find((o) => o.id === operation);
          const success = found?.outcomes?.find((f) => f.value.condition === "success");
          return {
            id: `step-${i + 1}`,
            operation,
            condition: "success",
            assert: success ? [{ status: success.value.status, evidence: success.id }] : [],
          };
        }),
      };
      return {
        id,
        name,
        file: "",
        draft: false,
        approved: false,
        hash: "",
        yaml: text(scenario),
        scenario,
        report: check(scenario),
      };
    },
    validateScenario: async (_project, content) => {
      const scenario = parse(content, "scenario" in content ? content.scenario : undefined);
      const stored = state.scenarios.find((s) => s.id === scenario.id);
      const lost = "scenario" in content && Boolean(stored?.yaml.includes("\n#"));
      return { ...check(scenario), comments_lost: lost };
    },
    saveScenario: async (_project, content, expected) => {
      const given = "scenario" in content ? content.scenario.id : undefined;
      const stored = state.scenarios.find(
        (s) => s.id === (given ?? parseId(content)) && (expected === "" || !s.draft),
      );
      if (expected === "" && stored) {
        throw new ApiError("already_exists", "a scenario with this id exists", "choose another id");
      }
      if (expected !== "" && stored?.hash !== expected) {
        throw new ApiError("conflict", "the file changed since it was opened", "read it again");
      }
      const scenario = parse(content, stored?.scenario);
      return store({
        id: scenario.id,
        name: scenario.name,
        file: `${scenario.id}.scenario.yaml`,
        created_by: scenario.created_by,
        draft: false,
        approved: !scenario.created_by,
        hash: hash(),
        yaml: "yaml" in content ? content.yaml : text(scenario),
        scenario,
        report: check(scenario),
      });
    },
    approveDraft: async (_project, id, expected) => {
      const found = find(id);
      if (found.hash !== expected) {
        throw new ApiError("conflict", "the scenario changed since it was read", "read it again");
      }
      return store({ ...found, draft: false, approved: true, file: `${id}.scenario.yaml` });
    },
    rejectDraft: async (_project, id) => {
      const found = find(id, true);
      state.scenarios.splice(state.scenarios.indexOf(found), 1);
      state.touch("scenarios");
    },
    setScenarioFolder: async (_project, dir, existing) => {
      const folder = state.settings.scenario_folder;
      if (folder.files > 0 && !existing) {
        throw new ApiError("invalid_input", "choose move or keep", "choose what happens to files");
      }
      if (existing === "keep") {
        state.scenarios.length = 0;
      }
      state.settings.scenario_folder = { dir, source: "project", files: state.scenarios.length };
      state.touch("settings");
      return { ...state.settings.scenario_folder };
    },
    exportPostman: async (_project, id, environment) => ({
      files: [
        `${state.settings.exports_dir}\\${id}.postman_collection.json`,
        ...(environment
          ? [`${state.settings.exports_dir}\\${environment}.postman_environment.json`]
          : []),
      ],
      unsupported: find(id)
        .scenario.steps.filter((s) => s.always)
        .map((s) => ({
          step_id: s.id,
          feature: "always",
          message: "Postman does not run a step after a failure",
        })),
    }),
  };

  const parseId = (content: ScenarioContent) =>
    "yaml" in content ? (/^id: (.*)$/m.exec(content.yaml)?.[1] ?? "") : content.scenario.id;

  const editOutside = (id: string, rename: string) => {
    const found = find(id);
    const scenario = { ...found.scenario, name: rename };
    Object.assign(found, { name: rename, scenario, yaml: text(scenario), hash: hash() });
  };
  return { client, editOutside };
}
