import { ListChecks, Plus } from "lucide-react";
import { useState } from "react";
import type { ApiClient } from "../../api/client";
import type { ScenarioSummary, ScenarioView } from "../../api/types";
import { EmptyState } from "../../components/EmptyState";
import { TextInput } from "../../components/Field";
import { ErrorState, Loading } from "../../components/States";
import { StatusBadge } from "../../components/StatusBadge";
import { WindowedList } from "../../components/WindowedList";
import { messages } from "../../messages";
import type { Guard } from "../../state/useGuard";
import { useResource } from "../../state/useResource";
import { useVisibleInterval } from "../../state/useVisibleInterval";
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
  const [filter, setFilter] = useState("");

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

  const needle = filter.trim().toLowerCase();
  const shownRows = needle
    ? rows.filter((s) => `${s.name} ${s.id}`.toLowerCase().includes(needle))
    : rows;
  const sidebar = (
    <div className="flex min-h-0 flex-1 flex-col bg-sunken">
      {newButton}
      <div className="flex flex-col gap-1 border-line border-b px-2 pb-2">
        <TextInput
          type="search"
          aria-label={messages.editor.filter}
          placeholder={messages.editor.filter}
          value={filter}
          onChange={(event) => setFilter(event.target.value)}
        />
        <p role="status" className="text-muted text-xs">
          {messages.editor.total(shownRows.length, rows.length)}
        </p>
      </div>
      <WindowedList
        label={m.list}
        items={shownRows}
        keyOf={keyOf}
        current={key}
        onSelect={select}
        rowRem={4.75}
      >
        {(s) => (
          <>
            <span className="w-full truncate font-semibold" title={s.name}>
              {s.name || s.id}
            </span>
            <StatusBadge status={s.draft ? "draft" : s.approved ? "approved" : "needs_approval"} />
            <span
              className={`w-full truncate font-mono text-xs ${s.problem ? "text-warning" : "text-muted"}`}
              title={s.problem || s.file}
            >
              {s.problem || s.file.split(/[\\/]/).pop()}
            </span>
          </>
        )}
      </WindowedList>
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
