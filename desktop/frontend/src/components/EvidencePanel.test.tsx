import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { fixtureWorkspace } from "../fixtures";
import "./CodeView";
import { EvidencePanel, type Subject } from "./EvidencePanel";

afterEach(cleanup);

const source = fixtureWorkspace.source;
const facts = fixtureWorkspace.operations.flatMap((o) => [
  ...(o.outcomes ?? []),
  ...(o.constraints ?? []),
]);

function subject(id: string): Subject {
  const fact = facts.find((f) => f.id === id);
  if (!fact) throw new Error(id);
  return { title: id, label: fact.label, evidence: fact.evidence ?? [], fact };
}

describe("EvidencePanel", () => {
  it("invites a selection", () => {
    render(<EvidencePanel source={source} onOpen={() => {}} />);
    expect(screen.getByText(/Select a fact/)).toBeDefined();
  });

  it("TestAC_DK_2_shows the file and the cited lines of a rule", async () => {
    const onOpen = vi.fn();
    const { container } = render(
      <EvidencePanel
        subject={subject("outcome:POST /api/users:invalid_input:400")}
        source={source}
        onOpen={onOpen}
      />,
    );
    expect(screen.getByText("Framework rule spring.valid-body.400")).toBeDefined();
    expect(screen.getByText(/UserController\.java:51$/)).toBeDefined();
    await waitFor(() =>
      expect(container.querySelector(".cm-cited")?.textContent).toContain("@Valid @RequestBody"),
    );
    fireEvent.click(screen.getByRole("button", { name: "Open in editor" }));
    expect(onOpen).toHaveBeenCalledWith(expect.objectContaining({ start_line: 51 }));
  });

  it("says when nothing supports a guess", () => {
    const id = "constraint:PageResponse<UserResponse>.items:order_name";
    render(<EvidencePanel subject={subject(id)} source={source} onOpen={() => {}} />);
    expect(screen.getByText(/Treat it as a guess/)).toBeDefined();
  });

  it("says when the source is not available", () => {
    const id = "outcome:GET /api/users/{id}:not_found:404";
    render(<EvidencePanel subject={subject(id)} source={() => undefined} onOpen={() => {}} />);
    expect(screen.getByText("The source is not available.")).toBeDefined();
  });
});
