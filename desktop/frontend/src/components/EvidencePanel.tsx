import { ExternalLink } from "lucide-react";
import { useEffect, useState } from "react";
import { toApiError } from "../api/errors";
import type { Evidence, FactView, Label, SourceRef, SourceView } from "../api/types";
import { messages } from "../messages";
import { Breakable } from "./Breakable";
import { EvidenceLabel } from "./EvidenceLabel";
import { CodeView } from "./LazyCodeView";
import { Marks } from "./Marks";

/** What the panel explains: a fact, or the support of an assertion. */
export interface Subject {
  title: string;
  /** A gap has no label: it is what is not known. */
  label?: Label;
  evidence: Evidence[];
  fact?: FactView;
  conflicts?: string[];
}

interface Props {
  subject?: Subject;
  /** Reads the cited lines; a new function reads them again. */
  source: (ref: SourceRef) => SourceView | undefined | Promise<SourceView | undefined>;
  onOpen: (ref: SourceRef) => void;
}

type Loaded = { view?: SourceView; problem?: string };

/** The excerpt of a citation; a reload keeps the old one until the new arrives. */
function useExcerpt(cite: SourceRef, source: Props["source"]): Loaded | undefined {
  const [loaded, setLoaded] = useState<Loaded & { key: string }>();
  const { path, start_line, end_line } = cite;
  const key = `${path}:${start_line}-${end_line}`;

  // biome-ignore lint/correctness/useExhaustiveDependencies: key names the cited lines.
  useEffect(() => {
    let current = true;
    const set = (next: Loaded) => current && setLoaded({ key, ...next });
    const answer = source({ path, start_line, end_line });
    if (answer instanceof Promise) {
      answer.then(
        (view) => set({ view }),
        (error) => set({ problem: toApiError(error).message }),
      );
    } else set({ view: answer });
    return () => {
      current = false;
    };
  }, [key, source]);

  return loaded?.key === key ? loaded : undefined;
}

/** The cited lines of one reference, with a way to the editor. */
export function Excerpt({ cite, source, onOpen }: { cite: SourceRef } & Omit<Props, "subject">) {
  const loaded = useExcerpt(cite, source);
  const view = loaded?.view;
  const start = cite.start_line ?? 1;
  const end = cite.end_line ?? start;
  const place = messages.evidence.lines(cite.path ?? "", start, end);
  return (
    <div className="flex flex-col gap-1">
      <p className="break-words font-mono text-muted text-sm">
        <Breakable text={place} />
      </p>
      {view ? (
        <CodeView
          text={view.untrusted_text}
          label={messages.code.label(place)}
          language={cite.path?.endsWith(".java") ? "java" : "text"}
          firstLine={view.start_line}
          highlight={{ from: start, to: end }}
        />
      ) : loaded ? (
        <p>{loaded.problem ?? messages.evidence.missing}</p>
      ) : (
        <p className="text-muted text-sm">{messages.states.loading}</p>
      )}
      <button type="button" className="btn self-start" onClick={() => onOpen(cite)}>
        <ExternalLink aria-hidden="true" size={13} />
        {messages.evidence.openInEditor}
      </button>
    </div>
  );
}

function Record({ record, ...rest }: { record: Evidence } & Omit<Props, "subject">) {
  const { rule, trace, contract } = record;
  const cites = [
    record.source,
    ...(record.parts ?? []),
    rule?.trigger,
    ...(trace?.citations ?? []),
  ];
  const title = rule
    ? messages.evidence.rule(rule.id)
    : trace
      ? messages.evidence.trace(trace.id, trace.agent, trace.model)
      : contract
        ? messages.evidence.contract
        : messages.evidence.source;
  return (
    <section className="flex flex-col gap-2">
      <h3 className="heading">{title}</h3>
      {rule && <p className="text-muted text-sm">{messages.evidence.trigger}</p>}
      {contract && <p className="font-mono">{`${contract.path}#${contract.pointer}`}</p>}
      {cites.map(
        (cite) => cite && <Excerpt key={`${cite.path}:${cite.start_line}`} cite={cite} {...rest} />,
      )}
      {trace?.assumptions?.length ? (
        <div>
          <p className="heading">{messages.evidence.assumptions}</p>
          <ul className="list-disc pl-4">
            {trace.assumptions.map((text) => (
              <li key={text}>{text}</li>
            ))}
          </ul>
        </div>
      ) : null}
    </section>
  );
}

/** Shows why something is believed, at the exact lines. */
export function EvidencePanel({ subject, source, onOpen }: Props) {
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <h2 className="heading border-line border-b bg-raised px-3 py-2">
        {messages.evidence.title}
      </h2>
      {subject ? (
        <div className="relative flex flex-col gap-4 overflow-auto p-3">
          <div className="flex flex-col items-start gap-1">
            <p className="break-all font-mono font-semibold">{subject.title}</p>
            {subject.label && <EvidenceLabel label={subject.label} />}
            {subject.fact && <Marks fact={subject.fact} />}
          </div>
          {subject.evidence.length === 0 && <p>{messages.evidence.unsupported}</p>}
          {subject.evidence.map((record, i) => (
            <Record
              // biome-ignore lint/suspicious/noArrayIndexKey: records have no identity of their own.
              key={`${subject.title}-${i}`}
              record={record}
              source={source}
              onOpen={onOpen}
            />
          ))}
          {subject.conflicts?.length ? (
            <div>
              <h3 className="heading">{messages.evidence.conflictsWith}</h3>
              <ul>
                {subject.conflicts.map((id) => (
                  <li key={id} className="break-all font-mono text-sm">
                    {id}
                  </li>
                ))}
              </ul>
            </div>
          ) : null}
        </div>
      ) : (
        <p className="p-3 text-muted">{messages.evidence.none}</p>
      )}
    </div>
  );
}
