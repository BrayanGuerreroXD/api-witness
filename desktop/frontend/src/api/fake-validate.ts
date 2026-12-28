/* The part of the validation rules the fake needs; the core decides for real. */
import type { Workspace } from "../fixtures";
import type { AssertionLabel, FactView, Issue, Scenario, ValidationReport } from "./types";

export function validate(workspace: Workspace, scenario: Scenario): ValidationReport {
  const issues: Issue[] = [];
  const labels: AssertionLabel[] = [];
  const seen = new Set<string>();
  (scenario.steps ?? []).forEach((step, i) => {
    const operation = workspace.operations.find((o) => o.id === step.operation);
    const facts: FactView[] = [
      ...(operation?.outcomes ?? []),
      ...(operation?.response_schemas ?? []),
      ...(operation?.schema_fields ?? []),
      ...(operation?.constraints ?? []),
    ];
    const add = (severity: "error" | "warning", code: string, path: string, message: string) =>
      issues.push({ severity, code, step_id: step.id, path, message });
    if (seen.has(step.id)) {
      add("error", "duplicate_step", `steps[${i}].id`, `step id "${step.id}" is used twice`);
    }
    seen.add(step.id);
    (step.assert ?? []).forEach((assertion, index) => {
      const path = `steps[${i}].assert[${index}]`;
      const fact = facts.find((f) => f.id === assertion.evidence);
      const mark = (value: AssertionLabel["label"]) =>
        labels.push({ step_id: step.id, index, label: value, evidence: fact?.id });
      if (assertion.max_ms != null) {
        mark("User limit");
        return;
      }
      if (assertion.evidence && !fact) {
        add("error", "unknown_evidence", path, `no fact is called ${assertion.evidence}`);
      } else if (fact && assertion.status != null && fact.value.status !== assertion.status) {
        add("error", "evidence_mismatch", path, `the fact says ${fact.value.status}`);
      }
      if (fact) {
        mark(fact.label);
        return;
      }
      mark("Needs review");
      const match = facts.find((f) => f.kind === "outcome" && f.value.status === assertion.status);
      issues.push({
        severity: "warning",
        code: "unbacked_assertion",
        step_id: step.id,
        path,
        message: "Nothing proves this assertion.",
        suggestion: match?.id,
      });
    });
  });
  return { valid: !issues.some((i) => i.severity === "error"), issues, labels };
}
