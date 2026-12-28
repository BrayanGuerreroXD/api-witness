import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { contentPolicy, policy } from "../contentPolicy";
import { Breakable } from "./components/Breakable";
import { CodeView } from "./components/CodeView";
import { visible } from "./components/visible";
import { byRecency, keepOnly, recentIds, remember } from "./state/recent";

const hostile = '<img src=x onerror="window.pwned=1"><script>window.pwned=1</script>';

function sources(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) return sources(path);
    return /\.tsx?$/.test(entry.name) && !entry.name.includes(".test.") ? [path] : [];
  });
}

describe("DK-14: source and responses are text, never markup", () => {
  it("shows HTML in code and names as text", () => {
    const { container } = render(
      <>
        <CodeView text={hostile} label="code" />
        <Breakable text={hostile} />
      </>,
    );
    expect(container.querySelector("img, script")).toBeNull();
    expect(container.textContent).toContain("<script>");
  });

  it("never turns a string into markup or code", () => {
    const sinks =
      /dangerouslySetInnerHTML|innerHTML|outerHTML|insertAdjacentHTML|document\.write|\beval\(|new Function/;
    const found = sources("src").filter((file) => sinks.test(readFileSync(file, "utf8")));
    expect(found).toEqual([]);
  });

  it("builds the page with a policy that allows only the app's own scripts", () => {
    const plugin = contentPolicy();
    expect(plugin.apply).toBe("build");
    const tags = (plugin.transformIndexHtml as unknown as () => { attrs: { content: string } }[])();
    expect(tags[0]?.attrs.content).toBe(policy);
    expect(policy).toContain("default-src 'none'");
    expect(policy).toContain("script-src 'self';");
    expect(policy).not.toContain("unsafe-eval");
  });
});

describe("Trojan Source", () => {
  it("writes reordering and invisible characters as code points", () => {
    expect(visible("a\u202eb\u2066c\u200bd\u001be\n\t")).toBe(
      "a<U+202E>b<U+2066>c<U+200B>d<U+001B>e\n\t",
    );
    const { container } = render(<Breakable text={"src/\u202egpj.java"} />);
    expect(container.textContent).toBe("src/<U+202E>gpj.java");
  });

  it("draws them in the code viewer", () => {
    const { container } = render(<CodeView text={"x\u202ey\u202az"} label="code" />);
    expect(container.textContent).not.toMatch(/[\u202a\u202e]/);
  });
});

describe("AC-SE-4: the window keeps no trace of a deleted project", () => {
  it("forgets the ids of projects that are gone", () => {
    remember("deleted");
    remember("kept");
    keepOnly([{ id: "kept" }]);
    expect(recentIds()).toEqual(["kept"]);
    expect(byRecency([{ id: "kept" }])).toHaveLength(1);
    keepOnly([]);
    expect(recentIds()).toEqual([]);
  });
});
