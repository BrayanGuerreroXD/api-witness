import type { SystemInfo } from "@backend/desktop/services/models";
import type { ContractClient } from "./contract";
import type {
  AgentConfigView,
  AgentStatus,
  ApprovalView,
  ChangeSet,
  ConsentView,
  EnvironmentView,
  ExportResult,
  GapView,
  InvestigationView,
  OperationSummary,
  OperationView,
  Progress,
  ProjectSummary,
  ProjectView,
  RunPlan,
  RunSummary,
  RunView,
  ScenarioContent,
  ScenarioFolder,
  ScenarioSummary,
  ScenarioView,
  SettingsPatch,
  SettingsView,
  SourceRef,
  SourceView,
  TraceView,
  ValidationReport,
} from "./types";

export type { SystemInfo };

/** Lines shown around a cited range. */
export const sourceContext = 3;

export interface AnalyzeOptions {
  onProgress: (progress: Progress) => void;
  /** Aborting it cancels the analysis. */
  signal: AbortSignal;
}

export interface KnowledgeClient {
  chooseFolder(): Promise<string>;
  listProjects(): Promise<ProjectSummary[]>;
  getProject(projectId: string): Promise<ProjectView>;
  analyze(path: string, options: AnalyzeOptions): Promise<ProjectView>;
  listOperations(projectId: string): Promise<OperationSummary[]>;
  getOperation(projectId: string, operation: string): Promise<OperationView>;
  listGaps(projectId: string): Promise<GapView[]>;
  /** The cited lines with some context around them. */
  getSource(projectId: string, ref: SourceRef): Promise<SourceView>;
  openInEditor(projectId: string, path: string, line: number): Promise<void>;
  /** What any process changed in the project after `sinceId`. */
  changes(projectId: string, sinceId: number): Promise<ChangeSet>;
}

export interface ScenarioClient {
  listScenarios(projectId: string): Promise<ScenarioSummary[]>;
  getScenario(projectId: string, scenarioId: string, draft: boolean): Promise<ScenarioView>;
  newScenario(projectId: string, name: string, operations: string[]): Promise<ScenarioView>;
  validateScenario(projectId: string, content: ScenarioContent): Promise<ValidationReport>;
  /** `expectedHash` is empty for a new file. */
  saveScenario(
    projectId: string,
    content: ScenarioContent,
    expectedHash: string,
    allowCommentLoss: boolean,
  ): Promise<ScenarioView>;
  approveDraft(projectId: string, scenarioId: string, hash: string): Promise<ScenarioView>;
  rejectDraft(projectId: string, scenarioId: string): Promise<void>;
  setScenarioFolder(projectId: string, dir: string, existing: string): Promise<ScenarioFolder>;
  exportPostman(
    projectId: string,
    scenarioId: string,
    environment: string,
    overwrite: boolean,
  ): Promise<ExportResult>;
}

export interface RunClient {
  planRun(projectId: string, scenarioId: string, environment: string): Promise<RunPlan>;
  /** The first progress event carries the run id that `cancelRun` takes. */
  run(
    projectId: string,
    scenarioId: string,
    environment: string,
    hash: string,
    onProgress: (progress: Progress) => void,
  ): Promise<RunView>;
  cancelRun(projectId: string, runId: string): Promise<void>;
  getRun(projectId: string, runId: string): Promise<RunView>;
  listRuns(projectId: string): Promise<RunSummary[]>;
  deleteHistory(projectId: string): Promise<void>;
  /** The requests of agents still waiting for a decision. */
  listApprovals(projectId: string): Promise<ApprovalView[]>;
  approveRun(
    projectId: string,
    approvalId: string,
    code: string,
    onProgress: (progress: Progress) => void,
  ): Promise<RunView>;
  rejectRun(projectId: string, approvalId: string): Promise<void>;
}

export interface SettingsClient {
  getSettings(projectId: string): Promise<SettingsView>;
  updateSettings(projectId: string, patch: SettingsPatch): Promise<SettingsView>;
  saveEnvironment(projectId: string, environment: EnvironmentView): Promise<EnvironmentView>;
  removeEnvironment(projectId: string, name: string): Promise<void>;
  /** Stores a secret; nothing reads it back. */
  setSecret(name: string, value: string): Promise<void>;
  listAgents(): Promise<AgentStatus[]>;
  /** What connects an agent to the project; with write it is added to its file. */
  agentConfig(projectId: string, agent: string, write?: boolean): Promise<AgentConfigView>;
}

export interface InvestigationClient {
  getConsent(projectId: string, agent: string): Promise<ConsentView>;
  acceptConsent(projectId: string, agent: string): Promise<ConsentView>;
  /**
   * Has an agent follow a gap. Aborting the signal stops the agent; the call
   * still ends only when the agent is gone.
   */
  investigate(
    projectId: string,
    gapId: string,
    agent: string,
    options: AnalyzeOptions,
  ): Promise<InvestigationView>;
  getTrace(projectId: string, traceId: string): Promise<TraceView>;
}

export interface WindowClient {
  info(): Promise<SystemInfo>;
  /** While true, closing the window asks first. */
  setDirty(dirty: boolean): void;
  quit(): void;
  /** Calls back when a close was held; returns the unsubscribe. */
  onCloseRequested(callback: () => void): () => void;
}

/** Everything the interface asks of the Go side. Failures are `ApiError`. */
export interface ApiClient
  extends KnowledgeClient,
    ScenarioClient,
    RunClient,
    SettingsClient,
    InvestigationClient,
    ContractClient,
    WindowClient {}
