import { useState } from "react";
import type { ApiClient } from "../api/client";
import { useResource } from "./useResource";
import { useVisibleInterval } from "./useVisibleInterval";

/**
 * The run requests waiting for a person. A new one is seen with the next change
 * (AC-DK-3); expiry records none, so the list is also read every few seconds.
 */
export function useApprovals(client: ApiClient, projectId: string | undefined, revision: number) {
  const [now, setNow] = useState(() => Date.now());
  useVisibleInterval(async () => setNow(Date.now()), 5000);
  const list = useResource(
    projectId ?? "",
    async () => (projectId ? await client.listApprovals(projectId) : []),
    revision + now,
  );
  const pending = (list.data ?? []).filter((a) => Date.parse(a.expires_at) > now);
  return { pending, now };
}
