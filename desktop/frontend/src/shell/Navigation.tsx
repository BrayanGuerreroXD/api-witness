import {
  Braces,
  History,
  LayoutDashboard,
  ListChecks,
  type LucideIcon,
  Settings,
} from "lucide-react";
import { messages } from "../messages";

export type Section = keyof typeof messages.sections;

const sections: { id: Section; icon: LucideIcon }[] = [
  { id: "overview", icon: LayoutDashboard },
  { id: "api", icon: Braces },
  { id: "scenarios", icon: ListChecks },
  { id: "runs", icon: History },
  { id: "settings", icon: Settings },
];

export function Navigation({
  current,
  onSelect,
}: {
  current: Section;
  onSelect: (s: Section) => void;
}) {
  return (
    <nav
      aria-label={messages.navigation}
      className="w-36 shrink-0 border-line border-r bg-sunken p-1.5 @max-3xl:w-full @max-3xl:border-r-0 @max-3xl:border-b"
    >
      <ul className="flex flex-col gap-0.5 @max-3xl:flex-row @max-3xl:flex-wrap">
        {sections.map(({ id, icon: Icon }) => (
          <li key={id}>
            <button
              type="button"
              aria-current={id === current ? "page" : undefined}
              onClick={() => onSelect(id)}
              className="flex w-full items-center gap-2 rounded px-2 py-1 hover:bg-hover aria-[current=page]:bg-selected aria-[current=page]:font-semibold aria-[current=page]:text-accent"
            >
              <Icon aria-hidden="true" size={15} />
              {messages.sections[id]}
            </button>
          </li>
        ))}
      </ul>
    </nav>
  );
}
