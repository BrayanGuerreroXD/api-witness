import type { ReactNode } from "react";
import type { SourceRef } from "../api/types";
import { EvidencePanel, type Subject } from "../components/EvidencePanel";
import { Panel } from "../components/Panel";
import type { Workspace } from "../fixtures";
import { messages } from "../messages";

/** What every screen needs: the data and a way to report a fake action. */
export interface ScreenProps {
  workspace: Workspace;
  act: (action: string) => void;
}

interface Props extends ScreenProps {
  listTitle: string;
  list: ReactNode;
  detailTitle: string;
  children: ReactNode;
  subject?: Subject;
}

/** The layout of the working screens: list, detail and evidence. */
export function Columns(props: Props) {
  const { workspace, act, listTitle, list, detailTitle, children, subject } = props;
  const open = (ref: SourceRef) => {
    const place = messages.evidence.lines(ref.path ?? "", ref.start_line ?? 1, ref.start_line ?? 1);
    act(`${messages.evidence.openInEditor} ${place}`);
  };
  return (
    <div className="flex h-full min-h-0">
      <Panel title={listTitle} side="left" initialWidth={260} maxWidth={360}>
        {list}
      </Panel>
      <section aria-label={detailTitle} className="flex min-h-0 min-w-0 flex-1 flex-col">
        {children}
      </section>
      <Panel
        title={messages.evidence.title}
        side="right"
        initialWidth={400}
        minWidth={260}
        maxWidth={560}
      >
        <EvidencePanel subject={subject} source={workspace.source} onOpen={open} />
      </Panel>
    </div>
  );
}

/** One row of a scenario or run list. */
export function ListRow(props: { current: boolean; onClick: () => void; children: ReactNode }) {
  return (
    <li>
      <button
        type="button"
        aria-current={props.current || undefined}
        onClick={props.onClick}
        className="flex w-full flex-col items-start gap-0.5 border-line border-b px-3 py-2 text-left hover:bg-hover aria-[current]:bg-selected"
      >
        {props.children}
      </button>
    </li>
  );
}
