/*
 * Short constructors for fixture facts. The core computes origin and label; the
 * fixtures state them the way the core would answer.
 */
import type { Evidence, FactKind, FactView, Label, Origin, SourceRef, Value } from "../api/types";

const base = "src/main/java/com/example/users/";

/** A reference to lines of the fixture project, by short path. */
export function at(file: string, start: number, end = start): SourceRef {
  return { path: base + file, start_line: start, end_line: end };
}

export const controller = "web/UserController.java";
export const service = "service/UserService.java";
export const handler = "web/ApiExceptionHandler.java";
export const createDto = "web/dto/CreateUserRequest.java";
export const updateDto = "web/dto/UpdateUserRequest.java";
export const addressDto = "web/dto/AddressRequest.java";
export const responseDto = "web/dto/UserResponse.java";
export const pageDto = "web/dto/PageResponse.java";
export const repository = "repository/UserRepository.java";
export const role = "domain/Role.java";

/** How a fact is supported. */
export interface Support {
  origin: Origin;
  evidence: Evidence[];
}

const labels: Record<Origin, Label> = {
  declared: "Declared",
  derived: "Derived",
  framework_rule: "Framework rule",
  agent_traced: "Traced by agent",
  hypothesis: "Needs review",
};

export function declared(ref: SourceRef): Support {
  return { origin: "declared", evidence: [{ type: "source", source: ref }] };
}

export function derived(...refs: SourceRef[]): Support {
  return { origin: "derived", evidence: refs.map((source) => ({ type: "source", source })) };
}

export function rule(id: string, trigger: SourceRef): Support {
  const ref = { id, framework: "spring-boot", detected_version: "3.3.4", trigger };
  return { origin: "framework_rule", evidence: [{ type: "rule", rule: ref }] };
}

export function traced(id: string, citations: SourceRef[], assumptions: string[]): Support {
  const trace = { id, agent: "claude-code", model: "claude-sonnet", citations, assumptions };
  return { origin: "agent_traced", evidence: [{ type: "trace", trace }] };
}

export const unsupported: Support = { origin: "hypothesis", evidence: [] };

/** Builds one fact; extra sets marks such as stale or observation. */
export function fact(
  id: string,
  kind: FactKind,
  value: Value,
  support: Support,
  extra: Partial<FactView> = {},
): FactView {
  return {
    id,
    kind,
    value,
    origin: support.origin,
    label: labels[support.origin],
    stale: false,
    evidence: support.evidence.map((e, i) => ({ id: `${id}#${i + 1}`, ...e })),
    ...extra,
  };
}
