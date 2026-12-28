import type { ApiClient } from "./client";

/** The native bridges a webview offers to the Wails runtime. */
interface WebviewHost {
  chrome?: { webview?: { postMessage?: unknown } };
  webkit?: { messageHandlers?: { external?: unknown } };
  wails?: { invoke?: unknown };
}

export function hasWailsRuntime(host: object = window): boolean {
  const { chrome, webkit, wails } = host as WebviewHost;
  return Boolean(
    chrome?.webview?.postMessage || webkit?.messageHandlers?.external || wails?.invoke,
  );
}

export interface Backend {
  client: ApiClient;
  /** True with the fake, whose data is made up. */
  demo: boolean;
}

/**
 * Picks the fake when asked for, or when there is no Wails runtime to call. The
 * fake and its data are separate chunks that the app window never loads.
 */
export async function createBackend(): Promise<Backend> {
  if (import.meta.env.VITE_FAKE === "1" || !hasWailsRuntime()) {
    const { createFakeClient } = await import("./fake");
    const { variant } = await import("./fake-variants");
    const client = variant(createFakeClient({ stepMs: 200 }), window.location.search);
    return { client, demo: true };
  }
  const { createWailsClient } = await import("./wails");
  return { client: createWailsClient(), demo: false };
}
