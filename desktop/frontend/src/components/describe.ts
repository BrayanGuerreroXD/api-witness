import type { FactView } from "../api/types";
import { messages } from "../messages";

const typeName = (type?: string) => type?.replaceAll("ref:", "") ?? "";

/** The name and detail a table shows for a fact. */
export function describeFact(fact: FactView): { name: string; detail: string } {
  const v = fact.value;
  const need = v.required ? messages.facts.required : messages.facts.optional;
  switch (fact.kind) {
    case "operation":
      return { name: v.method ?? "", detail: v.path ?? "" };
    case "auth":
      return { name: v.name ?? v.scheme ?? messages.facts.required, detail: v.scheme ?? "" };
    case "parameter": {
      // A whole body has no name of its own, and its shape is its schema.
      const detail = [v.location, typeName(v.type ?? v.schema), need];
      return {
        name: v.name ?? fact.subject ?? v.location ?? "",
        detail: detail.filter(Boolean).join(" · "),
      };
    }
    case "schema_field": {
      const detail = [typeName(v.type), v.required === undefined ? "" : need];
      return { name: fact.subject ?? v.name ?? "", detail: detail.filter(Boolean).join(" · ") };
    }
    case "constraint": {
      const args = Object.entries(v.args ?? {}).map(([key, value]) => `${key} ${value}`);
      const extra = [...args, ...(v.enum ?? [])].join(", ");
      return { name: fact.subject ?? "", detail: [v.rule, extra].filter(Boolean).join(": ") };
    }
    case "outcome":
      return {
        name: String(v.status),
        detail: v.condition?.replace("exception:", "throws ") ?? "",
      };
    case "response_schema":
      return { name: typeName(v.schema), detail: v.condition ?? "" };
    case "call":
      return { name: v.to ?? "", detail: v.from ?? "" };
    default:
      return { name: v.name ?? fact.id, detail: v.path ?? "" };
  }
}
