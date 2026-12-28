import { useCallback, useEffect, useRef, useState } from "react";
import type { ApiClient } from "./api/client";
import { toApiError } from "./api/errors";
import type { GapView, ProjectView, RunPlan } from "./api/types";
import { AnalysisBar } from "./components/AnalysisBar";
import { Dialog } from "./components/Dialog";
import { InvestigationBar } from "./components/InvestigationBar";
import { RunBar } from "./components/RunBar";
import { messages } from "./messages";
import { ApiScreen } from "./screens/ApiScreen";
import { ApprovalsPanel } from "./screens/ApprovalsPanel";
import { InvestigateDialog } from "./screens/InvestigateDialog";
import { InvestigationResult } from "./screens/InvestigationResult";
import { OverviewScreen } from "./screens/OverviewScreen";
import { ProjectPicker } from "./screens/ProjectPicker";
import { RunDialog } from "./screens/RunDialog";
import { RunsScreen } from "./screens/RunsScreen";
import { ScenariosScreen } from "./screens/scenarios/ScenariosScreen";
import { SettingsScreen } from "./screens/settings/SettingsScreen";
import { TraceDialog } from "./screens/TraceDialog";
import { Navigation, type Section } from "./shell/Navigation";
import { TopBar } from "./shell/TopBar";
import { recentIds, remember } from "./state/recent";
import { useAnalysis } from "./state/useAnalysis";
import { useApprovals } from "./state/useApprovals";
import { useGuard } from "./state/useGuard";
import { useInvestigation } from "./state/useInvestigation";
import { useResource } from "./state/useResource";
import { useRevision } from "./state/useRevision";
import { useRunner } from "./state/useRunner";
import { useTheme } from "./state/useTheme";

interface Props {
  client: ApiClient;
  /** True with the in-memory fake, whose data is made up. */
  demo?: boolean;
}

