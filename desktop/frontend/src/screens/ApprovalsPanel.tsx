import { useState } from "react";
import type { ApiClient } from "../api/client";
import type { ApprovalView } from "../api/types";
import { Dialog } from "../components/Dialog";
import { Field, TextInput } from "../components/Field";
import { formatTime } from "../components/format";
import { messages } from "../messages";
import { useResource } from "../state/useResource";
import { PlanDetails } from "./RunDialog";

const m = messages.approval;
const d = messages.decisions;

interface Props {
  client: ApiClient;
  projectId: string;
  approvals: ApprovalView[];
  /** The time now, so that expiry is shown as it passes. */
  now: number;
  busy: boolean;
  onApprove: (approval: ApprovalView, code: string) => void;
  onReject: (approval: ApprovalView) => void;
  onClose: () => void;
}

function Request({ approval, ...props }: { approval: ApprovalView } & Props) {
  const [code, setCode] = useState("");
  const { plan } = approval;
  const view = useResource(plan.scenario_id, () =>
    props.client.getScenario(props.projectId, plan.scenario_id, false),
  );
  const left = Date.parse(approval.expires_at) - props.now;
  const changed = view.data !== undefined && view.data.hash !== plan.scenario_hash;
  const blocked = left <= 0 || changed;
  return (
    <article aria-label={plan.scenario_name} className="flex flex-col gap-2">
      <h3 className="font-semibold text-lg">{plan.scenario_name}</h3>
      <p className="text-muted text-sm">
        {m.requestedBy(approval.requested_by)} · {m.expires(formatTime(approval.expires_at))}
      </p>
      <p className="text-muted text-sm">
        {left > 0 ? d.remaining(Math.ceil(left / 60000)) : d.expiredNow}
      </p>
      {changed && <p className="text-warning">{d.changed}</p>}
      <PlanDetails plan={plan} view={view.data} />
      <Field label={m.code(approval.code)}>
        <TextInput value={code} onChange={(e) => setCode(e.target.value.toUpperCase())} />
      </Field>
      <div className="flex gap-2">
        <button
          type="button"
          className="btn btn-primary"
          disabled={blocked || props.busy || code !== approval.code}
          onClick={() => props.onApprove(approval, code)}
        >
          {m.approve}
        </button>
        <button type="button" className="btn" onClick={() => props.onReject(approval)}>
          {m.reject}
        </button>
      </div>
    </article>
  );
}

/** Run requests waiting for a person, over any screen. */
export function ApprovalsPanel(props: Props) {
  return (
    <Dialog title={m.title} onClose={props.onClose} side>
      {props.approvals.length === 0 && <p className="text-muted">{m.none}</p>}
      {props.approvals.map((approval) => (
        <Request key={approval.id} {...props} approval={approval} />
      ))}
    </Dialog>
  );
}
