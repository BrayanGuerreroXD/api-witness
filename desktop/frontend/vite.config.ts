import { readFileSync } from "node:fs";
import { availableParallelism } from "node:os";
import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";
import { contentPolicy } from "./contentPolicy.ts";

// The bindings lie under the path of the Go module. tsconfig.json names it
// once; the bundler reads it from there.
const { compilerOptions } = JSON.parse(
  readFileSync(new URL("./tsconfig.json", import.meta.url), "utf8"),
) as { compilerOptions: { paths: { "@backend/*": [string] } } };
const backend = compilerOptions.paths["@backend/*"][0].replace("*", "");

export default defineConfig({
  resolve: {
    alias: { "@backend/": fileURLToPath(new URL(backend, import.meta.url)) },
  },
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
    // Never more workers than processors: a build machine of a private
    // repository has two, and four workers there ran out of time.
    maxWorkers: Math.min(4, availableParallelism()),
    // A screen test draws the whole window, which takes several seconds on
    // two busy processors. A test that hangs still ends.
    testTimeout: 20_000,
    include: ["src/**/*.test.{ts,tsx}"],
    setupFiles: ["./src/test/setup.ts"],
  },
});
