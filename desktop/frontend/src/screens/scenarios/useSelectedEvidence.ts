import { useCallback } from "react";
import type { ApiClient } from "../../api/client";
import type { SourceRef, Step, ValidationReport } from "../../api/types";
import { assertionText } from "../../components/assertion";
import type { Subject } from "../../components/EvidencePanel";
import { useResource } from "../../state/useResource";
import { operationFacts } from "../subject";

export interface Selection {
  step: string;
  assertion: number;
}

interface Options {
  client: ApiClient;
  projectId: string;
  revision: number;
  steps: Step[];
  report: ValidationReport;
  selected?: Selection;
}

/** What supports the chosen assertion: its label and the cited fact. */
export function useSelectedEvidence(options: Options) {
  const { client, projectId, revision, steps, report, selected } = options;
  const step = steps.find((s) => s.id === selected?.step);
  const assertion = step?.assert?.[selected?.assertion ?? -1];
  const label = report.labels?.find(
    (l) => l.step_id === selected?.step && l.index === selected?.assertion,
  );
  const operation = step?.operation ?? "";
  const facts = useResource(
    `${projectId}\n${operation}`,
    async () => (operation ? operationFacts(await client.getOperation(projectId, operation)) : []),
    revision,
  );
  // biome-ignore lint/correctness/useExhaustiveDependencies: revision renews the function.
  const source = useCallback(
    (ref: SourceRef) => client.getSource(projectId, ref),
    [client, projectId, revision],
  );

  const fact = facts.data?.find((f) => f.id === label?.evidence);
  const subject: Subject | undefined =
    assertion && label
      ? {
          title: assertionText(assertion),
          label: label.label,
          evidence: fact?.evidence ?? [],
          fact,
          conflicts: fact?.conflicts ?? undefined,
        }
      : undefined;
  return { source, subject };
}
