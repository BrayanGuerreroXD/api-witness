import {
  Ban,
  CircleCheck,
  CircleDashed,
  CircleMinus,
  CircleX,
  Clock,
  FilePen,
  LoaderCircle,
  type LucideIcon,
  ShieldAlert,
  TriangleAlert,
} from "lucide-react";
import type { RunState, StepState } from "../api/types-scenarios";
import { messages } from "../messages";

export type Status = StepState | RunState | "draft" | "approved" | "needs_approval" | "pending";

type Look = [LucideIcon, string, string];

const { stepStates, runStates } = messages.runs;

const looks: Record<Status, Look> = {
  passed: [CircleCheck, "text-passed", stepStates.passed],
  assertion_failed: [CircleX, "text-failed", stepStates.assertion_failed],
  failed: [CircleX, "text-failed", runStates.failed],
  unreachable: [TriangleAlert, "text-failed", stepStates.unreachable],
  timeout: [Clock, "text-failed", stepStates.timeout],
  invalid_response: [TriangleAlert, "text-failed", stepStates.invalid_response],
  runner_error: [TriangleAlert, "text-failed", stepStates.runner_error],
  blocked: [ShieldAlert, "text-warning", stepStates.blocked],
  skipped: [CircleMinus, "text-neutral", stepStates.skipped],
  cancelled: [Ban, "text-neutral", stepStates.cancelled],
  running: [LoaderCircle, "text-running", runStates.running],
  draft: [FilePen, "text-warning", messages.scenarios.draft],
  approved: [CircleCheck, "text-passed", messages.scenarios.approved],
  needs_approval: [ShieldAlert, "text-warning", messages.scenarios.needsApproval],
  pending: [CircleDashed, "text-warning", messages.approval.states.pending],
};

/** The state of a run, step, scenario or request: icon and text. */
export function StatusBadge({ status }: { status: Status }) {
  const [Icon, colour, text] = looks[status];
  return (
    <span
      className={`inline-flex items-center gap-1 whitespace-nowrap text-sm font-medium ${colour}`}
    >
      <Icon aria-hidden="true" size={13} />
      {text}
    </span>
  );
}
