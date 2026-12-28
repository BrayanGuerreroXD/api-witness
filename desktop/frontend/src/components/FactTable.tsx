import type { FactView } from "../api/types";
import { messages } from "../messages";
import { Breakable } from "./Breakable";
import { describeFact } from "./describe";
import { EvidenceLabel } from "./EvidenceLabel";
import { Marks } from "./Marks";

interface Props {
  caption: string;
  facts: FactView[];
  selected?: string;
  onSelect: (fact: FactView) => void;
}

/** Facts of one kind; choosing a name shows its evidence. */
export function FactTable({ caption, facts, selected, onSelect }: Props) {
  // An outcome is named by its status, which leaves room for the condition.
  const narrow = facts.every((fact) => fact.kind === "outcome");
  return (
    <table className="w-full table-fixed border-collapse text-left">
      <caption className="heading pb-1 text-left">{caption}</caption>
      <colgroup>
        <col className={narrow ? "w-14" : "w-[40%]"} />
        <col />
        <col className="w-36" />
      </colgroup>
      <thead className="sr-only">
        <tr>
          <th scope="col">{messages.facts.fact}</th>
          <th scope="col">{messages.facts.detail}</th>
          <th scope="col">{messages.facts.label}</th>
        </tr>
      </thead>
      <tbody>
        {facts.map((fact) => {
          const { name, detail } = describeFact(fact);
          const chosen = fact.id === selected;
          return (
            <tr
              key={fact.id}
              className={`border-line border-t align-top ${chosen ? "bg-selected" : "hover:bg-hover"}`}
            >
              <th scope="row" className="font-normal">
                <button
                  type="button"
                  aria-pressed={chosen}
                  onClick={() => onSelect(fact)}
                  className="w-full break-words px-2 py-1 text-left font-mono text-sm"
                >
                  {/* Qualified names break after a dot, not inside a word. */}
                  <Breakable text={name} at={/(?<=\.)/} />
                </button>
              </th>
              <td className="break-words px-2 py-1 font-mono text-muted text-sm">
                <Breakable text={detail} at={/(?<=[a-z<])(?=[A-Z])/} />
              </td>
              <td className="px-2 py-1">
                <div className="flex flex-col items-start gap-0.5">
                  <EvidenceLabel label={fact.label} />
                  <Marks fact={fact} />
                </div>
              </td>
            </tr>
          );
        })}
      </tbody>
    </table>
  );
}
