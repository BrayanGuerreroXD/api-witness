import {
  Braces,
  History,
  LayoutDashboard,
  ListChecks,
  type LucideIcon,
  Settings,
} from "lucide-react";
import { useEffect, useState } from "react";
import type { ApiClient } from "./api/client";
import { messages } from "./messages";

type Section = keyof typeof messages.sections;

const sections: { id: Section; icon: LucideIcon }[] = [
  { id: "overview", icon: LayoutDashboard },
  { id: "api", icon: Braces },
  { id: "scenarios", icon: ListChecks },
  { id: "runs", icon: History },
  { id: "settings", icon: Settings },
];

const border = "border-neutral-200 dark:border-neutral-800";
const focus = "focus-visible:outline-2 focus-visible:outline-sky-600";
const action = `rounded border ${border} px-3 py-1 disabled:text-neutral-500 ${focus}`;

/** The window shell: top bar, navigation, main area and status bar. */
export function App({ client }: { client: ApiClient }) {
  const [section, setSection] = useState<Section>("overview");
  const status = useVersionStatus(client);

  return (
    <div className="flex h-screen flex-col bg-white text-sm text-neutral-900 dark:bg-neutral-950 dark:text-neutral-100">
      <header className={`flex items-center gap-3 border-b ${border} px-3 py-2`}>
        <span className="font-semibold">{messages.appName}</span>
        <span className="text-neutral-600 dark:text-neutral-400">{messages.noProject}</span>
        {/* Disabled until there is a project to act on. */}
        <button type="button" disabled className={`ml-auto ${action}`}>
          {messages.analyze}
        </button>
        <button type="button" disabled className={action}>
          {messages.approvals}
        </button>
      </header>
      <div className="flex min-h-0 flex-1">
        <nav aria-label={messages.navigation} className={`w-44 border-r ${border} p-2`}>
          <ul>
            {sections.map(({ id, icon: Icon }) => (
              <li key={id}>
                <button
                  type="button"
                  aria-current={id === section ? "page" : undefined}
                  onClick={() => setSection(id)}
                  className={`flex w-full items-center gap-2 rounded px-2 py-1.5 aria-[current=page]:bg-neutral-200 aria-[current=page]:font-semibold dark:aria-[current=page]:bg-neutral-800 ${focus}`}
                >
                  <Icon aria-hidden="true" size={16} />
                  {messages.sections[id]}
                </button>
              </li>
            ))}
          </ul>
        </nav>
        <main aria-label={messages.sections[section]} className="flex-1 overflow-auto" />
      </div>
      <footer
        role="status"
        className={`border-t ${border} px-3 py-1 text-neutral-600 text-xs dark:text-neutral-400`}
      >
        {status}
      </footer>
    </div>
  );
}

/** Asks the core for its build and returns the text for the status bar. */
function useVersionStatus(client: ApiClient): string {
  const [status, setStatus] = useState(messages.versionLoading);

  useEffect(() => {
    let current = true;
    client.info().then(
      (info) => current && setStatus(messages.version(info.version)),
      () => current && setStatus(messages.versionUnavailable),
    );
    return () => {
      current = false;
    };
  }, [client]);

  return status;
}
