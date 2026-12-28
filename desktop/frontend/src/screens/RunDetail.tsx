import { RotateCw } from "lucide-react";
import type { Run, StepResult } from "../api/types-scenarios";
import { formatTime } from "../components/format";
import { StatusBadge } from "../components/StatusBadge";
import { messages } from "../messages";
import { StepResultDetail } from "./StepResultDetail";

const m = messages.runs;

interface Props {
  run: Run;
  title: string;
  step?: StepResult;
  assertion: number;
  onStep: (id: string) => void;
  onAssertion: (index: number) => void;
  act: (action: string) => void;
}

/** One run: its timeline and the chosen step. */
export function RunDetail({ run, title, step, assertion, onStep, onAssertion, act }: Props) {
  return (
    <>
      <header className="flex flex-col gap-1 border-line border-b bg-raised px-3 py-2">
        <div className="flex flex-wrap items-center gap-2">
          <h1 className="font-semibold text-lg">{title}</h1>
          <StatusBadge status={run.state} />
          <button type="button" className="btn ml-auto" onClick={() => act(m.again)}>
            <RotateCw aria-hidden="true" size={13} />
            {m.again}
          </button>
        </div>
        <p className="text-muted text-sm">
          {run.id} · {m.started} {formatTime(run.started_at)} · {m.environment} {run.environment} ·{" "}
          <span className="font-mono">{run.base_url}</span>
        </p>
      </header>
      <div
        // biome-ignore lint/a11y/noNoninteractiveTabindex: the scrolling area must take the keyboard.
        tabIndex={0}
        className="flex min-h-0 flex-col gap-3 overflow-auto p-3"
      >
        <section aria-label={m.timeline}>
          <h2 className="heading pb-1">{m.timeline}</h2>
          <ol className="rounded border border-line">
            {run.steps?.map((s) => (
              <li key={s.step_id} className="border-line border-b last:border-b-0">
                <button
                  type="button"
                  aria-current={s === step ? "step" : undefined}
                  onClick={() => onStep(s.step_id)}
                  className="flex w-full flex-wrap items-center gap-x-3 px-2 py-1 text-left hover:bg-hover aria-[current=step]:bg-selected"
                >
                  <span className="w-32">
                    <StatusBadge status={s.state} />
                  </span>
                  <span className="font-semibold">{s.step_id}</span>
                  <span className="font-mono text-muted text-sm">{s.operation}</span>
                  {s.duration_ms !== undefined && (
                    <span className="ml-auto text-muted text-sm">{m.duration(s.duration_ms)}</span>
                  )}
                </button>
              </li>
            ))}
          </ol>
        </section>
        {step && <StepResultDetail step={step} selected={assertion} onSelect={onAssertion} />}
      </div>
    </>
  );
}
