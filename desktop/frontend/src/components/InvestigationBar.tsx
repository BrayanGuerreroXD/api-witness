import { messages } from "../messages";
import type { Investigation } from "../state/useInvestigation";
import { ErrorState } from "./States";

const m = messages.investigation;

/** Progress of the running investigation, with stop, or why it failed. */
export function InvestigationBar({ investigation }: { investigation: Investigation }) {
  const { running, error } = investigation;
  if (!running) {
    if (!error) return null;
    return <ErrorState error={error} retry={investigation.dismiss} inline />;
  }
  const { progress, agent, tools, stopping } = running;
  const stage = progress ? (m.stages[progress.stage] ?? progress.stage) : m.stages.preparing;
  return (
    <div className="flex flex-wrap items-center gap-3 border-line border-b bg-raised px-3 py-1.5">
      <span className="font-semibold">{m.running(agent)}</span>
      <progress aria-label={m.running(agent)} />
      <span role="status" className="min-w-0 flex-1 text-muted text-sm">
        {stopping ? m.stopping : `${stage}: ${progress?.message ?? ""} · ${m.calls(tools)}`}
      </span>
      <button type="button" className="btn" disabled={stopping} onClick={investigation.stop}>
        {m.stop}
      </button>
    </div>
  );
}