/** The window shell: top bar, navigation, main area and status bar. */
export function App({ client, demo }: Props) {
  const [section, setSection] = useState<Section>("overview");
  const [projectId, setProjectId] = useState<string>();
  const [approving, setApproving] = useState(false);
  const [asked, setAsked] = useState<{ scenarioId: string; environment?: string }>();
  const [ran, setRan] = useState<string>();
  const [notice, setNotice] = useState("");
  const status = useVersionStatus(client);
  const guard = useGuard(client);

  const { revision, bump } = useRevision(client, projectId);
  const loaded = useResource<ProjectView | undefined>(
    projectId ?? "",
    async () => (projectId ? await client.getProject(projectId) : undefined),
    revision,
  );
  const project = loaded.data;
  useTheme(client, projectId, revision);
  const approvals = useApprovals(client, projectId, revision);
  const runner = useRunner(client);
  const investigation = useInvestigation(client, bump);
  const [gap, setGap] = useState<GapView>();
  const [trace, setTrace] = useState<string>();
  useEffect(() => {
    guard.setBusy(Boolean(investigation.running));
  }, [investigation.running, guard.setBusy]);
  const viewTrace = (id: string) => {
    setGap(undefined);
    investigation.dismiss();
    setTrace(id);
  };

  const go = useCallback((next: Section) => guard.request(() => setSection(next)), [guard.request]);
  const open = useCallback((id: string) => {
    remember(id);
    setProjectId(id);
    setSection("overview");
    setNotice("");
    setRan(undefined);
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

  /** Runs, then shows what happened. */
  const follow = async (id: string, work: Parameters<typeof runner.start>[1]) => {
    const runId = await runner.start(id, work);
    bump();
    if (!runId) return;
    setRan(runId);
    setApproving(false);
    go("runs");
  };
  const startRun = (plan: RunPlan) => {
    if (!projectId) return;
    setAsked(undefined);
    follow(projectId, (onProgress) =>
      client.run(projectId, plan.scenario_id, plan.environment, plan.scenario_hash, onProgress),
    );
  };

  // Narrow in rem, as with large text, the columns are stacked (DK-15).
  return (
    <div className="@container relative flex h-screen flex-col overflow-hidden bg-surface text-ink">
      <TopBar
        project={project}
        pending={approvals.pending.length}
        busy={Boolean(analysis.running)}
        onSwitch={() => guard.request(() => setProjectId(undefined))}
        onAnalyze={() => project && analysis.start(project.root)}
        onApprovals={() => setApproving(true)}
      />
      <AnalysisBar analysis={analysis} />
      <RunBar runner={runner} />
      <InvestigationBar investigation={investigation} />
      <div className="flex min-h-0 flex-1 @max-3xl:flex-col">
        <Navigation current={section} onSelect={go} />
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
              onInvestigate={setGap}
              openOverview={() => setSection("overview")}
            />
          ) : section === "scenarios" ? (
            <ScenariosScreen
              key={projectId}
              client={client}
              projectId={projectId}
              revision={revision}
              guard={guard}
              onOpenSource={openSource}
              onRun={(scenarioId) => setAsked({ scenarioId })}
            />
          ) : section === "runs" ? (
            <RunsScreen
              key={`${projectId}-${ran ?? ""}`}
              client={client}
              projectId={projectId}
              revision={revision}
              focus={ran}
              onOpenSource={openSource}
              onRunAgain={(scenarioId, environment) => setAsked({ scenarioId, environment })}
              openScenarios={() => setSection("scenarios")}
            />
          ) : (
            <SettingsScreen
              key={projectId}
              client={client}
              projectId={projectId}
              revision={revision}
              onChanged={bump}
            />
          )}
        </main>
      </div>
      <footer className="flex gap-3 border-line border-t bg-raised px-3 py-0.5 text-muted text-xs">
        <span role="status">{status}</span>
        {demo && <span>{messages.demoData}</span>}
        <span aria-live="polite" className="ml-auto truncate">
          {notice}
        </span>
      </footer>
      {approving && projectId && (
        <ApprovalsPanel
          client={client}
          projectId={projectId}
          approvals={approvals.pending}
          now={approvals.now}
          busy={Boolean(runner.running)}
          onApprove={(approval, code) =>
            follow(projectId, (onProgress) =>
              client.approveRun(projectId, approval.id, code, onProgress),
            )
          }
          onReject={(approval) =>
            client.rejectRun(projectId, approval.id).then(bump, (failure) => {
              setNotice(toApiError(failure).message);
              bump();
            })
          }
          onClose={() => setApproving(false)}
        />
      )}
      {asked && projectId && (
        <RunDialog
          client={client}
          projectId={projectId}
          scenarioId={asked.scenarioId}
          environment={asked.environment}
          busy={Boolean(runner.running)}
          onStart={startRun}
          onClose={() => setAsked(undefined)}
          openSettings={() => {
            setAsked(undefined);
            go("settings");
          }}
        />
      )}
      {gap && projectId && (
        <InvestigateDialog
          client={client}
          projectId={projectId}
          gap={gap}
          busy={Boolean(investigation.running)}
          onStart={(agent) => {
            setGap(undefined);
            investigation.start(projectId, gap, agent);
          }}
          onViewTrace={viewTrace}
          onClose={() => setGap(undefined)}
        />
      )}
      <InvestigationResult investigation={investigation} onViewTrace={viewTrace} />
      {trace && projectId && (
        <TraceDialog
          client={client}
          projectId={projectId}
          traceId={trace}
          onOpenSource={openSource}
          onClose={() => setTrace(undefined)}
        />
      )}
      {guard.asking && (
        <Dialog
          title={guard.asking.unsaved ? messages.guard.title : messages.guard.investigatingTitle}
          onClose={guard.asking.stay}
        >
          <p>{guard.asking.unsaved ? messages.guard.text : messages.guard.investigating}</p>
          <div className="flex gap-2">
            <button type="button" className="btn" onClick={guard.asking.discard}>
              {guard.asking.unsaved ? messages.guard.discard : messages.guard.stopAndClose}
            </button>
            <button type="button" className="btn btn-primary" onClick={guard.asking.stay}>
              {guard.asking.unsaved ? messages.guard.stay : messages.guard.keepRunning}
            </button>
          </div>
        </Dialog>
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
