import type { ReactNode } from "react";
import type { BasePathHint, ContractEntry, ContractReport } from "../api/contract";
import type { FactView, GapView, SourceRef } from "../api/types";
import { describeFact } from "../components/describe";
import { EvidenceLabel } from "../components/EvidenceLabel";
import { messages } from "../messages";
import { contractMessages as m } from "../messages-contract";

type OpenSource = (path: string, line: number) => void;
type Gap = Pick<GapView, "id" | "reason" | "message">;

/** The counts and the three groups of a comparison. */
export function Report({
  report,
  onOpenSource,
  onApply,
}: {
  report: ContractReport;
  onOpenSource: OpenSource;
  onApply: (hint: BasePathHint) => void;
}) {
  const different = report.different ?? [];
  return (
    <>
      <p className="break-all">{m.file(report.path, report.version, report.operations)}</p>
      <p>
        {m.operations(
          report.compared.both,
          report.compared.only_in_code,
          report.compared.only_in_contract,
        )}
      </p>
      <p className="text-muted">{m.facts(different.length, report.matched)}</p>
      {report.base_path_hint && (
        <Offer hint={report.base_path_hint} both={report.compared.both} onApply={onApply} />
      )}
      {report.notes?.length ? (
        <Group title={m.notRead} count={report.notes.length}>
          {report.notes.map((note) => (
            <li key={`${note.file} ${note.pointer} ${note.message}`} className="break-words">
              {[note.file, note.pointer].filter(Boolean).join(" ")}: {note.message}
            </li>
          ))}
        </Group>
      ) : null}
      <Group title={m.different} count={different.length}>
        {different.map((d) => (
          <li key={`${d.code.id} ${d.contract.id}`} className="rounded border border-line p-2">
            <h3 className="break-words font-medium">{subject(d.code)}</h3>
            <p className="text-warning">{m.differs((d.fields ?? []).join(", "))}</p>
            <Side name={m.codeSide} fact={d.code} onOpenSource={onOpenSource} />
            <Side name={m.contractSide} fact={d.contract} onOpenSource={onOpenSource} />
            <Gaps gaps={d.gaps} />
          </li>
        ))}
      </Group>
      <Only
        title={m.onlyCode}
        side={m.codeSide}
        entries={report.only_in_code ?? []}
        onOpenSource={onOpenSource}
      />
      <Only
        title={m.onlyContract}
        side={m.contractSide}
        entries={report.only_in_contract ?? []}
        onOpenSource={onOpenSource}
      />
      {report.gaps?.length ? (
        <section>
          <h2 className="font-semibold">{m.mayHide}</h2>
          <Gaps gaps={report.gaps} />
        </section>
      ) : null}
    </>
  );
}

function Group(props: { title: string; count: number; children: ReactNode }) {
  const title = m.section(props.title, props.count);
  return (
    <section aria-label={title}>
      <h2 className="font-semibold">{title}</h2>
      {props.count === 0 ? (
        <p className="text-muted">{m.nothing}</p>
      ) : (
        <ul className="flex flex-col gap-2">{props.children}</ul>
      )}
    </section>
  );
}

function Only(props: {
  title: string;
  side: string;
  entries: ContractEntry[];
  onOpenSource: OpenSource;
}) {
  return (
    <Group title={props.title} count={props.entries.length}>
      {props.entries.map(({ fact, gaps }) => (
        <li key={fact.id} className="rounded border border-line p-2">
          <h3 className="break-words font-medium">{subject(fact)}</h3>
          <Side name={props.side} fact={fact} onOpenSource={props.onOpenSource} />
          <Gaps gaps={gaps} />
        </li>
      ))}
    </Group>
  );
}

/** What a statement is about: its operation and subject. */
function subject(fact: FactView): string {
  const kind = messages.facts.kinds[fact.kind];
  return [kind, fact.operation, fact.subject || describeFact(fact).detail]
    .filter(Boolean)
    .join(" · ");
}

/** What one side says, and where. */
function Side(props: { name: string; fact: FactView; onOpenSource: OpenSource }) {
  const { name, detail } = describeFact(props.fact);
  return (
    <div className="flex flex-wrap items-baseline gap-x-2">
      <span className="font-medium">{props.name}</span>
      <span className="break-all">{[name, detail].filter(Boolean).join(" · ")}</span>
      <EvidenceLabel label={props.fact.label} />
      {(props.fact.evidence ?? []).map((e) => {
        if (e.contract) {
          return (
            <span key={e.id} className="break-all font-mono text-muted text-xs">
              {e.contract.path} {e.contract.pointer}
            </span>
          );
        }
        const ref: SourceRef | undefined = e.source ?? e.rule?.trigger;
        if (!ref?.path) return null;
        const place = messages.evidence.lines(ref.path, ref.start_line ?? 1, ref.end_line ?? 1);
        return (
          <button
            key={e.id}
            type="button"
            className="min-h-6 break-all text-left font-mono text-xs underline"
            onClick={() => props.onOpenSource(ref.path ?? "", ref.start_line ?? 1)}
          >
            {place}
          </button>
        );
      })}
    </div>
  );
}

function Gaps({ gaps }: { gaps?: Gap[] | null }) {
  if (!gaps?.length) return null;
  return (
    <ul className="text-muted text-sm">
      {gaps.map((g) => (
        <li key={g.id} className="break-words">
          {messages.detail.gapReasons[g.reason]}: {g.message}
        </li>
      ))}
    </ul>
  );
}

/** A base path under which most operations would match; applied only on request. */
function Offer(props: { hint: BasePathHint; both: number; onApply: (hint: BasePathHint) => void }) {
  const { add, strip, shared } = props.hint;
  return (
    <div className="flex flex-wrap items-center gap-2 text-warning">
      <p>{m.offer(props.both, shared)}</p>
      <button type="button" className="btn" onClick={() => props.onApply(props.hint)}>
        {add ? m.addPrefix(add) : m.stripPrefix(strip ?? "")}
      </button>
    </div>
  );
}
