import { messages } from "../messages";
import type { Runner } from "../state/useRunner";
import { ErrorState } from "./States";

const m = messages.run;

/** Progress of the running scenario, with stop, or why it failed. */
export function RunBar({ runner }: { runner: Runner }) {
  const { running, error } = runner;
  if (!running) return error ? <ErrorState error={error} retry={runner.dismiss} inline /> : null;
  const { progress, stops } = running;
  return (
    <div className="flex items-center gap-3 border-line border-b bg-raised px-3 py-1.5">
      <span role="status" className="font-semibold">
        {progress?.total ? m.running(progress.done ?? 0, progress.total) : m.starting}
      </span>
      <progress
        aria-label={m.title}
        max={progress?.total || undefined}
        value={progress?.total ? (progress.done ?? 0) : undefined}
      />
      <span className="min-w-0 flex-1 truncate font-mono text-muted text-sm">
        {stops > 0 ? m.stopping : progress?.message}
      </span>
      <button type="button" className="btn" disabled={!running.runId} onClick={runner.stop}>
        {stops > 0 ? m.stopAll : m.stop}
      </button>
    </div>
  );
}
