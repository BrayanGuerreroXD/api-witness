import { History } from "lucide-react";
import { useCallback, useState } from "react";
import type { ApiClient } from "../api/client";
import type { SourceRef } from "../api/types";
import { EmptyState } from "../components/EmptyState";
import { formatTime } from "../components/format";
import { ErrorState, Loading } from "../components/States";
import { StatusBadge } from "../components/StatusBadge";
import { messages } from "../messages";
import { useResource } from "../state/useResource";
import { Columns, ListRow } from "./Columns";
import { RunDetail } from "./RunDetail";
import { resultSubject } from "./subject";

const m = messages.runs;

interface Props {
  client: ApiClient;
  projectId: string;
  revision: number;
  /** The run to show first, such as the one that just ended. */
  focus?: string;
  onOpenSource: (path: string, line: number) => void;
  onRunAgain: (scenarioId: string, environment: string) => void;
  openScenarios: () => void;
}

export function RunsScreen(props: Props) {
  const { client, projectId, revision } = props;
  const [chosenRun, setChosenRun] = useState<string>();
  const [stepId, setStepId] = useState<string>();
  const [chosen, setChosen] = useState<number>();
  const list = useResource(projectId, () => client.listRuns(projectId), revision);
  const names = useResource(projectId, () => client.listScenarios(projectId), revision);
  const rows = list.data ?? [];
  const id = chosenRun ?? props.focus ?? rows[0]?.id;
  const detail = useResource(
    `${projectId}\n${id ?? ""}`,
    async () => (id ? await client.getRun(projectId, id) : undefined),
    revision,
  );
  // biome-ignore lint/correctness/useExhaustiveDependencies: revision renews the function.
  const source = useCallback(
    (ref: SourceRef) => client.getSource(projectId, ref),
    [client, projectId, revision],
  );

  if (!list.data) {
    if (list.error) return <ErrorState error={list.error} retry={list.reload} />;
    return <Loading />;
  }
  if (rows.length === 0) {
    const action = { label: m.noneAction, run: props.openScenarios };
    return <EmptyState icon={History} title={m.noneTitle} text={m.noneText} action={action} />;
  }

  const name = (scenario: string) => names.data?.find((s) => s.id === scenario)?.name ?? scenario;
  const run = detail.data?.run;
  // A failure is what a person opens a run for, so it is shown first.
  const step =
    run?.steps?.find((s) => s.step_id === stepId) ??
    run?.steps?.find((s) => s.message) ??
    run?.steps?.[0];
  const assertion = chosen ?? Math.max(0, step?.assertions?.findIndex((a) => !a.passed) ?? 0);
  const result = step?.assertions?.[assertion];
  const title = run ? name(run.scenario_id) : messages.sections.runs;

  return (
    <Columns
      source={source}
      onOpen={(ref) => props.onOpenSource(ref.path ?? "", ref.start_line ?? 1)}
      listTitle={m.list}
      detailTitle={title}
      subject={result && resultSubject(result)}
      list={
        <ul className="min-h-0 flex-1 overflow-auto bg-sunken">
          {rows.map((r) => (
            <ListRow
              key={r.id}
              current={r.id === id}
              onClick={() => {
                setChosenRun(r.id);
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
      {detail.error && <ErrorState error={detail.error} retry={detail.reload} inline />}
      {run ? (
        <RunDetail
          run={run}
          title={title}
          step={step}
          assertion={assertion}
          onStep={(next) => {
            setStepId(next);
            setChosen(undefined);
          }}
          onAssertion={setChosen}
          onAgain={() => props.onRunAgain(run.scenario_id, run.environment)}
        />
      ) : (
        !detail.error && <Loading />
      )}
    </Columns>
  );
}
