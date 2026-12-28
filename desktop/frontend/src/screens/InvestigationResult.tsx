import { Dialog } from "../components/Dialog";
import { visible } from "../components/visible";
import { messages } from "../messages";
import type { Investigation } from "../state/useInvestigation";

const m = messages.investigation;

/** Whether the trace passed, why not, what the agent said and what it cost. */
export function InvestigationResult({
  investigation,
  onViewTrace,
}: {
  investigation: Investigation;
  onViewTrace: (traceId: string) => void;
}) {
  const { result } = investigation;
  if (!result) return null;
  const { view } = result;
  const { result: verdict, usage, no_answer: noAnswer } = view;
  const trace = verdict.trace_id;
  const title = noAnswer ? m.noAnswer_title : m.rejected_title;
  return (
    <Dialog title={verdict.accepted ? m.accepted_title : title} onClose={investigation.dismiss}>
      {verdict.accepted && <p>{m.acceptedText(verdict.fact_ids?.length ?? 0)}</p>}
      {noAnswer && <p>{m.noAnswerText}</p>}
      {!verdict.accepted && !noAnswer && (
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
      {view.cannot_show && (
        <p>
          {m.cannotShow} {visible(view.cannot_show)}
        </p>
      )}
      {view.agent_words && (
        <figure className="flex flex-col gap-1">
          <figcaption className="text-muted text-sm">{m.agentWords}</figcaption>
          <blockquote className="max-h-40 overflow-auto whitespace-pre-wrap break-words border-line border-l-2 pl-2 text-sm">
            {visible(view.agent_words)}
          </blockquote>
        </figure>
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
