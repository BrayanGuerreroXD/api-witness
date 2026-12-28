import type { ProjectView } from "../api/types";
import { groupFrameworks } from "../components/frameworks";
import { messages } from "../messages";

interface Props {
  project?: ProjectView;
  /** Run requests waiting for a decision. */
  pending: number;
  busy: boolean;
  onSwitch: () => void;
  onAnalyze: () => void;
  onApprovals: () => void;
}

/** The project in view, with its operation and gap counts (DK-7). */
export function TopBar({ project, pending, busy, onSwitch, onAnalyze, onApprovals }: Props) {
  const framework =
    groupFrameworks(project?.frameworks ?? [])
      .map((g) => g.label)
      .join(", ") || messages.frameworkUnknown;

  return (
    <header className="flex flex-wrap items-center gap-x-3 gap-y-1 border-line border-b bg-raised px-3 py-1.5">
      <span className="font-semibold">{messages.appName}</span>
      {project ? (
        <>
          <span className="border-line border-l pl-3 font-mono">{project.name}</span>
          <span
            className="truncate text-muted @max-3xl:whitespace-normal"
            title={messages.projectSummary(framework, project.operations, project.gaps)}
          >
            {messages.projectSummary(framework, project.operations, project.gaps)}
          </span>
          <button type="button" className="btn" onClick={onSwitch}>
            {messages.switchProject}
          </button>
        </>
      ) : (
        <span className="text-muted">{messages.noProject}</span>
      )}
      {/* Disabled until there is a project to act on. */}
      <button type="button" disabled={!project || busy} className="btn ml-auto" onClick={onAnalyze}>
        {messages.analyze}
      </button>
      <button type="button" disabled={!project} className="btn" onClick={onApprovals}>
        {messages.approvals}
        {pending > 0 && (
          <span className="rounded-full bg-accent px-1.5 font-semibold text-on-accent text-xs">
            {pending}
          </span>
        )}
      </button>
    </header>
  );
}
