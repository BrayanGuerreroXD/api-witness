import { Braces } from "lucide-react";
import { useCallback, useState } from "react";
import type { ApiClient } from "../api/client";
import type { GapView, SourceRef } from "../api/types";
import { EmptyState } from "../components/EmptyState";
import { OperationList } from "../components/OperationList";
import { ErrorState, Loading } from "../components/States";
import { messages } from "../messages";
import { contractMessages } from "../messages-contract";
import { useResource } from "../state/useResource";
import { Columns } from "./Columns";
import { ContractView } from "./ContractView";
import { Gap, OperationDetail } from "./OperationDetail";
import { factSubject, gapSubject, operationFacts } from "./subject";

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
  const [gap, setGap] = useState<GapView>();
  /** True while the gaps that belong to no operation are shown. */
  const [outside, setOutside] = useState(false);
  const [comparing, setComparing] = useState(false);
  const gaps = useResource(projectId, () => client.listGaps(projectId), revision);
  // A gap without an operation may still block some; those show it themselves.
  const loose = (gaps.data ?? []).filter((g) => !g.operation && !g.blocks?.length);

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

  if (comparing) {
    const back = () => setComparing(false);
    return <ContractView {...props} onBack={back} />;
  }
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
      detailTitle={outside ? messages.gaps.outsideTitle : (id ?? messages.sections.api)}
      subject={gap ? gapSubject(gap) : fact && factSubject(fact)}
      list={
        <>
          <button type="button" className="btn m-2" onClick={() => setComparing(true)}>
            {contractMessages.open}
          </button>
          {loose.length > 0 && (
            <button
              type="button"
              aria-pressed={outside}
              className="btn m-2 aria-pressed:bg-selected"
              onClick={() => {
                setOutside(true);
                setGap(undefined);
              }}
            >
              {messages.gaps.outside(loose.length)}
            </button>
          )}
          <OperationList
            operations={rows}
            selected={outside ? undefined : id}
            onSelect={(next) => {
              setOutside(false);
              setChosen(next);
              setFactId(undefined);
              setGap(undefined);
            }}
          />
        </>
      }
    >
      {list.error && <ErrorState error={list.error} retry={list.reload} inline />}
      {detail.error && <ErrorState error={detail.error} retry={detail.reload} inline />}
      {outside ? (
        <div
          // biome-ignore lint/a11y/noNoninteractiveTabindex: the scrolling area must take the keyboard.
          tabIndex={0}
          className="relative flex min-h-0 flex-col gap-2 overflow-auto p-3"
        >
          <h1 className="font-semibold text-lg">{messages.gaps.outsideTitle}</h1>
          <ul className="flex flex-col gap-2">
            {loose.map((g) => (
              <Gap key={g.id} gap={g} onInvestigate={onInvestigate} onShowGap={setGap} />
            ))}
          </ul>
        </div>
      ) : operation ? (
        <OperationDetail
          operation={operation}
          selected={gap ? undefined : fact?.id}
          onSelect={(next) => {
            setGap(undefined);
            setFactId(next.id);
          }}
          onInvestigate={onInvestigate}
          onShowGap={setGap}
        />
      ) : (
        !detail.error && <Loading />
      )}
    </Columns>
  );
}
