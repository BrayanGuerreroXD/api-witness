/** The data the prototype runs on until the screens call the core (T25). */
import type { OperationView, ProjectView, SourceRef, SourceView } from "../api/types";
import type { ApprovalView, Run, ScenarioView } from "../api/types-scenarios";
import { excerpt } from "./excerpt";
import { operations } from "./operations";
import { approvals, runs } from "./runs";
import { scenarios } from "./scenarios";

/** Everything the screens show. */
export interface Workspace {
  project: ProjectView;
  operations: OperationView[];
  scenarios: ScenarioView[];
  runs: Run[];
  approvals: ApprovalView[];
  source: (ref: SourceRef) => SourceView | undefined;
}

const sum = (pick: (o: OperationView) => number) => operations.reduce((n, o) => n + pick(o), 0);

export const fixtureWorkspace: Workspace = {
  project: {
    id: "users-mvc",
    name: "users-mvc",
    root: "testdata/spring/users-mvc",
    frameworks: [
      {
        name: "Spring Boot",
        version: "3.3.4",
        evidence: { path: "pom.xml", start_line: 7, end_line: 7 },
      },
    ],
    operations: operations.length,
    facts: sum((o) => o.facts),
    gaps: sum((o) => o.gaps?.length ?? 0),
    stale_facts: sum((o) => o.stale_facts),
    analyzed_at: "2026-12-27T13:58:00Z",
  },
  operations,
  scenarios,
  runs,
  approvals,
  source: excerpt,
};
