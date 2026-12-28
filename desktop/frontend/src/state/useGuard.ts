import { useCallback, useEffect, useRef, useState } from "react";
import type { ApiClient } from "../api/client";

export interface Guard {
  /** An editor says whether it holds unsaved changes. */
  setDirty: (dirty: boolean) => void;
  /** Runs the action now, or after the person agrees to lose the changes. */
  request: (action: () => void) => void;
  /** Set while the question is open. */
  asking?: { discard: () => void; stay: () => void };
}

/** Protects unsaved changes from navigation and from closing (DK-10). */
export function useGuard(client: ApiClient): Guard {
  const dirty = useRef(false);
  const [pending, setPending] = useState<() => void>();

  const setDirty = useCallback(
    (value: boolean) => {
      if (dirty.current === value) return;
      dirty.current = value;
      client.setDirty(value);
    },
    [client],
  );
  const request = useCallback((action: () => void) => {
    if (dirty.current) setPending(() => action);
    else action();
  }, []);

  useEffect(() => client.onCloseRequested(() => setPending(() => () => client.quit())), [client]);
  useEffect(() => {
    // A browser asks by itself; the app window is held by the Go side.
    const hold = (event: BeforeUnloadEvent) => {
      if (dirty.current) event.preventDefault();
    };
    window.addEventListener("beforeunload", hold);
    return () => window.removeEventListener("beforeunload", hold);
  }, []);

  const asking = pending && {
    discard: () => {
      setPending(undefined);
      setDirty(false);
      pending();
    },
    stay: () => setPending(undefined),
  };
  return { setDirty, request, asking };
}
