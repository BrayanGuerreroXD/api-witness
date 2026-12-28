import { Dialog } from "../components/Dialog";
import { messages } from "../messages";
import type { Investigation } from "../state/useInvestigation";

const m = messages.investigation;

/** Whether the trace passed, why not, and what the agent says it cost. */
export function InvestigationResult({
  investigation,
  onViewTrace,
}: {
  investigation: Investigation;
  onViewTrace: (traceId: string) => void;
}) {
  const { result } = investigation;
  if (!result) return null;
  const { result: verdict, usage } = result.view;
  const trace = verdict.trace_id;
  return (
    <Dialog
      title={verdict.accepted ? m.accepted_title : m.rejected_title}
      onClose={investigation.dismiss}
    >
      {verdict.accepted ? (
        <p>{m.acceptedText(verdict.fact_ids?.length ?? 0)}</p>
      ) : (
        <>
          <p>{m.rejectedText}</p>
          <ul className="list-disc pl-4">
            {verdict.failures?.map((f) => (
              <li key={`${f.check}-${f.step}-${f.message}`}>
                <span className="font-mono text-sm">{m.check(f.check, f.step)}</span>: {f.message}
              </li>
            ))}
          </ul>
          <p className="text-muted text-sm">{m.attempts(verdict.attempts_left)}</p>
        </>
      )}
      <p className="text-muted text-sm">{usage ? m.cost(usage) : m.noCost}</p>
      {verdict.accepted && trace && (
        <button
          type="button"
          className="btn btn-primary self-start"
          onClick={() => onViewTrace(trace)}
        >
          {m.viewTrace}
        </button>
      )}
    </Dialog>
  );
}
