import { useCallback, useEffect, useRef, useState } from "react";
import type { ApiClient } from "../api/client";
import { type ApiError, toApiError } from "../api/errors";
import type { GapView, InvestigationView, Progress } from "../api/types";

export interface Investigating {
  gap: GapView;
  agent: string;
  progress?: Progress;
  tools: number;
  stopping: boolean;
}

export interface Investigation {
  running?: Investigating;
  /** How the last one ended. */
  result?: { agent: string; view: InvestigationView };
  error?: ApiError;
  start: (projectId: string, gap: GapView, agent: string) => void;
  stop: () => void;
  dismiss: () => void;
}

/** One investigation at a time; it survives navigation (DK-9). */
export function useInvestigation(client: ApiClient, onEnd: () => void): Investigation {
  const [running, setRunning] = useState<Investigating>();
  const [result, setResult] = useState<Investigation["result"]>();
  const [error, setError] = useState<ApiError>();
  const controller = useRef<AbortController>(undefined);

  useEffect(() => () => controller.current?.abort(), []);

  const start = useCallback<Investigation["start"]>(
    (projectId, gap, agent) => {
      if (controller.current) return;
      const mine = new AbortController();
      controller.current = mine;
      setError(undefined);
      setResult(undefined);
      setRunning({ gap, agent, tools: 0, stopping: false });
      const onProgress = (progress: Progress) =>
        setRunning(
          (old) =>
            old && { ...old, progress, tools: old.tools + (progress.stage === "tool" ? 1 : 0) },
        );
      client
        .investigate(projectId, gap.id, agent, { onProgress, signal: mine.signal })
        .then(
          (view) => setResult({ agent, view }),
          (failure) => setError(toApiError(failure)),
        )
        .finally(() => {
          controller.current = undefined;
          setRunning(undefined);
          onEnd();
        });
    },
    [client, onEnd],
  );

  const stop = useCallback(() => {
    controller.current?.abort();
    setRunning((old) => old && { ...old, stopping: true });
  }, []);
  const dismiss = useCallback(() => {
    setError(undefined);
    setResult(undefined);
  }, []);
  return { running, result, error, start, stop, dismiss };
}
