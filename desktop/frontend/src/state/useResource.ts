import { useCallback, useEffect, useState } from "react";
import { type ApiError, toApiError } from "../api/errors";

export interface Resource<T> {
  data?: T;
  error?: ApiError;
  /** True until the first answer for this key. */
  loading: boolean;
  reload: () => void;
}

/**
 * Loads what `key` names, and again when `revision` changes. A reload keeps the
 * previous answer on screen, so that selection and scroll survive it.
 */
export function useResource<T>(key: string, load: () => Promise<T>, revision = 0): Resource<T> {
  const [state, setState] = useState<{ key: string; data?: T; error?: ApiError }>({ key: "" });
  const [attempt, setAttempt] = useState(0);

  // biome-ignore lint/correctness/useExhaustiveDependencies: key names what load reads.
  useEffect(() => {
    let current = true;
    load().then(
      (data) => current && setState({ key, data }),
      (error) =>
        current &&
        setState((old) => ({
          key,
          data: old.key === key ? old.data : undefined,
          error: toApiError(error),
        })),
    );
    return () => {
      current = false;
    };
  }, [key, revision, attempt]);

  const reload = useCallback(() => setAttempt((n) => n + 1), []);
  const mine = state.key === key;
  return {
    data: mine ? state.data : undefined,
    error: mine ? state.error : undefined,
    loading: !mine,
    reload,
  };
}
