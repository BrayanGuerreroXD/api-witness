import { TriangleAlert } from "lucide-react";
import type { FactView, GapView, OperationView } from "../api/types";
import { Breakable } from "../components/Breakable";
import { FactTable } from "../components/FactTable";
import { Method } from "../components/Method";
import { messages } from "../messages";

const m = messages.detail;

interface Props {
  operation: OperationView;
  selected?: string;
  onSelect: (fact: FactView) => void;
  onInvestigate: (gap: GapView) => void;
  onShowGap: (gap: GapView) => void;
}

export function Gap({
  gap,
  onInvestigate,
  onShowGap,
}: { gap: GapView } & Pick<Props, "onInvestigate" | "onShowGap">) {
  const { source } = gap;
  return (
    <li className="flex flex-col items-start gap-1 rounded border border-line bg-raised p-2">
      <p className="flex items-center gap-1 font-semibold text-sm text-warning">
        <TriangleAlert aria-hidden="true" size={13} />
        {m.gapReasons[gap.reason]}
      </p>
      <p>{gap.message}</p>
      {source?.path && (
        <button
          type="button"
          className="break-all text-left font-mono text-accent text-sm underline"
          onClick={() => onShowGap(gap)}
        >
          <Breakable
            text={messages.evidence.lines(
              source.path,
              source.start_line ?? 1,
              source.end_line ?? 1,
            )}
          />
        </button>
      )}
      {gap.blocks?.length ? (
        <p className="text-muted text-sm">
          {m.blocks}: {gap.blocks.join(", ")}
        </p>
      ) : null}
      {gap.reason === "external_type" ? (
        <p className="text-muted text-sm">{m.outside}</p>
      ) : (
        <button type="button" className="btn" onClick={() => onInvestigate(gap)}>
          {m.investigate}
        </button>
      )}
    </li>
  );
}

/** Everything known about one operation, and what is not known. */
export function OperationDetail(props: Props) {
  const { operation, selected, onSelect, onInvestigate, onShowGap } = props;
  const groups: [string, FactView[] | null | undefined][] = [
    [m.outcomes, operation.outcomes],
    [m.parameters, operation.parameters],
    [m.constraints, operation.constraints],
    [m.fields, operation.schema_fields],
    [m.responses, operation.response_schemas],
    [m.calls, operation.calls],
    [m.auth, operation.auth],
    [m.declaration, operation.declaration],
  ];
  const gaps = operation.gap_details;
  return (
    <>
      <header className="border-line border-b bg-raised px-3 py-2">
        <h1 className="flex items-center gap-2 text-lg">
          <Method method={operation.method} />
          <span className="break-all font-mono font-semibold">{operation.path}</span>
        </h1>
        <p className="text-muted text-sm">
          {m.summary(operation.handler ?? "", operation.facts, gaps.length)}
        </p>
      </header>
      <div
        // biome-ignore lint/a11y/noNoninteractiveTabindex: the scrolling area must take the keyboard.
        tabIndex={0}
        className="relative flex min-h-0 flex-col gap-4 overflow-auto p-3"
      >
        <section aria-label={m.gaps}>
          <h2 className="heading pb-1">{m.gaps}</h2>
          {gaps.length === 0 ? (
            <p className="text-muted text-sm">{m.noGaps}</p>
          ) : (
            <ul className="flex flex-col gap-2">
              {gaps.map((gap) => (
                <Gap key={gap.id} gap={gap} onInvestigate={onInvestigate} onShowGap={onShowGap} />
              ))}
            </ul>
          )}
        </section>
        {groups.map(([caption, facts]) =>
          facts?.length ? (
            <FactTable
              key={caption}
              caption={caption}
              facts={facts}
              selected={selected}
              onSelect={onSelect}
            />
          ) : null,
        )}
      </div>
    </>
  );
}
