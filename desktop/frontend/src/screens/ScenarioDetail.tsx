import { Check, Play, X } from "lucide-react";
import { useState } from "react";
import type { ScenarioView } from "../api/types-scenarios";
import { Breakable } from "../components/Breakable";
import { CodeView } from "../components/LazyCodeView";
import { StatusBadge } from "../components/StatusBadge";
import { StepCard } from "../components/StepCard";
import { messages } from "../messages";
import { variableLinks } from "./links";

const m = messages.scenarios;

export interface Selection {
  step: string;
  assertion: number;
}

interface Props {
  scenario: ScenarioView;
  selected?: Selection;
  onSelect: (selection: Selection) => void;
  act: (action: string) => void;
}

/** A scenario as steps or as its file. */
export function ScenarioDetail({ scenario, selected, onSelect, act }: Props) {
  const [mode, setMode] = useState<"steps" | "yaml">("steps");
  const { steps, purpose, created_by } = scenario.scenario;
  const links = variableLinks(steps);
  const status = scenario.draft ? "draft" : scenario.approved ? "approved" : "needs_approval";
  const button = (action: string, Icon: typeof Play, style = "") => (
    <button type="button" className={`btn ${style}`} onClick={() => act(action)}>
      <Icon aria-hidden="true" size={13} />
      {action}
    </button>
  );

  return (
    <>
      <header className="flex flex-col gap-1 border-line border-b bg-raised px-3 py-2">
        <div className="flex flex-wrap items-center gap-2">
          <h1 className="font-semibold text-lg">{scenario.name}</h1>
          <StatusBadge status={status} />
        </div>
        <p>{purpose}</p>
        <p className="break-all text-muted text-sm">
          <span className="font-mono">
            <Breakable text={scenario.file} />
          </span>
          {created_by && ` · ${m.createdBy(created_by)}`}
        </p>
        <div className="flex flex-wrap items-center gap-2 pt-1">
          <fieldset aria-label={m.view} className="flex gap-1">
            {(["steps", "yaml"] as const).map((value) => (
              <button
                key={value}
                type="button"
                aria-pressed={mode === value}
                onClick={() => setMode(value)}
                className="btn aria-pressed:bg-selected aria-pressed:font-semibold"
              >
                {m[value]}
              </button>
            ))}
          </fieldset>
          <span className="ml-auto flex gap-2">
            {scenario.draft ? (
              <>
                {button(m.approve, Check, "btn-primary")}
                {button(m.reject, X)}
              </>
            ) : (
              button(m.run, Play, "btn-primary")
            )}
          </span>
        </div>
      </header>
      {mode === "yaml" ? (
        <div className="grid min-h-0 flex-1 p-3">
          <CodeView text={scenario.yaml} label={messages.code.yaml} language="yaml" />
        </div>
      ) : (
        <div
          // biome-ignore lint/a11y/noNoninteractiveTabindex: the scrolling area must take the keyboard.
          tabIndex={0}
          className="flex min-h-0 flex-col gap-3 overflow-auto p-3"
        >
          {steps.map((step, i) => (
            <StepCard
              key={step.id}
              index={i + 1}
              step={step}
              labels={(step.assert ?? []).map(
                (_, index) =>
                  scenario.report.labels?.find((l) => l.step_id === step.id && l.index === index)
                    ?.label,
              )}
              issues={scenario.report.issues?.filter((issue) => issue.step_id === step.id) ?? []}
              uses={links[i]?.uses ?? []}
              usedBy={links[i]?.usedBy ?? []}
              selected={selected?.step === step.id ? selected.assertion : undefined}
              onSelect={(assertion) => onSelect({ step: step.id, assertion })}
            />
          ))}
        </div>
      )}
    </>
  );
}
