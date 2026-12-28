import type { SystemInfo } from "../../bindings/github.com/brayanguerrero/apiwitness/desktop/services/models";
import type {
  ChangeSet,
  OperationSummary,
  OperationView,
  Progress,
  ProjectSummary,
  ProjectView,
  SourceRef,
  SourceView,
} from "./types";

export type { SystemInfo };

/** Lines shown around a cited range. */
export const sourceContext = 3;

export interface AnalyzeOptions {
  onProgress: (progress: Progress) => void;
  /** Aborting it cancels the analysis. */
  signal: AbortSignal;
}

/** Everything the interface asks of the Go side. Failures are `ApiError`. */
export interface ApiClient {
  info(): Promise<SystemInfo>;
  /** Opens the native folder picker; "" means no folder was chosen. */
  chooseFolder(): Promise<string>;
  listProjects(): Promise<ProjectSummary[]>;
  getProject(projectId: string): Promise<ProjectView>;
  analyze(path: string, options: AnalyzeOptions): Promise<ProjectView>;
  listOperations(projectId: string): Promise<OperationSummary[]>;
  getOperation(projectId: string, operation: string): Promise<OperationView>;
  /** The cited lines with some context around them. */
  getSource(projectId: string, ref: SourceRef): Promise<SourceView>;
  openInEditor(projectId: string, path: string, line: number): Promise<void>;
  /** What any process changed in the project after `sinceId`. */
  changes(projectId: string, sinceId: number): Promise<ChangeSet>;
}
