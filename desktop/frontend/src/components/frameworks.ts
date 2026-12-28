import type { Framework } from "../api/types";

export interface FrameworkGroup {
  /** Name and version, such as `spring-mvc 3.5.14`. */
  label: string;
  /** Every place the framework was detected, one for each module. */
  detections: Framework[];
}

/** A project of many modules reports one framework for each; show it once. */
export function groupFrameworks(frameworks: Framework[], unknown = ""): FrameworkGroup[] {
  const groups = new Map<string, Framework[]>();
  for (const f of frameworks) {
    const label = `${f.name} ${f.version || unknown}`.trim();
    groups.set(label, [...(groups.get(label) ?? []), f]);
  }
  return [...groups].map(([label, detections]) => ({ label, detections }));
}
