import type { SourceRef, SourceView } from "../api/types";
import { sources } from "./sources";

/** The cited lines with some context around them, as the core would cut them. */
export function excerpt(ref: SourceRef, context = 3): SourceView | undefined {
  const text = ref.path ? sources[ref.path] : undefined;
  if (!ref.path || text === undefined) return undefined;
  const lines = text.replace(/\n$/, "").split("\n");
  const start = Math.max(1, (ref.start_line ?? 1) - context);
  const end = Math.min(lines.length, (ref.end_line ?? lines.length) + context);
  return {
    path: ref.path,
    start_line: start,
    end_line: end,
    total_lines: lines.length,
    truncated: false,
    untrusted_text: lines.slice(start - 1, end).join("\n"),
  };
}
