import { useCallback, useEffect, useRef, useState } from "react";
import type { ApiClient } from "../api/client";
import { type ApiError, toApiError } from "../api/errors";
import type { Progress, ProjectView } from "../api/types";

export interface Analysis {
  /** Set while an analysis runs. */
  running?: { path: string; progress?: Progress };
  error?: ApiError;
  start: (path: string) => void;
  cancel: () => void;
  dismiss: () => void;
}

/** One analysis at a time, with progress and cancellation (DK-9). */
export function useAnalysis(client: ApiClient, onDone: (project: ProjectView) => void): Analysis {
  const [running, setRunning] = useState<Analysis["running"]>();
  const [error, setError] = useState<ApiError>();
  const controller = useRef<AbortController>(undefined);

  useEffect(() => () => controller.current?.abort(), []);

  const start = useCallback(
    (path: string) => {
      if (controller.current) return;
      const mine = new AbortController();
      controller.current = mine;
      setError(undefined);
      setRunning({ path });
      const onProgress = (progress: Progress) => {
        if (!mine.signal.aborted) setRunning({ path, progress });
      };
      client
        .analyze(path, { onProgress, signal: mine.signal })
        .then(
          (project) => !mine.signal.aborted && onDone(project),
          (failure) => !mine.signal.aborted && setError(toApiError(failure)),
        )
        .finally(() => {
          controller.current = undefined;
          setRunning(undefined);
        });
    },
    [client, onDone],
  );

  const cancel = useCallback(() => controller.current?.abort(), []);
  const dismiss = useCallback(() => setError(undefined), []);
  return { running, error, start, cancel, dismiss };
}
