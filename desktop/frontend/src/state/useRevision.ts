import { useCallback, useRef, useState } from "react";
import type { ApiClient } from "../api/client";
import { useVisibleInterval } from "./useVisibleInterval";

/**
 * A number that grows whenever any process changes the project (AR-13). What is
 * loaded with it as revision is read again.
 */
export function useRevision(client: ApiClient, projectId?: string) {
  const [revision, setRevision] = useState(0);
  const seen = useRef({ project: projectId, id: 0 });
  if (seen.current.project !== projectId) seen.current = { project: projectId, id: 0 };

  useVisibleInterval(async () => {
    const at = seen.current;
    if (!at.project) return;
    const set = await client.changes(at.project, at.id);
    if (seen.current !== at || !set.changes?.length) return;
    at.id = set.last_id;
    setRevision((n) => n + 1);
  });

  const bump = useCallback(() => setRevision((n) => n + 1), []);
  return { revision, bump };
}
