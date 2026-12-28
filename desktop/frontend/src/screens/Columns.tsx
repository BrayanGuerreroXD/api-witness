import type { ComponentProps, ReactNode } from "react";
import { EvidencePanel, type Subject } from "../components/EvidencePanel";
import { Panel } from "../components/Panel";
import type { Workspace } from "../fixtures";
import { messages } from "../messages";

/** What every screen needs: the data and a way to report a fake action. */
export interface ScreenProps {
  workspace: Workspace;
  act: (action: string) => void;
}

type Evidence = Pick<ComponentProps<typeof EvidencePanel>, "source" | "onOpen">;

interface Props extends Evidence {
  listTitle: string;
  list: ReactNode;
  detailTitle: string;
  children: ReactNode;
  subject?: Subject;
}

/** The evidence of the prototype screens: fixture sources, no editor. */
export function demoEvidence({ workspace, act }: ScreenProps): Evidence {
  return {
    source: workspace.source,
    onOpen: (ref) => {
      const line = ref.start_line ?? 1;
      const place = messages.evidence.lines(ref.path ?? "", line, line);
      act(`${messages.evidence.openInEditor} ${place}`);
    },
  };
}

/** The layout of the working screens: list, detail and evidence. */
export function Columns(props: Props) {
  const { source, onOpen, listTitle, list, detailTitle, children, subject } = props;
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
        <EvidencePanel subject={subject} source={source} onOpen={onOpen} />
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
