import { Repeat } from "lucide-react";
import type { Label } from "../api/types";
import type { Issue, Step } from "../api/types-scenarios";
import { messages } from "../messages";
import { assertionText } from "./assertion";
import { EvidenceLabel } from "./EvidenceLabel";
import { Method } from "./Method";

/** A variable one step extracts and another uses. */
export interface Link {
  name: string;
  step: string;
}

interface Props {
  index: number;
  step: Step;
  labels: (Label | undefined)[];
  issues: Issue[];
  /** Variables this step takes from earlier steps. */
  uses: Link[];
  /** Variables later steps take from this one. */
  usedBy: Link[];
  selected?: number;
  onSelect: (assertion: number) => void;
}

const text = (value: unknown) => (typeof value === "string" ? value : JSON.stringify(value));

function RequestRows({ step }: { step: Step }) {
  const { path, query, headers, body } = step.request ?? {};
  const rows = [
    [messages.step.path, path],
    [messages.step.query, query],
    [messages.step.headers, headers],
    [messages.step.body, body],
  ] as const;
  return rows.map(([name, value]) =>
    value === undefined ? null : (
      <div key={name} className="contents">
        <dt className="text-muted">{name}</dt>
        <dd className="break-words font-mono text-sm">
          {Object.entries(value as object).map(([key, item]) => (
            <div key={key}>
              {key}: {text(item)}
            </div>
          ))}
        </dd>
      </div>
    ),
  );
}

/** One step of a scenario, in view mode. */
export function StepCard(props: Props) {
  const { index, step, labels, issues, uses, usedBy, selected, onSelect } = props;
  const [method = "", path = ""] = step.operation.split(" ");
  const title = messages.step.title(index, step.id);
  return (
    <article aria-label={title} className="rounded border border-line bg-surface">
      <header className="flex flex-wrap items-center gap-x-3 gap-y-1 border-line border-b bg-raised px-3 py-1.5">
        <h3 className="font-semibold">{title}</h3>
        <span className="flex items-center gap-1.5">
          <Method method={method} />
          <span className="font-mono text-sm">{path}</span>
        </span>
        {step.condition && (
          <span className="text-muted text-sm">
            {messages.step.condition} {step.condition.replace("exception:", "throws ")}
          </span>
        )}
        {step.always && (
          <span className="flex items-center gap-1 text-muted text-sm">
            <Repeat aria-hidden="true" size={12} />
            {messages.step.always}
          </span>
        )}
      </header>
      <dl className="grid grid-cols-[5rem_1fr] gap-x-3 gap-y-1 px-3 py-2">
        <RequestRows step={step} />
        {uses.map((link) => (
          <div key={link.name} className="contents">
            <dt />
            <dd className="text-muted text-sm">{messages.step.uses(link.name, link.step)}</dd>
          </div>
        ))}
        {Object.entries(step.extract ?? {}).map(([name, from]) => (
          <div key={name} className="contents">
            <dt className="text-muted">{messages.step.extract}</dt>
            <dd>
              <span className="font-mono text-sm">
                {name} = {from}
              </span>{" "}
              <span className="text-muted text-sm">
                {usedBy.some((l) => l.name === name) &&
                  messages.step.usedBy(
                    usedBy
                      .filter((l) => l.name === name)
                      .map((l) => l.step)
                      .join(", "),
                  )}
              </span>
            </dd>
          </div>
        ))}
      </dl>
      <div className="border-line border-t px-3 py-2">
        <h4 className="heading">{messages.step.assertions}</h4>
        {!step.assert?.length && <p className="text-muted">{messages.step.noAssertions}</p>}
        <ul>
          {step.assert?.map((assertion, i) => {
            const label = labels[i];
            return (
              // biome-ignore lint/suspicious/noArrayIndexKey: assertions are identified by position.
              <li key={i} className="flex items-center justify-between gap-2">
                <button
                  type="button"
                  aria-pressed={selected === i}
                  onClick={() => onSelect(i)}
                  className="min-w-0 flex-1 break-words rounded px-1 py-0.5 text-left font-mono text-sm hover:bg-hover aria-pressed:bg-selected"
                >
                  {assertionText(assertion)}
                </button>
                {label && <EvidenceLabel label={label} />}
              </li>
            );
          })}
        </ul>
        {issues.map((issue) => (
          <p key={`${issue.code}-${issue.line}`} className="pt-1 text-sm text-warning">
            {issue.message}
          </p>
        ))}
      </div>
    </article>
  );
}
