import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { fixtureWorkspace } from ".";
import { sources } from "./sources";

const root = "../../testdata/spring/users-mvc";

interface Expected {
  operations: string[];
  facts: { id: string; origin: string; path: string; line: number }[];
}

const expected: Expected = JSON.parse(readFileSync(`${root}/expected.json`, "utf8"));
const facts = fixtureWorkspace.operations.flatMap((o) =>
  [
    o.declaration,
    o.parameters,
    o.schema_fields,
    o.constraints,
    o.outcomes,
    o.response_schemas,
    o.calls,
  ].flatMap((group) => group ?? []),
);

describe("fixtures", () => {
  it("lists the operations of the fixture project", () => {
    expect(fixtureWorkspace.operations.map((o) => o.id)).toEqual(expected.operations);
  });

  it.each(Object.entries(sources))("copies %s verbatim", (path, text) => {
    expect(text).toBe(readFileSync(`${root}/${path}`, "utf8").replaceAll("\r\n", "\n"));
  });

  it("states every expected fact with its origin, file and line", () => {
    for (const want of expected.facts) {
      const fact = facts.find((f) => f.id === want.id);
      expect(fact, want.id).toBeDefined();
      expect(fact?.origin, want.id).toBe(want.origin);
      const refs = (fact?.evidence ?? []).map((e) => e.source ?? e.rule?.trigger);
      const covered = refs.some(
        (r) =>
          r?.path === want.path &&
          (r.start_line ?? 0) <= want.line &&
          (r.end_line ?? 0) >= want.line,
      );
      expect(covered, want.id).toBe(true);
    }
  });

  it("cites only facts that exist", () => {
    const ids = new Set(facts.map((f) => f.id));
    for (const scenario of fixtureWorkspace.scenarios) {
      for (const label of scenario.report.labels ?? []) {
        if (label.evidence) expect(ids, label.evidence).toContain(label.evidence);
      }
    }
  });
});
