import { describe, expect, it } from "vitest";
import { hasWailsRuntime } from ".";

describe("hasWailsRuntime", () => {
  it.each([
    ["a plain browser", { chrome: {} }, false],
    ["WebView2", { chrome: { webview: { postMessage: () => {} } } }, true],
    ["WKWebView", { webkit: { messageHandlers: { external: {} } } }, true],
    ["Android WebView", { wails: { invoke: () => {} } }, true],
  ])("detects %s", (_name, host, want) => {
    expect(hasWailsRuntime(host)).toBe(want);
  });
});
