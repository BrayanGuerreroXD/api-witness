import { ListChecks, Plus } from "lucide-react";
import { useState } from "react";
import type { ApiClient } from "../../api/client";
import type { ScenarioSummary, ScenarioView } from "../../api/types";
import { Breakable } from "../../components/Breakable";
import { EmptyState } from "../../components/EmptyState";
import { ErrorState, Loading } from "../../components/States";
import { StatusBadge } from "../../components/StatusBadge";
import { messages } from "../../messages";
import type { Guard } from "../../state/useGuard";
import { useResource } from "../../state/useResource";
import { useVisibleInterval } from "../../state/useVisibleInterval";
import { ListRow } from "../Columns";
import { NewScenarioDialog } from "./NewScenarioDialog";
import { ScenarioPane } from "./ScenarioPane";

const m = messages.scenarios;

interface Props {
  client: ApiClient;
  projectId: string;
  revision: number;
  guard: Guard;
  onOpenSource: (path: string, line: number) => void;
  onRun: (scenarioId: string) => void;
}

const keyOf = (s: Pick<ScenarioSummary, "id" | "draft">) => `${s.draft ? "draft:" : ""}${s.id}`;

export function ScenariosScreen(props: Props) {
  const { client, projectId, revision, guard } = props;
  const [tick, setTick] = useState(0);
  const list = useResource(projectId, () => client.listScenarios(projectId), revision + tick);
  // Files added by another program do not record a change.
  useVisibleInterval(async () => setTick((n) => n + 1), 2000);
  const [chosen, setChosen] = useState<string>();
  const [fresh, setFresh] = useState<ScenarioView>();
  const [creating, setCreating] = useState(false);

  const rows = list.data ?? [];
  // A file just saved is chosen before the list knows it.
  const wanted = chosen
    ? { id: chosen.replace(/^draft:/, ""), draft: chosen.startsWith("draft:") }
    : rows[0];
  const current = fresh ? undefined : wanted;
  const key = current ? keyOf(current) : "";
  const view = useResource(`${projectId}\n${key}`, async () =>
    current ? await client.getScenario(projectId, current.id, current.draft) : undefined,
  );
  const shown = fresh ?? view.data;

  const select = (next: string) =>
    guard.request(() => {
      setFresh(undefined);
      setChosen(next);
    });
  const newButton = (
    <button
      type="button"
      className="btn m-2"
      onClick={() => guard.request(() => setCreating(true))}
    >
      <Plus aria-hidden="true" size={13} />
      {messages.editor.newScenario}
    </button>
  );
  const dialog = creating && (
    <NewScenarioDialog
      client={client}
      projectId={projectId}
      onCreated={(created) => {
        setCreating(false);
        setFresh(created);
      }}
      onClose={() => setCreating(false)}
    />
  );

  if (!list.data) {
    if (list.error) return <ErrorState error={list.error} retry={list.reload} />;
    return <Loading />;
  }
  if (rows.length === 0 && !fresh) {
    const action = { label: messages.editor.newScenario, run: () => setCreating(true) };
    return (
      <>
        <EmptyState icon={ListChecks} title={m.noneTitle} text={m.noneText} action={action} />
        {dialog}
      </>
    );
  }

  const sidebar = (
    <div className="flex min-h-0 flex-1 flex-col bg-sunken">
      {newButton}
      <ul className="min-h-0 flex-1 overflow-auto">
        {rows.map((s) => (
          <ListRow key={keyOf(s)} current={keyOf(s) === key} onClick={() => select(keyOf(s))}>
            <span className="font-semibold">{s.name || s.id}</span>
            <StatusBadge status={s.draft ? "draft" : s.approved ? "approved" : "needs_approval"} />
            <span className="break-all font-mono text-muted text-xs">
              <Breakable text={s.file} />
            </span>
            {s.problem && <span className="text-warning text-xs">{s.problem}</span>}
          </ListRow>
        ))}
      </ul>
    </div>
  );

  return (
    <>
      {shown ? (
        <ScenarioPane
          key={fresh ? "new" : key}
          client={client}
          projectId={projectId}
          revision={revision}
          initial={shown}
          guard={guard}
          list={sidebar}
          onOpenSource={props.onOpenSource}
          onRun={props.onRun}
          onChanged={(saved) => {
            list.reload();
            setFresh(undefined);
            setChosen(saved && keyOf(saved));
          }}
        />
      ) : view.error ? (
        <ErrorState error={view.error} retry={view.reload} />
      ) : (
        <Loading />
      )}
      {dialog}
    </>
  );
}
