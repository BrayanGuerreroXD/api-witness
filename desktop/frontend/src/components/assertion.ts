import type { Assertion } from "../api/types-scenarios";
import { messages } from "../messages";

/** An assertion as a sentence. */
export function assertionText(a: Assertion): string {
  const m = messages.step;
  if (a.status !== undefined) return m.status(a.status);
  if (a.max_ms !== undefined) return m.maxMs(a.max_ms);
  if (a.header) return m.header(a.header);
  const path = a.body ?? "";
  if (a.equals !== undefined) return m.equals(path, JSON.stringify(a.equals));
  if (a.in) return m.in(path, a.in.map(String).join(", "));
  if (a.type) return m.type(path, a.type);
  return a.exists === false ? m.absent(path) : m.exists(path);
}
