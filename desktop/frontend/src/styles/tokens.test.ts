import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

const css = readFileSync("src/styles/tokens.css", "utf8");

/** The light and dark value of every colour token. */
const tokens = new Map(
  [...css.matchAll(/--aw-([\w-]+): light-dark\((#\w{6}), (#\w{6})\);/g)].map(
    ([, name, light, dark]) => [name as string, [light as string, dark as string]],
  ),
);

const themes = ["light", "dark"] as const;
const surfaces = ["", "-sunken", "-raised", "-hover", "-selected"].map((s) => `surface${s}`);
const texts = [...tokens.keys()].filter((name) => /^(text|accent|label-|state-)/.test(name));
const code = [...tokens.keys()].filter((name) => /^code-(?!highlight)/.test(name));

function colour(name: string, theme: number): string {
  const value = tokens.get(name)?.[theme];
  if (!value) throw new Error(`unknown token ${name}`);
  return value;
}

/** Relative luminance as defined by WCAG 2.2. */
function luminance(hex: string): number {
  const [r = 0, g = 0, b = 0] = [1, 3, 5].map((at) => {
    const channel = Number.parseInt(hex.slice(at, at + 2), 16) / 255;
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
  const [high = 0, low = 0] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (high + 0.05) / (low + 0.05);
}

describe.each(themes.map((theme, index) => ({ theme, index })))("$theme theme", ({ index }) => {
  const pairs = [
    ...texts.flatMap((text) => surfaces.map((surface) => [text, surface])),
    ...["text", "text-muted", ...code].flatMap((text) =>
      ["surface", "code-highlight"].map((surface) => [text, surface]),
    ),
    ["on-accent", "accent"],
  ] as [string, string][];

  it.each(pairs)("TestAC_DK_11_%s on %s reaches 4.5:1", (text, surface) => {
    expect(contrast(colour(text, index), colour(surface, index))).toBeGreaterThanOrEqual(4.5);
  });

  it.each(["border-strong", "focus"])("%s reaches 3:1 as a control boundary", (name) => {
    expect(contrast(colour(name, index), colour("surface", index))).toBeGreaterThanOrEqual(3);
  });
});

it("has a label colour for each of the six labels", () => {
  expect(texts.filter((name) => name.startsWith("label-"))).toHaveLength(6);
});
