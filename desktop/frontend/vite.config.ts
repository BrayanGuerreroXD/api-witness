import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";
import { contentPolicy } from "./contentPolicy.ts";

export default defineConfig({
  plugins: [react(), tailwindcss(), contentPolicy()],
  server: {
    host: "127.0.0.1",
    port: 9245,
    strictPort: true,
  },
  test: {
    environment: "jsdom",
    // Times are shown in local time; the tests read them in one zone.
    env: { TZ: "UTC" },
    // One worker per core leaves some without an answer on a busy machine.
    maxWorkers: 4,
    include: ["src/**/*.test.{ts,tsx}"],
  },
});
