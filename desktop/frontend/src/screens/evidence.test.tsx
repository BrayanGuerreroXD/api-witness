import { cleanup, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { createFakeClient } from "../api/fake";
import type { FactKind, FactView, SourceRef } from "../api/types";
import "../components/CodeView";
import { EvidencePanel } from "../components/EvidencePanel";
import { fixtureWorkspace } from "../fixtures";
import { sources } from "../fixtures/sources";
import { messages } from "../messages";
import { allFacts, factSubject } from "./subject";

afterEach(cleanup);

/** The cited references of a fact, in the order the panel shows them. */
const cites = (fact: FactView): SourceRef[] =>
  (fact.evidence ?? []).flatMap((e) =>
    [e.source, ...(e.parts ?? []), e.rule?.trigger, ...(e.trace?.citations ?? [])].filter(
      (ref) => ref !== undefined && ref !== null,
    ),
  );

const facts = allFacts(fixtureWorkspace);
// The fixture project has no authentication, so one is made up for that type.
const [first] = facts as [FactView];
facts.push({ ...first, id: "auth:made-up", kind: "auth", value: { scheme: "bearer" } });

const kinds = [...new Set(facts.map((f) => f.kind))] as FactKind[];
const squeeze = (text: string) => text.replace(/\s+/g, "");

describe("evidence on the fake", () => {
  it("covers every fact type", () => {
    expect(kinds.sort()).toEqual(Object.keys(messages.facts.kinds).sort());
  });

  it.each(kinds)("TestAC_DK_2_shows the file and lines of every %s fact", async (kind) => {
    const client = createFakeClient();
    const source = (ref: SourceRef) => client.getSource("users-mvc", ref);
    for (const fact of facts.filter((f) => f.kind === kind)) {
      const { container } = render(
        <EvidencePanel subject={factSubject(fact)} source={source} onOpen={() => {}} />,
      );
      const refs = cites(fact);
      const want = refs.map((ref) =>
        squeeze(
          (sources[ref.path ?? ""] ?? "")
            .split("\n")
            .slice((ref.start_line ?? 1) - 1, ref.end_line)
            .join(""),
        ),
      );
      for (const ref of refs) {
        const place = messages.evidence.lines(
          ref.path ?? "",
          ref.start_line ?? 1,
          ref.end_line ?? ref.start_line ?? 1,
        );
        expect(screen.getAllByText((_t, el) => el?.textContent === place).length).toBeGreaterThan(
          0,
        );
      }
      await waitFor(() => {
        const viewers = [...container.querySelectorAll(".cm-content")];
        expect(viewers).toHaveLength(refs.length);
        const shown = viewers.map((v) =>
          squeeze([...v.querySelectorAll(".cm-cited")].map((l) => l.textContent).join("")),
        );
        expect(shown).toEqual(want);
      });
      cleanup();
    }
  });
});
