import { ListChecks } from "lucide-react";
import { useState } from "react";
import { assertionText } from "../components/assertion";
import { Breakable } from "../components/Breakable";
import { EmptyState } from "../components/EmptyState";
import { StatusBadge } from "../components/StatusBadge";
import { messages } from "../messages";
import { Columns, demoEvidence, ListRow, type ScreenProps } from "./Columns";
import { ScenarioDetail, type Selection } from "./ScenarioDetail";
import { citedSubject } from "./subject";

const m = messages.scenarios;

export function ScenariosScreen({
  workspace,
  act,
  openApi,
}: ScreenProps & { openApi: () => void }) {
  const [id, setId] = useState(workspace.scenarios[0]?.id);
  const [selected, setSelected] = useState<Selection>();
  const scenario = workspace.scenarios.find((s) => s.id === id);
  if (!scenario) {
    const action = { label: m.noneAction, run: openApi };
    return <EmptyState icon={ListChecks} title={m.noneTitle} text={m.noneText} action={action} />;
  }

  const step = scenario.scenario.steps.find((s) => s.id === selected?.step);
  const assertion = step?.assert?.[selected?.assertion ?? -1];
  const label = scenario.report.labels?.find(
    (l) => l.step_id === selected?.step && l.index === selected?.assertion,
  );
  const subject =
    assertion && label
      ? citedSubject(workspace, assertionText(assertion), label.label, label.evidence)
      : undefined;

  return (
    <Columns
      {...demoEvidence({ workspace, act })}
      listTitle={m.list}
      detailTitle={scenario.name}
      subject={subject}
      list={
        <ul className="min-h-0 flex-1 overflow-auto bg-sunken">
          {workspace.scenarios.map((s) => (
            <ListRow
              key={s.id}
              current={s.id === id}
              onClick={() => {
                setId(s.id);
                setSelected(undefined);
              }}
            >
              <span className="font-semibold">{s.name}</span>
              <StatusBadge status={s.draft ? "draft" : "approved"} />
              <span className="break-all font-mono text-muted text-xs">
                <Breakable text={s.file} />
              </span>
            </ListRow>
          ))}
        </ul>
      }
    >
      <ScenarioDetail
        key={scenario.id}
        scenario={scenario}
        selected={selected}
        onSelect={setSelected}
        act={act}
      />
    </Columns>
  );
}
