import { useCallback, useState } from "react";
import type { ApiClient } from "../api/client";
import { type ApiError, toApiError } from "../api/errors";
import type { Progress, RunView } from "../api/types";

export interface Running {
  projectId: string;
  runId?: string;
  progress?: Progress;
  /** How often stop was asked: the second time also stops the always steps. */
  stops: number;
}

export interface Runner {
  running?: Running;
  error?: ApiError;
  /** Starts one run and returns its id once it finished. */
  start: (
    projectId: string,
    execute: (onProgress: (p: Progress) => void) => Promise<RunView>,
  ) => Promise<string | undefined>;
  stop: () => void;
  dismiss: () => void;
}

/** The one run this window has started; it survives navigation. */
export function useRunner(client: ApiClient): Runner {
  const [running, setRunning] = useState<Running>();
  const [error, setError] = useState<ApiError>();

  const start = useCallback<Runner["start"]>(async (projectId, execute) => {
    setError(undefined);
    setRunning({ projectId, stops: 0 });
    try {
      const view = await execute((progress) =>
        setRunning((old) => old && { ...old, runId: progress.id ?? old.runId, progress }),
      );
      return view.run?.id;
    } catch (failure) {
      setError(toApiError(failure));
      return undefined;
    } finally {
      setRunning(undefined);
    }
  }, []);

  const stop = useCallback(() => {
    if (!running?.runId) return;
    client.cancelRun(running.projectId, running.runId).catch((f) => setError(toApiError(f)));
    setRunning({ ...running, stops: running.stops + 1 });
  }, [client, running]);

  const dismiss = useCallback(() => setError(undefined), []);
  return { running, error, start, stop, dismiss };
}
