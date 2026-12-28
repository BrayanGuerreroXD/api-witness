import type { ReactNode } from "react";
import type { BasePathHint, ContractEntry, ContractReport } from "../api/contract";
import type { FactView, GapView, SourceRef } from "../api/types";
import { CappedList } from "../components/CappedList";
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
      <p className="wrap-anywhere">{m.file(report.path, report.version, report.operations)}</p>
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
        <Group
          title={m.notRead}
          items={report.notes}
          render={(note) => (
            <li key={`${note.file} ${note.pointer} ${note.message}`} className="break-words">
              {[note.file, note.pointer].filter(Boolean).join(" ")}: {note.message}
            </li>
          )}
        />
      ) : null}
      <Group
        title={m.different}
        items={different}
        render={(d) => (
          <li key={`${d.code.id} ${d.contract.id}`} className="rounded border border-line p-2">
            <h3 className="break-words font-medium">{subject(d.code)}</h3>
            <p className="text-warning">{m.differs((d.fields ?? []).join(", "))}</p>
            <Side name={m.codeSide} fact={d.code} onOpenSource={onOpenSource} />
            <Side name={m.contractSide} fact={d.contract} onOpenSource={onOpenSource} />
            <Gaps gaps={d.gaps} />
          </li>
        )}
      />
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
        <Group
          title={m.mayHide}
          items={report.gaps}
          render={(g) => <GapLine key={g.id} gap={g} />}
        />
      ) : null}
    </>
  );
}

function Group<T>(props: { title: string; items: T[]; render: (item: T) => ReactNode }) {
  const title = m.section(props.title, props.items.length);
  return (
    <section aria-label={title} className="flex flex-col gap-2">
      <h2 className="font-semibold">{title}</h2>
      {props.items.length === 0 ? (
        <p className="text-muted">{m.nothing}</p>
      ) : (
        <CappedList
          className="flex flex-col gap-2"
          items={props.items}
          render={props.render}
          more={m.more}
        />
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
  // Whole operations come before their details, so that none hides among them.
  const rank = (entry: ContractEntry) => (entry.fact.kind === "operation" ? 0 : 1);
  return (
    <Group
      title={props.title}
      items={[...props.entries].sort((a, b) => rank(a) - rank(b))}
      render={({ fact, gaps }) => (
        <li key={fact.id} className="rounded border border-line p-2">
          <h3 className="break-words font-medium">{subject(fact)}</h3>
          <Side name={props.side} fact={fact} onOpenSource={props.onOpenSource} />
          <Gaps gaps={gaps} />
        </li>
      )}
    />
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
      <span className="wrap-anywhere">{[name, detail].filter(Boolean).join(" · ")}</span>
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
    <CappedList
      className="text-muted text-sm"
      items={gaps}
      render={(g) => <GapLine key={g.id} gap={g} />}
      more={m.more}
    />
  );
}

function GapLine({ gap }: { gap: Gap }) {
  return (
    <li className="break-words">
      {messages.detail.gapReasons[gap.reason]}: {gap.message}
    </li>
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
