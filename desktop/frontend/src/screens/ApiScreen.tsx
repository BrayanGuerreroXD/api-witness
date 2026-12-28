import { Braces } from "lucide-react";
import { useCallback, useState } from "react";
import type { ApiClient } from "../api/client";
import type { GapView, SourceRef } from "../api/types";
import { EmptyState } from "../components/EmptyState";
import { OperationList } from "../components/OperationList";
import { ErrorState, Loading } from "../components/States";
import { messages } from "../messages";
import { useResource } from "../state/useResource";
import { Columns } from "./Columns";
import { OperationDetail } from "./OperationDetail";
import { factSubject, operationFacts } from "./subject";

interface Props {
  client: ApiClient;
  projectId: string;
  /** Grows when the project changes. */
  revision: number;
  onOpenSource: (path: string, line: number) => void;
  onInvestigate: (gap: GapView) => void;
  openOverview: () => void;
}

export function ApiScreen(props: Props) {
  const { client, projectId, revision, onOpenSource, onInvestigate, openOverview } = props;
  const [chosen, setChosen] = useState<string>();
  const [factId, setFactId] = useState<string>();

  const list = useResource(projectId, () => client.listOperations(projectId), revision);
  const rows = list.data ?? [];
  const id = rows.some((o) => o.id === chosen) ? chosen : rows[0]?.id;
  const detail = useResource(
    `${projectId}\n${id ?? ""}`,
    async () => (id ? await client.getOperation(projectId, id) : undefined),
    revision,
  );
  const operation = detail.data;
  const fact = operation && operationFacts(operation).find((f) => f.id === factId);

  // A new revision reads the cited lines again.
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
    const m = messages.operations;
    const action = { label: m.noneAction, run: openOverview };
    return <EmptyState icon={Braces} title={m.noneTitle} text={m.noneText} action={action} />;
  }

  return (
    <Columns
      source={source}
      onOpen={(ref) => onOpenSource(ref.path ?? "", ref.start_line ?? 1)}
      listTitle={messages.operations.list}
      detailTitle={id ?? messages.sections.api}
      subject={fact && factSubject(fact)}
      list={
        <OperationList
          operations={rows}
          selected={id}
          onSelect={(next) => {
            setChosen(next);
            setFactId(undefined);
          }}
        />
      }
    >
      {list.error && <ErrorState error={list.error} retry={list.reload} inline />}
      {detail.error && <ErrorState error={detail.error} retry={detail.reload} inline />}
      {operation ? (
        <OperationDetail
          operation={operation}
          selected={fact?.id}
          onSelect={(next) => setFactId(next.id)}
          onInvestigate={onInvestigate}
        />
      ) : (
        !detail.error && <Loading />
      )}
    </Columns>
  );
}
