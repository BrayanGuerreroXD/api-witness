import type { ComponentProps, ReactNode } from "react";
import { EvidencePanel, type Subject } from "../components/EvidencePanel";
import { Panel } from "../components/Panel";
import { messages } from "../messages";

type Evidence = Pick<ComponentProps<typeof EvidencePanel>, "source" | "onOpen">;

interface Props extends Evidence {
  listTitle: string;
  list: ReactNode;
  detailTitle: string;
  children: ReactNode;
  subject?: Subject;
}

/** The layout of the working screens: list, detail and evidence. */
export function Columns(props: Props) {
  const { source, onOpen, listTitle, list, detailTitle, children, subject } = props;
  return (
    <div className="flex h-full min-h-0 @max-3xl:flex-col @max-3xl:overflow-auto">
      <Panel title={listTitle} side="left" initialWidth={260} maxWidth={360}>
        {list}
      </Panel>
      <section
        aria-label={detailTitle}
        className="flex min-h-0 min-w-0 flex-1 flex-col @max-3xl:flex-none"
      >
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
