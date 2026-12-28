import { useState } from "react";
import type { FactView } from "../api/types";
import { OperationList } from "../components/OperationList";
import { messages } from "../messages";
import { Columns, type ScreenProps } from "./Columns";
import { OperationDetail } from "./OperationDetail";
import { factSubject } from "./subject";

export function ApiScreen({ workspace, act }: ScreenProps) {
  const [id, setId] = useState("POST /api/users");
  const [fact, setFact] = useState<FactView>();
  const operation = workspace.operations.find((o) => o.id === id) ?? workspace.operations[0];
  const rows = workspace.operations.map((o) => ({
    id: o.id,
    method: o.method,
    path: o.path,
    gaps: o.gaps?.length ?? 0,
  }));

  return (
    <Columns
      workspace={workspace}
      act={act}
      listTitle={messages.operations.list}
      detailTitle={operation?.id ?? messages.sections.api}
      subject={fact && factSubject(fact)}
      list={
        <OperationList
          operations={rows}
          selected={operation?.id}
          onSelect={(next) => {
            setId(next);
            setFact(undefined);
          }}
        />
      }
    >
      {operation && (
        <OperationDetail
          operation={operation}
          selected={fact?.id}
          onSelect={setFact}
          onInvestigate={(gap) => act(`${messages.detail.investigate} ${gap.symbol ?? gap.id}`)}
        />
      )}
    </Columns>
  );
}
