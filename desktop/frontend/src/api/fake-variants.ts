/*
 * States of the fake that a browser test opens by address, such as
 * ?fake=empty, so that every designed state can be looked at (DK-8).
 */
import { ApiError } from "./errors";
import type { FakeClient } from "./fake";
import { largeReport } from "./fake-contract";
import type { ScenarioView } from "./types";

const failure = () =>
  Promise.reject(new ApiError("internal", "the data could not be read", "run apiwitness doctor"));
const never = () => new Promise<never>(() => {});

export function variant(client: FakeClient, search: string): FakeClient {
  switch (new URLSearchParams(search).get("fake")) {
    case "empty":
      return {
        ...client,
        listProjects: async () => [],
        listOperations: async () => [],
        listScenarios: async () => [],
        listRuns: async () => [],
        listApprovals: async () => [],
        getProject: async (id) => ({
          ...(await client.getProject(id)),
          frameworks: [],
          operations: 0,
          gaps: 0,
        }),
      };
    case "error":
      return {
        ...client,
        getProject: failure,
        listOperations: failure,
        listScenarios: failure,
        listRuns: failure,
        getSettings: failure,
      };
    case "loading":
      return {
        ...client,
        getProject: never,
        listOperations: never,
        listScenarios: never,
        listRuns: never,
        getSettings: never,
      };
    case "rejected":
      client.state.rejectTraces = true;
      return client;
    case "large":
      return large(client);
    default:
      return client;
  }
}

/** 1,000 operations and 5,000 scenarios, for the limits of large projects. */
function large(client: FakeClient): FakeClient {
  const operations = Array.from({ length: 1000 }, (_, i) => ({
    id: `GET /api/items/${i}`,
    method: "GET",
    path: `/api/items/${i}`,
    facts: 1,
    gaps: 0,
    stale_facts: 0,
  }));
  const scenarios = Array.from({ length: 5000 }, (_, i) => ({
    id: `scenario-${i}`,
    name: `Scenario ${i}`,
    file: `scenario-${i}.scenario.yaml`,
    draft: false,
    approved: true,
  }));
  const [first] = client.state.scenarios;
  const [example] = client.state.workspace.operations;
  return {
    ...client,
    listOperations: async () => operations,
    getOperation: async (project, id) => ({
      ...(await client.getOperation(project, example?.id ?? id)),
      id,
      path: id.slice(4),
    }),
    // As large as dispatch compared with --base-path /api/v1.
    compareContract: async () => largeReport(),
    listScenarios: async () => scenarios,
    getScenario: async (_project, id) => ({
      ...(structuredClone(first) as ScenarioView),
      id,
      name: id,
    }),
  };
}
