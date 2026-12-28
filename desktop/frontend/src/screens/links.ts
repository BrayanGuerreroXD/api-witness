import type { Step } from "../api/types-scenarios";
import type { Link } from "../components/StepCard";

/** The variables that flow into and out of each step. */
export function variableLinks(steps: Step[]): { uses: Link[]; usedBy: Link[] }[] {
  const links = steps.map(() => ({ uses: [] as Link[], usedBy: [] as Link[] }));
  const owners = new Map<string, number>();
  steps.forEach((step, i) => {
    const request = JSON.stringify(step.request ?? {});
    const names = new Set([...request.matchAll(/\{\{([A-Za-z_]\w*)\}\}/g)].map((m) => m[1]));
    for (const name of names) {
      const owner = owners.get(name as string);
      const from = owner === undefined ? undefined : steps[owner];
      if (owner === undefined || !from) continue;
      links[i]?.uses.push({ name: name as string, step: from.id });
      links[owner]?.usedBy.push({ name: name as string, step: step.id });
    }
    for (const name of Object.keys(step.extract ?? {})) owners.set(name, i);
  });
  return links;
}
