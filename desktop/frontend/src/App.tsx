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
import { EmptyState } from "./components/EmptyState";
import type { Workspace } from "./fixtures";
import { messages } from "./messages";
import { ApiScreen } from "./screens/ApiScreen";
import { ApprovalsPanel } from "./screens/ApprovalsPanel";
import { RunsScreen } from "./screens/RunsScreen";
import { ScenariosScreen } from "./screens/ScenariosScreen";

type Section = keyof typeof messages.sections;

const sections: { id: Section; icon: LucideIcon }[] = [
  { id: "overview", icon: LayoutDashboard },
  { id: "api", icon: Braces },
  { id: "scenarios", icon: ListChecks },
  { id: "runs", icon: History },
  { id: "settings", icon: Settings },
];

interface Props {
  client: ApiClient;
  /** The data to show; without it there is no project. */
  workspace?: Workspace;
}

/** The window shell: top bar, navigation, main area and status bar. */
export function App({ client, workspace }: Props) {
  const [section, setSection] = useState<Section>("overview");
  const [approving, setApproving] = useState(false);
  const [decided, setDecided] = useState<string[]>([]);
  const [notice, setNotice] = useState("");
  const status = useVersionStatus(client);
  const act = (action: string) => setNotice(messages.prototypeAction(action));
  const pending = workspace?.approvals.filter((a) => !decided.includes(a.id)) ?? [];
  const project = workspace?.project;
  const framework = project?.frameworks?.map((f) => `${f.name} ${f.version ?? ""}`).join(", ");

  return (
    <div className="flex h-screen flex-col bg-surface text-ink">
      <header className="flex items-center gap-3 border-line border-b bg-raised px-3 py-1.5">
        <span className="font-semibold">{messages.appName}</span>
        {project ? (
          <>
            <span className="border-line border-l pl-3 font-mono">{project.name}</span>
            <span className="truncate text-muted">
              {messages.projectSummary(framework ?? "", project.operations, project.gaps)}
            </span>
          </>
        ) : (
          <span className="text-muted">{messages.noProject}</span>
        )}
        {/* Disabled until there is a project to act on. */}
        <button
          type="button"
          disabled={!project}
          className="btn ml-auto"
          onClick={() => act(messages.analyze)}
        >
          {messages.analyze}
        </button>
        <button
          type="button"
          disabled={!project}
          className="btn"
          onClick={() => setApproving(true)}
        >
          {messages.approvals}
          {pending.length > 0 && (
            <span className="rounded-full bg-accent px-1.5 font-semibold text-on-accent text-xs">
              {pending.length}
            </span>
          )}
        </button>
      </header>
      <div className="flex min-h-0 flex-1">
        <nav
          aria-label={messages.navigation}
          className="w-36 shrink-0 border-line border-r bg-sunken p-1.5"
        >
          <ul className="flex flex-col gap-0.5">
            {sections.map(({ id, icon: Icon }) => (
              <li key={id}>
                <button
                  type="button"
                  aria-current={id === section ? "page" : undefined}
                  onClick={() => setSection(id)}
                  className="flex w-full items-center gap-2 rounded px-2 py-1 hover:bg-hover aria-[current=page]:bg-selected aria-[current=page]:font-semibold aria-[current=page]:text-accent"
                >
                  <Icon aria-hidden="true" size={15} />
                  {messages.sections[id]}
                </button>
              </li>
            ))}
          </ul>
        </nav>
        <main aria-label={messages.sections[section]} className="min-w-0 flex-1 overflow-hidden">
          {workspace && section === "api" && <ApiScreen workspace={workspace} act={act} />}
          {workspace && section === "scenarios" && (
            <ScenariosScreen workspace={workspace} act={act} openApi={() => setSection("api")} />
          )}
          {workspace && section === "runs" && (
            <RunsScreen
              workspace={workspace}
              act={act}
              openScenarios={() => setSection("scenarios")}
            />
          )}
          {section === "overview" && (
            <EmptyState
              icon={LayoutDashboard}
              title={messages.empty.overviewTitle}
              text={messages.empty.overviewText}
              action={{ label: messages.empty.overviewAction, run: () => setSection("api") }}
            />
          )}
          {section === "settings" && (
            <EmptyState
              icon={Settings}
              title={messages.empty.settingsTitle}
              text={messages.empty.settingsText}
              action={{ label: messages.empty.settingsAction, run: () => setSection("scenarios") }}
            />
          )}
        </main>
      </div>
      <footer className="flex gap-3 border-line border-t bg-raised px-3 py-0.5 text-muted text-xs">
        <span role="status">{status}</span>
        {workspace && <span>{messages.prototypeData}</span>}
        <span aria-live="polite" className="ml-auto truncate">
          {notice}
        </span>
      </footer>
      {approving && (
        <ApprovalsPanel
          approvals={pending}
          onDecide={(id, state) => {
            setDecided((ids) => [...ids, id]);
            act(state === "finished" ? messages.approval.approve : messages.approval.reject);
          }}
          onClose={() => setApproving(false)}
        />
      )}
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
