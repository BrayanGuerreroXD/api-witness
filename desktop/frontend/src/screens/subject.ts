/* Turns what was selected into what the evidence panel explains. */
import type { FactView, Label } from "../api/types";
import type { AssertionResult } from "../api/types-scenarios";
import { assertionText } from "../components/assertion";
import { describeFact } from "../components/describe";
import type { Subject } from "../components/EvidencePanel";
import type { Workspace } from "../fixtures";
import { messages } from "../messages";

/** Every fact of the workspace, of every operation. */
export function allFacts(workspace: Workspace): FactView[] {
  return workspace.operations.flatMap((o) =>
    [
      o.declaration,
      o.parameters,
      o.schema_fields,
      o.constraints,
      o.outcomes,
      o.response_schemas,
      o.calls,
      o.auth,
    ].flatMap((group) => group ?? []),
  );
}

export function factSubject(fact: FactView): Subject {
  const { name } = describeFact(fact);
  return {
    title: `${messages.facts.kinds[fact.kind]} ${name}`,
    label: fact.label,
    evidence: fact.evidence ?? [],
    fact,
    conflicts: fact.conflicts,
  };
}

/** The support of an assertion of a scenario: its label and the cited fact. */
export function citedSubject(
  workspace: Workspace,
  title: string,
  label: Label,
  factId?: string,
): Subject {
  const fact = allFacts(workspace).find((f) => f.id === factId);
  return { title, label, evidence: fact?.evidence ?? [], fact, conflicts: fact?.conflicts };
}

export function resultSubject(result: AssertionResult): Subject {
  return {
    title: assertionText(result.assertion),
    label: result.label,
    evidence: result.evidence ?? [],
  };
}
