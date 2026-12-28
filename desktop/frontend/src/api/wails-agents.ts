/* The bindings of investigations. */
import type { InvestigationClient } from "./client";
import type { ConsentView, InvestigationView, TraceView } from "./types";
import { call, services } from "./wails-call";

export function createInvestigationClient(): InvestigationClient {
  const consent = (run: () => PromiseLike<unknown>) =>
    call(run) as Promise<unknown> as Promise<ConsentView>;
  return {
    getConsent: (id, agent) =>
      consent(async () => (await services()).Investigations.GetConsent({ project_id: id, agent })),
    acceptConsent: (id, agent) =>
      consent(async () =>
        (await services()).Investigations.AcceptConsent({ project_id: id, agent }),
      ),
    investigate: async (id, gap, agent, { onProgress, signal }) => {
      const [{ Investigations }, events, { Events }] = await Promise.all([
        services(),
        import("../../bindings/events"),
        import("@wailsio/runtime"),
      ]);
      signal.throwIfAborted();
      const operation = crypto.randomUUID();
      const off = Events.On(events.InvestigationProgress, ({ data }) => {
        if (data.operation_id === operation) onProgress(data.progress);
      });
      // The Go side ends the call only once the agent's processes are gone.
      const stop = () => void Investigations.Stop(operation);
      signal.addEventListener("abort", stop);
      try {
        return (await call(() =>
          Investigations.Investigate(operation, { project_id: id, gap_id: gap, agent }),
        )) as InvestigationView;
      } finally {
        signal.removeEventListener("abort", stop);
        off();
      }
    },
    getTrace: (id, trace) =>
      call(async () =>
        (await services()).Investigations.GetTrace({ project_id: id, trace_id: trace }),
      ) as Promise<unknown> as Promise<TraceView>,
  };
}
