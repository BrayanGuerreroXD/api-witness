import type { ApiClient, SystemInfo } from "./client";

export const fakeSystemInfo: SystemInfo = {
  version: "0.0.0-fake",
  commit: "fake",
  os: "browser",
};

/** In-memory client for browser development and tests. */
export function createFakeClient(info: SystemInfo = fakeSystemInfo): ApiClient {
  return {
    info: async () => ({ ...info }),
  };
}
