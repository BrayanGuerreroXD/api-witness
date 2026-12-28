import { CircleCheck, CircleX, Clock, type LucideIcon, Split } from "lucide-react";
import type { FactView } from "../api/types";
import { messages } from "../messages";
import { formatTime } from "./format";

function Mark({ icon: Icon, colour, text }: { icon: LucideIcon; colour: string; text: string }) {
  return (
    <span
      className={`inline-flex items-center gap-1 rounded border border-line bg-surface px-1 text-xs ${colour}`}
    >
      <Icon aria-hidden="true" size={11} />
      {text}
    </span>
  );
}

/** Observation, freshness and conflict, shown beside the label (DK-6). */
export function Marks({ fact }: { fact: Pick<FactView, "observation" | "stale" | "conflicts"> }) {
  const { observation, stale, conflicts } = fact;
  if (!observation && !stale && !conflicts?.length) return null;
  const confirmed = observation?.result === "confirmed";
  const describe = confirmed
    ? messages.labels.observedConfirmed
    : messages.labels.observedContradicted;
  return (
    <span className="inline-flex flex-wrap items-center gap-1">
      {observation && (
        <Mark
          icon={confirmed ? CircleCheck : CircleX}
          colour={confirmed ? "text-passed" : "text-failed"}
          text={describe(observation.environment, formatTime(observation.at))}
        />
      )}
      {stale && <Mark icon={Clock} colour="text-warning" text={messages.labels.stale} />}
      {conflicts?.length ? (
        <Mark icon={Split} colour="text-failed" text={messages.labels.conflict(conflicts.length)} />
      ) : null}
    </span>
  );
}
