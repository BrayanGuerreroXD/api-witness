import { History } from "lucide-react";
import { useState } from "react";
import { EmptyState } from "../components/EmptyState";
import { formatTime } from "../components/format";
import { StatusBadge } from "../components/StatusBadge";
import { messages } from "../messages";
import { Columns, demoEvidence, ListRow, type ScreenProps } from "./Columns";
import { RunDetail } from "./RunDetail";
import { resultSubject } from "./subject";

const m = messages.runs;

type Props = ScreenProps & { openScenarios: () => void };

export function RunsScreen({ workspace, act, openScenarios }: Props) {
  const [id, setId] = useState(workspace.runs[0]?.id);
  const [stepId, setStepId] = useState<string>();
  const [chosen, setChosen] = useState<number>();
  const run = workspace.runs.find((r) => r.id === id);
  if (!run) {
    const action = { label: m.noneAction, run: openScenarios };
    return <EmptyState icon={History} title={m.noneTitle} text={m.noneText} action={action} />;
  }

  const name = (scenario: string) =>
    workspace.scenarios.find((s) => s.id === scenario)?.name ?? scenario;
  // A failure is what a person opens a run for, so it is shown first.
  const step =
    run.steps?.find((s) => s.step_id === stepId) ??
    run.steps?.find((s) => s.message) ??
    run.steps?.[0];
  const assertion = chosen ?? Math.max(0, step?.assertions?.findIndex((a) => !a.passed) ?? 0);
  const result = step?.assertions?.[assertion];

  return (
    <Columns
      {...demoEvidence({ workspace, act })}
      listTitle={m.list}
      detailTitle={name(run.scenario_id)}
      subject={result && resultSubject(result)}
      list={
        <ul className="min-h-0 flex-1 overflow-auto bg-sunken">
          {workspace.runs.map((r) => (
            <ListRow
              key={r.id}
              current={r.id === id}
              onClick={() => {
                setId(r.id);
                setStepId(undefined);
                setChosen(undefined);
              }}
            >
              <span className="font-semibold">{name(r.scenario_id)}</span>
              <StatusBadge status={r.state} />
              <span className="text-muted text-xs">
                {formatTime(r.started_at)} · {r.environment}
              </span>
            </ListRow>
          ))}
        </ul>
      }
    >
      <RunDetail
        run={run}
        title={name(run.scenario_id)}
        step={step}
        assertion={assertion}
        onStep={(next) => {
          setStepId(next);
          setChosen(undefined);
        }}
        onAssertion={setChosen}
        act={act}
      />
    </Columns>
  );
}
