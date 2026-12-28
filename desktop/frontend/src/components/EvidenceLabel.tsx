import {
  BookOpen,
  Bot,
  CircleHelp,
  FileCheck,
  Gauge,
  type LucideIcon,
  Waypoints,
} from "lucide-react";
import type { Label } from "../api/types";

/** The one icon and colour of each label, used everywhere (DK-5). */
const looks: Record<Label, { icon: LucideIcon; colour: string }> = {
  Declared: { icon: FileCheck, colour: "text-declared" },
  Derived: { icon: Waypoints, colour: "text-derived" },
  "Framework rule": { icon: BookOpen, colour: "text-framework-rule" },
  "Traced by agent": { icon: Bot, colour: "text-agent-traced" },
  "Needs review": { icon: CircleHelp, colour: "text-needs-review" },
  "User limit": { icon: Gauge, colour: "text-user-limit" },
};

/** How much a fact or assertion can be trusted: always icon and text. */
export function EvidenceLabel({ label }: { label: Label }) {
  const { icon: Icon, colour } = looks[label];
  return (
    <span
      className={`inline-flex items-center gap-1 whitespace-nowrap text-sm font-medium ${colour}`}
    >
      <Icon aria-hidden="true" size={13} />
      {label}
    </span>
  );
}
