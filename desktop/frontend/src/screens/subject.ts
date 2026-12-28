/* Turns what was selected into what the evidence panel explains. */
import type { AssertionResult, FactView, GapView, OperationView } from "../api/types";
import { assertionText } from "../components/assertion";
import { describeFact } from "../components/describe";
import type { Subject } from "../components/EvidencePanel";
import type { Workspace } from "../fixtures";
import { messages } from "../messages";

/** Every fact of an operation. */
export function operationFacts(o: OperationView): FactView[] {
  return [
    o.declaration,
    o.parameters,
    o.schema_fields,
    o.constraints,
    o.outcomes,
    o.response_schemas,
    o.calls,
    o.auth,
  ].flatMap((group) => group ?? []);
}

/** Every fact of the workspace, of every operation. */
export function allFacts(workspace: Workspace): FactView[] {
  return workspace.operations.flatMap(operationFacts);
}

export function factSubject(fact: FactView): Subject {
  const { name } = describeFact(fact);
  return {
    title: `${messages.facts.kinds[fact.kind]} ${name}`,
    label: fact.label,
    evidence: fact.evidence ?? [],
    fact,
    conflicts: fact.conflicts ?? undefined,
  };
}

export function resultSubject(result: AssertionResult): Subject {
  return {
    title: assertionText(result.assertion),
    label: result.label,
    evidence: result.evidence ?? [],
  };
}

/** The lines a gap is about, and the places it could continue at. */
export function gapSubject(gap: GapView): Subject {
  const refs = [gap.source, ...(gap.candidates ?? [])].filter((ref) => ref?.path);
  return {
    title: gap.symbol ?? gap.message,
    evidence: refs.map((source) => ({ type: "source" as const, source })),
  };
}
