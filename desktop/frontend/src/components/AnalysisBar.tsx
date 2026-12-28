import { messages } from "../messages";
import type { Analysis } from "../state/useAnalysis";
import { ErrorState } from "./States";

const m = messages.analysis;

/** Progress of the running analysis, with cancel, or why it failed. */
export function AnalysisBar({ analysis }: { analysis: Analysis }) {
  const { running, error } = analysis;
  if (running) {
    const { progress, path } = running;
    const stage = progress ? (m.stages[progress.stage] ?? progress.stage) : m.starting;
    return (
      <div className="flex items-center gap-3 border-line border-b bg-raised px-3 py-1.5">
        <span role="status" className="whitespace-nowrap font-semibold">
          {stage}
        </span>
        <progress
          aria-label={m.progress}
          max={progress?.total || undefined}
          value={progress?.total ? (progress.done ?? 0) : undefined}
        />
        <span className="min-w-0 flex-1 truncate font-mono text-muted text-sm">
          {progress?.message ?? path}
        </span>
        <button type="button" className="btn" onClick={analysis.cancel}>
          {m.cancel}
        </button>
      </div>
    );
  }
  return error ? <ErrorState error={error} retry={analysis.dismiss} inline /> : null;
}
