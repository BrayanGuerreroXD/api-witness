import { type FormEvent, type ReactNode, useId, useState } from "react";
import type { ApiClient } from "../api/client";
import type { ContractEntry, ContractReport } from "../api/contract";
import { type ApiError, toApiError } from "../api/errors";
import type { FactView, GapView, SourceRef } from "../api/types";
import { describeFact } from "../components/describe";
import { EvidenceLabel } from "../components/EvidenceLabel";
import { Field, TextInput } from "../components/Field";
import { ErrorState, Loading } from "../components/States";
import { messages } from "../messages";
import { contractMessages as m } from "../messages-contract";
import { useResource } from "../state/useResource";

interface Props {
  client: ApiClient;
  projectId: string;
  revision: number;
  onOpenSource: (path: string, line: number) => void;
  onBack: () => void;
}

type Gap = Pick<GapView, "id" | "reason" | "message">;

/** The comparison of a contract with the code: three groups, both locations. */
export function ContractView({ client, projectId, revision, onOpenSource, onBack }: Props) {
  const [path, setPath] = useState("");
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<ApiError>();
  const hint = useId();
  const report = useResource(
    projectId,
    async () => {
      try {
        return await client.compareContract(projectId);
      } catch (error) {
        const failed = toApiError(error);
        // Nothing was imported yet: that is where this screen starts.
        if (failed.code === "not_found" && failed.message.startsWith("no contract")) return null;
        throw failed;
      }
    },
    revision,
  );

  const run = async (work: () => Promise<unknown>) => {
    setBusy(true);
    setFailure(undefined);
    try {
      await work();
    } catch (error) {
      setFailure(toApiError(error));
    }
    setBusy(false);
    report.reload();
  };
  const compare = (event: FormEvent) => {
    event.preventDefault();
    if (path.trim()) run(() => client.importContract(projectId, path.trim()));
  };
  const choose = () =>
    run(async () => {
      const chosen = await client.chooseContract();
      if (!chosen) return;
      setPath(chosen);
      await client.importContract(projectId, chosen);
    });

  const data = report.error ? undefined : report.data;
  return (
    <div
      // biome-ignore lint/a11y/noNoninteractiveTabindex: the scrolling area must take the keyboard.
      tabIndex={0}
      className="relative flex h-full min-h-0 flex-col gap-3 overflow-auto p-3"
    >
      <div className="flex flex-wrap items-center gap-2">
        <h1 className="font-semibold text-lg">{m.title}</h1>
        <button type="button" className="btn ml-auto" onClick={onBack}>
          {m.back}
        </button>
      </div>
      <p className="text-muted">{m.intro}</p>
      <form className="flex flex-wrap items-end gap-2" onSubmit={compare}>
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <Field label={m.path}>
            <TextInput
              aria-describedby={hint}
              value={path}
              onChange={(event) => setPath(event.target.value)}
            />
          </Field>
          <span id={hint} className="text-muted text-xs">
            {m.pathHint}
          </span>
        </div>
        <button type="button" className="btn" disabled={busy} onClick={choose}>
          {m.choose}
        </button>
        <button type="submit" className="btn btn-primary" disabled={busy || !path.trim()}>
          {m.compare}
        </button>
        {(data || report.error) && (
          <button
            type="button"
            className="btn"
            disabled={busy}
            onClick={() => run(() => client.removeContract(projectId))}
          >
            {m.remove}
          </button>
        )}
      </form>
      {failure && <ErrorState error={failure} inline />}
      {report.error && <ErrorState error={report.error} retry={report.reload} inline />}
      {(busy || report.loading) && <Loading text={m.comparing} />}
      {data && <Report report={data} onOpenSource={onOpenSource} />}
    </div>
  );
}

function Report({
  report,
  onOpenSource,
}: {
  report: ContractReport;
  onOpenSource: Props["onOpenSource"];
}) {
  const different = report.different ?? [];
  return (
    <>
      <p className="break-all">{m.file(report.path, report.version, report.operations)}</p>
      <p className="text-muted">{m.matched(report.matched)}</p>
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
  onOpenSource: Props["onOpenSource"];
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
function Side(props: { name: string; fact: FactView; onOpenSource: Props["onOpenSource"] }) {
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
