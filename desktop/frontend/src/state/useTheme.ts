import { useEffect } from "react";
import type { ApiClient } from "../api/client";
import { useResource } from "./useResource";

/** Follows the theme set for the project; system needs no attribute (DK-12). */
export function useTheme(client: ApiClient, projectId: string | undefined, revision: number) {
  const theme = useResource(
    projectId ?? "",
    async () => (projectId ? (await client.getSettings(projectId)).theme : "system"),
    revision,
  ).data;

  useEffect(() => {
    if (!theme) return;
    const root = document.documentElement;
    if (theme === "system") delete root.dataset.theme;
    else root.dataset.theme = theme;
  }, [theme]);
}
