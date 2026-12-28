import { SearchX } from "lucide-react";
import type { Framework, GapReason, ProjectView } from "../api/types";
import { Breakable } from "../components/Breakable";
import { EmptyState } from "../components/EmptyState";
import { formatTime } from "../components/format";
import { type FrameworkGroup, groupFrameworks } from "../components/frameworks";
import { ErrorState, Loading } from "../components/States";
import { StatusBadge } from "../components/StatusBadge";
import { messages } from "../messages";
import type { Resource } from "../state/useResource";

const m = messages.overview;

interface Props {
  project: Resource<ProjectView | undefined>;
  onAnalyze: (path: string) => void;
  openApi: () => void;
}

function Count({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded border border-line bg-raised px-3 py-2">
      <dt className="text-muted text-sm">{label}</dt>
      <dd className="font-semibold text-lg">{value}</dd>
    </div>
  );
}

function place({ evidence }: Framework): string | undefined {
  if (!evidence?.path) return undefined;
  const start = evidence.start_line ?? 1;
  return messages.evidence.lines(evidence.path, start, evidence.end_line ?? start);
}

/** One framework, where it was first detected, and the other modules on demand. */
function FrameworkEntry({ group }: { group: FrameworkGroup }) {
  const [first, ...rest] = group.detections;
  const at = first && place(first);
  return (
    <li>
      <span className="font-semibold">{group.label}</span>
      <span className="block wrap-anywhere font-mono text-muted text-sm">
        {at ? m.detectedAt(at) : m.detectionUnknown}
      </span>
      {rest.length > 0 && (
        <details className="text-muted text-sm">
          <summary className="cursor-pointer">{m.moreModules(rest.length)}</summary>
          <ul className="wrap-anywhere font-mono">
            {rest.map((f) => (
              <li key={f.module}>{`${f.module}: ${place(f) ?? m.detectionUnknown}`}</li>
            ))}
          </ul>
        </details>
      )}
    </li>
  );
}

/** What is known about the project, what is not, and what to do next. */
export function OverviewScreen({ project, onAnalyze, openApi }: Props) {
  const view = project.data;
  if (!view) {
    if (project.error) return <ErrorState error={project.error} retry={project.reload} />;
    return <Loading />;
  }
  if (view.operations === 0) {
    const action = { label: m.analyzeAgain, run: () => onAnalyze(view.root) };
    const frameworks = view.frameworks?.length ? m.noOperations : m.noFramework;
    return <EmptyState icon={SearchX} title={m.emptyTitle} text={frameworks} action={action} />;
  }
  const reasons = Object.entries(view.gaps_by_reason ?? {}) as [GapReason, number][];
  const runs = view.last_runs ?? [];
  const reanalyze = view.stale_facts > 0 || !view.analyzed_at;

  return (
    <div
      // biome-ignore lint/a11y/noNoninteractiveTabindex: the scrolling area must take the keyboard.
      tabIndex={0}
      className="flex h-full flex-col gap-4 overflow-auto p-4"
    >
      {project.error && <ErrorState error={project.error} retry={project.reload} inline />}
      <header>
        <h1 className="font-semibold text-lg">{view.name}</h1>
        <p className="break-all font-mono text-muted text-sm">
          <Breakable text={view.root} />
        </p>
      </header>
      {(view.gaps > 0 || view.stale_facts > 0) && (
        <p className="rounded border border-line bg-raised p-2 text-warning">
          {m.partial(view.gaps, view.stale_facts)}
        </p>
      )}
      <section aria-label={m.framework}>
        <h2 className="heading pb-1">{m.framework}</h2>
        {view.frameworks?.length ? (
          <ul>
            {groupFrameworks(view.frameworks, m.noVersion).map((group) => (
              <FrameworkEntry key={group.label} group={group} />
            ))}
          </ul>
        ) : (
          <p className="text-muted">{m.noFramework}</p>
        )}
      </section>
      <dl className="grid grid-cols-2 gap-2 md:grid-cols-4">
        <Count label={m.operations} value={view.operations} />
        <Count label={m.gaps} value={view.gaps} />
        <Count label={m.facts} value={view.facts} />
        <Count label={m.stale} value={view.stale_facts} />
      </dl>
      {view.analyzed_at && (
        <p className="text-muted text-sm">{m.analyzedAt(formatTime(view.analyzed_at))}</p>
      )}
      <section aria-label={m.gapsByReason}>
        <h2 className="heading pb-1">{m.gapsByReason}</h2>
        {reasons.length === 0 ? (
          <p className="text-muted">{messages.detail.noGaps}</p>
        ) : (
          <ul>
            {reasons.map(([reason, n]) => (
              <li key={reason}>{`${messages.detail.gapReasons[reason]}: ${n}`}</li>
            ))}
          </ul>
        )}
      </section>
      <section aria-label={m.lastRuns}>
        <h2 className="heading pb-1">{m.lastRuns}</h2>
        {runs.length === 0 ? (
          <p className="text-muted">{m.noRuns}</p>
        ) : (
          <ul className="flex flex-col gap-1">
            {runs.map((run) => (
              <li key={run.id} className="flex items-center gap-2">
                <StatusBadge status={run.state} />
                <span className="font-mono text-sm">{run.scenario_id}</span>
                <span className="text-muted text-sm">
                  {formatTime(run.started_at)} · {run.environment}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>
      <section aria-label={m.next} className="flex flex-col items-start gap-1">
        <h2 className="heading">{m.next}</h2>
        <p>{view.next_action}</p>
        <button
          type="button"
          className="btn"
          onClick={reanalyze ? () => onAnalyze(view.root) : openApi}
        >
          {reanalyze ? m.analyzeAgain : m.openApi}
        </button>
      </section>
    </div>
  );
}
