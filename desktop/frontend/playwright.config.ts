import { defineConfig } from "@playwright/test";

const url = "http://127.0.0.1:4317";

export default defineConfig({
  testDir: "e2e",
  // A runner of GitHub may have two processors, and Playwright counts workers by
  // cores: there, one worker and more time for the first load of the pages.
  workers: process.env.CI ? 1 : undefined,
  timeout: process.env.CI ? 90_000 : 30_000,
  // The installed Edge is used, so no browser download is needed.
  use: { baseURL: url, channel: "msedge" },
  webServer: {
    command: "pnpm exec vite --port 4317 --strictPort",
    url,
    env: { VITE_FAKE: "1" },
    reuseExistingServer: false,
  },
});
