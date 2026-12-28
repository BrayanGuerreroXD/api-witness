import type { ApiClient } from "./client";

/** Client backed by the generated Wails bindings. */
export function createWailsClient(): ApiClient {
  return {
    // Loaded on demand so that the Wails runtime never starts in a plain browser.
    info: async () => {
      const system = await import(
        "../../bindings/github.com/brayanguerrero/apiwitness/desktop/services/system"
      );
      return system.Info();
    },
  };
}
