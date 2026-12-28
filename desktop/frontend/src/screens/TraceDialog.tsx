import { useCallback } from "react";
import type { ApiClient } from "../api/client";
import type { SourceRef } from "../api/types";
import { Dialog } from "../components/Dialog";
import { EvidenceLabel } from "../components/EvidenceLabel";
import { Excerpt } from "../components/EvidencePanel";
import { formatTime } from "../components/format";
import { ErrorState, Loading } from "../components/States";
import { messages } from "../messages";
import { useResource } from "../state/useResource";

const m = messages.trace;

interface Props {
  client: ApiClient;
  projectId: string;
  traceId: string;
  onOpenSource: (path: string, line: number) => void;
  onClose: () => void;
}

/** An accepted trace: every link with the code that shows it. */
export function TraceDialog({ client, projectId, traceId, onOpenSource, onClose }: Props) {
  const trace = useResource(traceId, () => client.getTrace(projectId, traceId));
  const source = useCallback(
    (ref: SourceRef) => client.getSource(projectId, ref),
    [client, projectId],
  );
  const view = trace.data;
  const conclusion = view && Object.entries(view.trace.conclusion);
  return (
    <Dialog title={`${m.title} ${traceId}`} onClose={onClose} wide>
      {trace.loading && <Loading />}
      {trace.error && <ErrorState error={trace.error} retry={trace.reload} inline />}
      {view && (
        <>
          <EvidenceLabel label="Traced by agent" />
          <p>
            {m.by(view.agent, view.model)} · {formatTime(view.created_at)}
          </p>
          <p className="text-muted text-sm">{m.facts}</p>
          <section aria-label={m.conclusion}>
            <h3 className="heading">{m.conclusion}</h3>
            <dl className="grid grid-cols-[auto_1fr] gap-x-3 font-mono text-sm">
              {conclusion?.map(([key, value]) => (
                <div key={key} className="contents">
                  <dt className="text-muted">{key}</dt>
                  <dd className="wrap-anywhere">{String(value)}</dd>
                </div>
              ))}
            </dl>
          </section>
          <section aria-label={m.links} className="flex flex-col gap-3">
            <h3 className="heading">{m.links}</h3>
            {view.trace.steps.map((step, i) => (
              <article
                key={`${step.from}-${step.to}-${step.relation}`}
                className="flex flex-col gap-1"
              >
                <h4 className="break-all font-mono font-semibold text-sm">
                  {m.link(i + 1, step.from, step.to, step.relation)}
                </h4>
                <Excerpt
                  cite={{
                    path: step.cite.path,
                    start_line: step.cite.lines[0],
                    end_line: step.cite.lines[1],
                  }}
                  source={source}
                  onOpen={(ref) => onOpenSource(ref.path ?? "", ref.start_line ?? 1)}
                />
              </article>
            ))}
          </section>
          <section aria-label={m.assumptions}>
            <h3 className="heading">{m.assumptions}</h3>
            {view.trace.assumptions?.length ? (
              <ul className="list-disc pl-4">
                {view.trace.assumptions.map((text) => (
                  <li key={text}>{text}</li>
                ))}
              </ul>
            ) : (
              <p className="text-muted">{m.noAssumptions}</p>
            )}
          </section>
        </>
      )}
    </Dialog>
  );
}
