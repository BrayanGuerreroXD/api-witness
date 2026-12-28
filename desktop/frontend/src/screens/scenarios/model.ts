/* Pure changes to a scenario, used by the step editor. */
import type { Assertion, Scenario, Step } from "../../api/types";

export const valueText = (value: unknown): string =>
  typeof value === "string" ? value : JSON.stringify(value);

/** Text becomes a number or boolean only where the file did not hold a string. */
export function parseValue(text: string, previous: unknown): unknown {
  if (typeof previous === "string") return text;
  if (/^(-?\d+(\.\d+)?|true|false|null)$/.test(text)) return JSON.parse(text);
  return text;
}

/** Renames a key and keeps the order of the others. */
export function renameKey<T>(map: Record<string, T>, from: string, to: string): Record<string, T> {
  return Object.fromEntries(Object.entries(map).map(([k, v]) => [k === from ? to : k, v]));
}

export function removeKey<T>(map: Record<string, T>, key: string): Record<string, T> {
  return Object.fromEntries(Object.entries(map).filter(([k]) => k !== key));
}

/** An empty map is written as no key at all. */
export const orNone = <T extends object>(map: T): T | undefined =>
  Object.keys(map).length ? map : undefined;

export const assertionKinds = [
  "status",
  "exists",
  "type",
  "in",
  "equals",
  "header",
  "max_ms",
] as const;
export type AssertionKind = (typeof assertionKinds)[number];

export function kindOf(a: Assertion): AssertionKind {
  if (a.status != null) return "status";
  if (a.max_ms != null) return "max_ms";
  if (a.header !== undefined) return "header";
  if (a.equals !== undefined) return "equals";
  if (a.in != null) return "in";
  if (a.type !== undefined) return "type";
  return "exists";
}

/** A new assertion of a kind, keeping the field and the cited fact. */
export function ofKind(kind: AssertionKind, from: Assertion = {}): Assertion {
  const body = from.body ?? "id";
  const kept = from.evidence ? { evidence: from.evidence } : {};
  const made: Record<AssertionKind, Assertion> = {
    status: { status: 200 },
    exists: { body, exists: true },
    type: { body, type: "string" },
    in: { body, in: [] },
    equals: { body, equals: "" },
    header: { header: "Location" },
    max_ms: { max_ms: 1000 },
  };
  return { ...made[kind], ...kept };
}

export function withStep(s: Scenario, index: number, step: Step): Scenario {
  return { ...s, steps: s.steps.map((old, i) => (i === index ? step : old)) };
}

export function moveStep(s: Scenario, index: number, by: -1 | 1): Scenario {
  const steps = [...s.steps];
  const [step] = steps.splice(index, 1);
  if (step) steps.splice(index + by, 0, step);
  return { ...s, steps };
}

export function addStep(s: Scenario, operation: string): Scenario {
  let n = s.steps.length + 1;
  while (s.steps.some((step) => step.id === `step-${n}`)) n++;
  return { ...s, steps: [...s.steps, { id: `step-${n}`, operation, condition: "success" }] };
}
