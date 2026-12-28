/* Agents, consent and traces of the fake. No process is ever started. */
import type { InvestigationClient, SettingsClient } from "./client";
import { ApiError } from "./errors";
import { type FakeState, pause } from "./fake-state";
import type { TraceView } from "./types";

export const fakeNotice =
  "ApiWitness starts your installed Claude Code with your account. Excerpts of the code of this " +
  "project are sent to Anthropic. It may cost money. Do you accept this for this project?";

const service = "src/main/java/com/example/users/service/UserService.java";

export function createFakeAgents(
  state: FakeState,
): InvestigationClient & Pick<SettingsClient, "listAgents"> {
  const accepted = new Set<string>();
  const traces = new Map<string, TraceView>();
  const consent = (agent: string) => ({
    agent,
    notice: fakeNotice,
    accepted: accepted.has(agent),
  });
  return {
    listAgents: async () => [
      {
        name: "claude",
        installed: true,
        version: "2.1.353",
        tested: true,
        billing: "uses your Claude subscription",
      },
      {
        name: "opencode",
        installed: true,
        tested: false,
        mcp_only: true,
        message: "installed as a .cmd script, which would start it through a shell",
      },
      {
        name: "codex",
        installed: false,
        tested: false,
        mcp_only: true,
        message: "not checked against the restrictions, so it is not launched",
      },
    ],
    getConsent: async (_project, agent) => consent(agent),
    acceptConsent: async (_project, agent) => {
      accepted.add(agent);
      state.touch("settings");
      return consent(agent);
    },
    investigate: async (_project, gapId, agent, { onProgress, signal }) => {
      if (!accepted.has(agent)) {
        throw new ApiError("consent_required", "the notice was not accepted", "accept it first");
      }
      const stopped = () => new ApiError("cancelled", "the investigation was cancelled");
      const stages = [
        { stage: "preparing", message: `restricting ${agent}` },
        { stage: "running", message: `${agent} reads the code` },
        { stage: "tool", message: "get_source" },
        { stage: "tool", message: "submit_trace" },
      ];
      for (const progress of stages) {
        onProgress(progress);
        await pause(state.stepMs, signal).catch(() => {
          throw stopped();
        });
      }
      const view = { id: "investigation-1", gap_id: gapId, agent, usage: "0.0100 USD, 2 turns" };
      if (state.silentAgent) {
        const words = state.silentAgent;
        return {
          ...view,
          no_answer: true,
          agent_words: words,
          cannot_show: words.split("CANNOT SHOW: ")[1],
          result: { accepted: false, attempts_left: 0 },
        };
      }
      if (state.rejectTraces) {
        const failures = [
          { check: "IN-3", step: 2, message: "the quote is not in the cited lines" },
        ];
        return { ...view, result: { accepted: false, failures, attempts_left: 1 } };
      }
      const id = `trace-${state.next()}`;
      traces.set(id, {
        id,
        agent,
        model: "claude-sonnet",
        created_at: new Date().toISOString(),
        trace: {
          gap_id: gapId,
          conclusion: { kind: "outcome", operation: "POST /api/users", status: 409 },
          steps: [
            {
              from: "UserService.register",
              to: "DuplicateEmailException",
              relation: "throws",
              cite: { path: service, lines: [31, 33], quote: "throw new DuplicateEmailException" },
            },
          ],
          assumptions: ["One implementation of the service is active."],
        },
      });
      for (const operation of state.workspace.operations) {
        for (const gap of operation.gap_details) {
          if (gap.id === gapId) gap.trace_ids = [id];
        }
      }
      state.touch("traces");
      return {
        ...view,
        result: { accepted: true, trace_id: id, fact_ids: ["fact-1"], attempts_left: 3 },
      };
    },
    getTrace: async (_project, id) => {
      const found = traces.get(id);
      if (!found) throw new ApiError("not_found", `there is no trace ${id}`);
      return structuredClone(found);
    },
  };
}
