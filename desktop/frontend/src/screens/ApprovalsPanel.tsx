import { X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import type { ApprovalView } from "../api/types-scenarios";
import { EvidenceLabel } from "../components/EvidenceLabel";
import { formatTime } from "../components/format";
import { messages } from "../messages";

const m = messages.approval;

interface Props {
  approvals: ApprovalView[];
  onDecide: (id: string, state: "finished" | "rejected") => void;
  onClose: () => void;
  /** True when the core does not serve approvals yet. */
  later?: boolean;
}

function Request({ approval, onDecide }: { approval: ApprovalView } & Pick<Props, "onDecide">) {
  const [code, setCode] = useState("");
  const { plan } = approval;
  return (
    <article aria-label={plan.scenario_name} className="flex flex-col gap-2">
      <h3 className="font-semibold text-lg">{plan.scenario_name}</h3>
      <p className="text-muted text-sm">
        {m.requestedBy(approval.requested_by)} · {m.expires(formatTime(approval.expires_at))}
      </p>
      <div>
        <h4 className="heading">{m.target}</h4>
        <p className="font-mono text-sm">
          {plan.environment} · {plan.base_url}
        </p>
      </div>
      <div>
        <h4 className="heading">{m.requests}</h4>
        <ol className="font-mono text-sm">
          {plan.requests.map((request, i) => (
            // biome-ignore lint/suspicious/noArrayIndexKey: the same request may be sent twice.
            <li key={i} className="break-all">
              {request.method} {request.url}
            </li>
          ))}
        </ol>
      </div>
      {plan.unproven?.length ? (
        <div>
          <h4 className="heading">{m.unproven}</h4>
          <ul>
            {plan.unproven.map((a) => (
              <li key={`${a.step_id}-${a.index}`} className="flex justify-between gap-2">
                <span>{m.unprovenItem(a.step_id, a.index + 1)}</span>
                <EvidenceLabel label={a.label} />
              </li>
            ))}
          </ul>
        </div>
      ) : null}
      <label className="flex flex-col gap-1 pt-2">
        {m.code(approval.code)}
        <input
          value={code}
          onChange={(event) => setCode(event.target.value.toUpperCase())}
          autoComplete="off"
          className="rounded border border-control bg-surface px-2 py-1 font-mono"
        />
      </label>
      <div className="flex gap-2">
        <button
          type="button"
          className="btn btn-primary"
          disabled={code !== approval.code}
          onClick={() => onDecide(approval.id, "finished")}
        >
          {m.approve}
        </button>
        <button type="button" className="btn" onClick={() => onDecide(approval.id, "rejected")}>
          {m.reject}
        </button>
      </div>
    </article>
  );
}

/** Run requests waiting for a person, over any screen. */
export function ApprovalsPanel({ approvals, onDecide, onClose, later }: Props) {
  const dialog = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const element = dialog.current;
    if (!element || element.open) return;
    // showModal traps focus and handles Escape; jsdom does not have it.
    if (element.showModal) element.showModal();
    else element.setAttribute("open", "");
  }, []);

  return (
    <dialog
      ref={dialog}
      aria-label={m.title}
      onClose={onClose}
      className="m-0 ml-auto flex h-full max-h-full w-96 flex-col border-control border-l bg-surface text-ink backdrop:bg-black/40"
    >
      <header className="flex items-center justify-between border-line border-b bg-raised px-3 py-2">
        <h2 className="font-semibold">{m.title}</h2>
        <button type="button" className="btn" onClick={onClose}>
          <X aria-hidden="true" size={13} />
          {m.close}
        </button>
      </header>
      <div className="flex flex-col gap-4 overflow-auto p-3">
        {approvals.length === 0 && (
          <p className="text-muted">
            {later ? `${messages.later.title}. ${messages.later.approvals}` : m.none}
          </p>
        )}
        {approvals.map((approval) => (
          <Request key={approval.id} approval={approval} onDecide={onDecide} />
        ))}
      </div>
    </dialog>
  );
}
