import type { ApiClient } from "./client";
import { createFakeClient } from "./fake";
import { createWailsClient } from "./wails";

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

/** Picks the fake when asked for, or when there is no Wails runtime to call. */
export function createClient(): ApiClient {
  if (import.meta.env.VITE_FAKE === "1" || !hasWailsRuntime()) {
    return createFakeClient();
  }
  return createWailsClient();
}
