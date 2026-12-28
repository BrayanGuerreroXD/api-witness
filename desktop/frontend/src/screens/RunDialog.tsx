import { Play } from "lucide-react";
import { useState } from "react";
import type { ApiClient } from "../api/client";
import type { RunPlan, ScenarioView } from "../api/types";
import { assertionText } from "../components/assertion";
import { Dialog } from "../components/Dialog";
import { EvidenceLabel } from "../components/EvidenceLabel";
import { Field, Select } from "../components/Field";
import { ErrorState, Loading } from "../components/States";
import { messages } from "../messages";
import { useResource } from "../state/useResource";

const m = messages.run;

/** The text of an unproven assertion, not its position. */
export function unprovenText(view: ScenarioView | undefined, step: string, index: number): string {
  const assertion = view?.scenario.steps?.find((s) => s.id === step)?.assert?.[index];
  return messages.decisions.unprovenText(
    step,
    assertion ? assertionText(assertion) : String(index + 1),
  );
}

/** What a run would send: the address, the requests and what nothing proves. */
export function PlanDetails({ plan, view }: { plan: RunPlan; view?: ScenarioView }) {
  return (
    <>
      <section aria-label={m.target}>
        <h3 className="heading">{m.target}</h3>
        <p className="break-all font-mono text-sm">
          {plan.environment} · {plan.base_url}
        </p>
      </section>
      <section aria-label={m.requests}>
        <h3 className="heading">{m.requests}</h3>
        <ol className="font-mono text-sm">
          {plan.requests?.map((request, i) => (
            // biome-ignore lint/suspicious/noArrayIndexKey: the same request may be sent twice.
            <li key={i} className="break-all">
              {request.method} {request.url}
              {request.body && <span className="block text-muted">{request.body}</span>}
            </li>
          ))}
        </ol>
      </section>
      <section aria-label={m.unproven}>
        <h3 className="heading">{m.unproven}</h3>
        {plan.unproven?.length ? (
          <ul>
            {plan.unproven.map((a) => (
              <li key={`${a.step_id}-${a.index}`} className="flex justify-between gap-2">
                <span className="wrap-anywhere">{unprovenText(view, a.step_id, a.index)}</span>
                <EvidenceLabel label={a.label} />
              </li>
            ))}
          </ul>
        ) : (
          <p className="text-muted">{m.allProven}</p>
        )}
      </section>
      {plan.note && <p className="text-warning">{plan.note}</p>}
    </>
  );
}

interface Props {
  client: ApiClient;
  projectId: string;
  scenarioId: string;
  environment?: string;
  busy: boolean;
  onStart: (plan: RunPlan) => void;
  onClose: () => void;
  openSettings: () => void;
}

/** Chooses the environment and confirms, before anything is sent (RN-7). */
export function RunDialog(props: Props) {
  const { client, projectId, scenarioId } = props;
  const settings = useResource(projectId, () => client.getSettings(projectId));
  const names = settings.data?.environments?.map((e) => e.name) ?? [];
  const [chosen, setChosen] = useState(props.environment);
  const environment = chosen && names.includes(chosen) ? chosen : names[0];
  const key = `${scenarioId}\n${environment ?? ""}`;
  const plan = useResource(key, async () =>
    environment ? await client.planRun(projectId, scenarioId, environment) : undefined,
  );
  const view = useResource(scenarioId, () => client.getScenario(projectId, scenarioId, false));

  return (
    <Dialog title={m.title} onClose={props.onClose}>
      {settings.loading && <Loading />}
      {settings.data && names.length === 0 && (
        <>
          <p>{m.none}</p>
          <button type="button" className="btn self-start" onClick={props.openSettings}>
            {m.openSettings}
          </button>
        </>
      )}
      {environment && (
        <Field label={m.environment}>
          <Select value={environment} onChange={(e) => setChosen(e.target.value)}>
            {names.map((name) => (
              <option key={name} value={name}>
                {name}
              </option>
            ))}
          </Select>
        </Field>
      )}
      {plan.error && <ErrorState error={plan.error} retry={plan.reload} inline />}
      {plan.data && (
        <>
          <PlanDetails plan={plan.data} view={view.data} />
          <button
            type="button"
            className="btn btn-primary self-start"
            disabled={props.busy}
            onClick={() => plan.data && props.onStart(plan.data)}
          >
            <Play aria-hidden="true" size={13} />
            {m.start}
          </button>
        </>
      )}
    </Dialog>
  );
}
