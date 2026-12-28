import { useState } from "react";
import type { ApiClient } from "../api/client";
import { type ApiError, toApiError } from "../api/errors";
import type { AgentStatus, GapView } from "../api/types";
import { Dialog } from "../components/Dialog";
import { ErrorState, Loading } from "../components/States";
import { messages } from "../messages";
import { useResource } from "../state/useResource";

const m = messages.investigation;

interface Props {
  client: ApiClient;
  projectId: string;
  gap: GapView;
  busy: boolean;
  onStart: (agent: string) => void;
  onViewTrace: (traceId: string) => void;
  onClose: () => void;
}

const canRun = (a: AgentStatus) => a.installed && !a.mcp_only && !a.blocked;

/** What is installed, and why an agent cannot be launched. */
export function agentNote(a: AgentStatus): string {
  const notes = [
    !a.installed ? m.notInstalled : a.mcp_only ? m.mcpOnly : "",
    a.version ? m.version(a.version) : "",
    canRun(a) && !a.tested ? m.untested : "",
    a.message ?? "",
  ];
  return notes.filter(Boolean).join(" · ");
}

/** Who pays for a run, or why the billing setting forbids one. */
export function AgentBilling({ agent }: { agent: AgentStatus }) {
  const text = agent.blocked ?? agent.billing;
  return text ? <span className="text-muted text-sm">{text}</span> : null;
}

/** Chooses the agent and shows the notice before anything starts (IN-16). */
export function InvestigateDialog(props: Props) {
  const { client, projectId, gap } = props;
  const agents = useResource("agents", () => client.listAgents());
  const [chosen, setChosen] = useState<string>();
  const [failed, setFailed] = useState<ApiError>();
  const runnable = agents.data?.filter(canRun) ?? [];
  const agent = chosen ?? runnable[0]?.name;
  const consent = useResource(`${projectId}\n${agent ?? ""}`, async () =>
    agent ? await client.getConsent(projectId, agent) : undefined,
  );
  const trace = gap.trace_ids?.at(-1);

  const start = async (name: string, accepted: boolean) => {
    setFailed(undefined);
    try {
      if (!accepted) await client.acceptConsent(projectId, name);
      props.onStart(name);
    } catch (failure) {
      setFailed(toApiError(failure));
    }
  };

  return (
    <Dialog title={m.title} onClose={props.onClose}>
      <p>{gap.message}</p>
      {trace && (
        <button type="button" className="btn self-start" onClick={() => props.onViewTrace(trace)}>
          {m.viewTrace}
        </button>
      )}
      {agents.loading && <Loading />}
      {agents.error && <ErrorState error={agents.error} retry={agents.reload} inline />}
      {agents.data?.length === 0 && <p>{m.none}</p>}
      <fieldset className="flex flex-col gap-1">
        <legend className="heading">{m.agents}</legend>
        {agents.data?.map((a) => (
          <label key={a.name} className="flex items-baseline gap-2">
            <input
              type="radio"
              name="agent"
              disabled={!canRun(a)}
              checked={agent === a.name}
              onChange={() => setChosen(a.name)}
            />
            <span className="font-semibold">{a.name}</span>
            <span className="text-muted text-sm">{agentNote(a)}</span>
            <AgentBilling agent={a} />
          </label>
        ))}
      </fieldset>
      {consent.error && <ErrorState error={consent.error} retry={consent.reload} inline />}
      {agent && consent.data && (
        <section aria-label={m.notice} className="flex flex-col items-start gap-2">
          <h3 className="heading">{m.notice}</h3>
          {/* The notice of the core, whole and unchanged. */}
          <p className="whitespace-pre-wrap">{consent.data.notice}</p>
          {consent.data.accepted && <p className="text-muted text-sm">{m.accepted}</p>}
          {props.busy && <p className="text-warning">{m.busy}</p>}
          <button
            type="button"
            className="btn btn-primary"
            disabled={props.busy}
            onClick={() => start(agent, Boolean(consent.data?.accepted))}
          >
            {consent.data.accepted ? m.start : m.accept}
          </button>
        </section>
      )}
      {failed && <ErrorState error={failed} inline />}
    </Dialog>
  );
}
