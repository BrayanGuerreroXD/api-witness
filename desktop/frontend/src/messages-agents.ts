/* The texts of investigations and traces (DK-13). */
const count = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`;

export const agentMessages = {
  investigation: {
    title: "Investigate a gap",
    agents: "Agent",
    none: "No agent is known.",
    notInstalled: "Not installed",
    mcpOnly: "Not launched by ApiWitness",
    version: (version: string) => `version ${version}`,
    untested: "this version was not tried by the authors",
    notice: "What happens",
    accepted: "You accepted this notice for this project.",
    accept: "Accept and investigate",
    start: "Investigate",
    busy: "One investigation runs at a time.",
    running: (agent: string) => `Investigating with ${agent}`,
    stages: {
      preparing: "Preparing",
      running: "Running",
      tool: "Using a tool",
    } as Record<string, string>,
    calls: (n: number) => count(n, "tool call"),
    stop: "Stop investigation",
    stopping: "Stopping the agent",
    stopped: "The investigation was stopped.",
    accepted_title: "Trace accepted",
    rejected_title: "Trace rejected",
    acceptedText: (n: number) =>
      `The checker accepted the trace. ${count(n, "fact")} marked Traced by agent.`,
    rejectedText: "No fact was added. The checker found these problems:",
    check: (check: string, step: number | undefined) => (step ? `${check}, step ${step}` : check),
    attempts: (n: number) => `${count(n, "attempt")} left for this agent.`,
    cost: (usage: string) => `Reported cost: ${usage}`,
    noCost: "The agent reported no cost.",
    viewTrace: "View trace",
    close: "Close the result",
  },
  trace: {
    title: "Trace",
    by: (agent: string, model: string) => `Traced by ${agent}, model ${model}`,
    conclusion: "Conclusion",
    links: "Links",
    link: (n: number, from: string, to: string, relation: string) =>
      `${n}. ${from} ${relation.replace("_", " ")} ${to}`,
    assumptions: "Assumptions",
    noAssumptions: "The agent stated no assumption.",
    facts: "Facts this trace supports are marked Traced by agent.",
  },
};
