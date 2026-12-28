import { useCallback, useEffect, useRef, useState } from "react";
import type { ApiClient } from "./api/client";
import { toApiError } from "./api/errors";
import type { ProjectView } from "./api/types";
import { AnalysisBar } from "./components/AnalysisBar";
import type { Workspace } from "./fixtures";
import { messages } from "./messages";
import { ApiScreen } from "./screens/ApiScreen";
import { ApprovalsPanel } from "./screens/ApprovalsPanel";
import { OverviewScreen } from "./screens/OverviewScreen";
import { ProjectPicker } from "./screens/ProjectPicker";
import { Navigation, type Section } from "./shell/Navigation";
import { LaterSections } from "./shell/Sections";
import { TopBar } from "./shell/TopBar";
import { recentIds, remember } from "./state/recent";
import { useAnalysis } from "./state/useAnalysis";
import { useResource } from "./state/useResource";
import { useRevision } from "./state/useRevision";

interface Props {
  client: ApiClient;
  /** Prototype data of the screens not served yet; only with the fake. */
  workspace?: Workspace;
}

/** The window shell: top bar, navigation, main area and status bar. */
export function App({ client, workspace }: Props) {
  const [section, setSection] = useState<Section>("overview");
  const [projectId, setProjectId] = useState<string>();
  const [approving, setApproving] = useState(false);
  const [decided, setDecided] = useState<string[]>([]);
  const [notice, setNotice] = useState("");
  const status = useVersionStatus(client);
  const act = (action: string) => setNotice(messages.prototypeAction(action));
  const pending = workspace?.approvals.filter((a) => !decided.includes(a.id)) ?? [];

  const { revision, bump } = useRevision(client, projectId);
  const loaded = useResource<ProjectView | undefined>(
    projectId ?? "",
    async () => (projectId ? await client.getProject(projectId) : undefined),
    revision,
  );
  const project = loaded.data;

  const open = useCallback((id: string) => {
    remember(id);
    setProjectId(id);
    setSection("overview");
    setNotice("");
  }, []);
  const analysis = useAnalysis(
    client,
    useCallback(
      (view: ProjectView) => {
        open(view.id);
        bump();
      },
      [open, bump],
    ),
  );
  useReopenLast(client, open);

  const openSource = (path: string, line: number) => {
    if (!projectId) return;
    client.openInEditor(projectId, path, line).then(
      () => setNotice(messages.editorOpened(messages.evidence.lines(path, line, line))),
      (failure) => {
        const { message, hint } = toApiError(failure);
        setNotice(hint ? `${message}. ${messages.states.hint(hint)}` : message);
      },
    );
  };

  return (
    <div className="relative flex h-screen flex-col overflow-hidden bg-surface text-ink">
      <TopBar
        project={project}
        pending={pending.length}
        busy={Boolean(analysis.running)}
        onSwitch={() => setProjectId(undefined)}
        onAnalyze={() => project && analysis.start(project.root)}
        onApprovals={() => setApproving(true)}
      />
      <AnalysisBar analysis={analysis} />
      <div className="flex min-h-0 flex-1">
        <Navigation current={section} onSelect={setSection} />
        <main aria-label={messages.sections[section]} className="min-w-0 flex-1 overflow-hidden">
          {!projectId ? (
            <ProjectPicker
              client={client}
              busy={Boolean(analysis.running)}
              onOpen={(p) => open(p.id)}
              onAnalyze={analysis.start}
            />
          ) : section === "overview" ? (
            <OverviewScreen
              project={loaded}
              onAnalyze={analysis.start}
              openApi={() => setSection("api")}
            />
          ) : section === "api" ? (
            <ApiScreen
              key={projectId}
              client={client}
              projectId={projectId}
              revision={revision}
              onOpenSource={openSource}
              onInvestigate={(gap) => {
                const name = `${messages.detail.investigate} ${gap.symbol ?? gap.id}`;
                if (workspace) act(name);
                else setNotice(`${name}: ${messages.later.title}`);
              }}
              openOverview={() => setSection("overview")}
            />
          ) : (
            <LaterSections section={section} workspace={workspace} act={act} go={setSection} />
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
          later={!workspace}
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

/** Opens the project of the last session, if the core still knows it. */
function useReopenLast(client: ApiClient, open: (id: string) => void): void {
  const done = useRef(false);
  useEffect(() => {
    if (done.current) return;
    done.current = true;
    const [last] = recentIds();
    if (!last) return;
    client.listProjects().then(
      (projects) => projects.some((p) => p.id === last) && open(last),
      () => {}, // the picker reports what is wrong
    );
  }, [client, open]);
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
