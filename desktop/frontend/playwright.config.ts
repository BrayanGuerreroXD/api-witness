import { defineConfig } from "@playwright/test";

const url = "http://127.0.0.1:4317";

export default defineConfig({
  testDir: "e2e",
  // The installed Edge is used, so no browser download is needed.
  use: { baseURL: url, channel: "msedge" },
  webServer: {
    command: "pnpm exec vite --port 4317 --strictPort",
    url,
    env: { VITE_FAKE: "1" },
    reuseExistingServer: false,
  },
});
