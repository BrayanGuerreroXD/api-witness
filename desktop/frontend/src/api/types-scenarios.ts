/*
 * Scenario, run and approval views, hand-written from internal/app, scenario
 * and runner. Generated bindings replace them in T25.
 */
import type { Evidence, Label } from "./types";

export interface Assertion {
  status?: number;
  body?: string;
  exists?: boolean;
  type?: string;
  in?: unknown[];
  equals?: unknown;
  header?: string;
  max_ms?: number;
  evidence?: string;
}

export interface ScenarioCall {
  path?: Record<string, unknown>;
  query?: Record<string, unknown>;
  headers?: Record<string, string>;
  body?: unknown;
}

export interface Step {
  id: string;
  operation: string;
  condition?: string;
  always?: boolean;
  request?: ScenarioCall;
  extract?: Record<string, string>;
  assert?: Assertion[];
}

export interface Scenario {
  schema: string;
  id: string;
  name: string;
  purpose?: string;
  created_by?: string;
  vars?: Record<string, unknown>;
  steps: Step[];
}

export interface Issue {
  severity: "error" | "warning";
  code: string;
  step_id?: string;
  path?: string;
  line?: number;
  message: string;
  suggestion?: string;
}

export interface AssertionLabel {
  step_id: string;
  index: number;
  label: Label;
  evidence?: string;
}

export interface ValidationReport {
  valid: boolean;
  issues?: Issue[];
  labels?: AssertionLabel[];
  comments_lost?: boolean;
}

export interface ScenarioSummary {
  id: string;
  name: string;
  file: string;
  created_by?: string;
  draft: boolean;
  approved: boolean;
  problem?: string;
}

export interface ScenarioView extends ScenarioSummary {
  scenario: Scenario;
  yaml: string;
  hash: string;
  report: ValidationReport;
}

export type StepState =
  | "passed"
  | "assertion_failed"
  | "unreachable"
  | "timeout"
  | "blocked"
  | "invalid_response"
  | "skipped"
  | "cancelled"
  | "runner_error";

export type RunState = "running" | "passed" | "failed" | "cancelled";

export interface RecordedRequest {
  method: string;
  url: string;
  headers?: Record<string, string[]>;
  body?: string;
  truncated?: boolean;
}

export interface RecordedResponse {
  status: number;
  headers?: Record<string, string[]>;
  body?: string;
  truncated?: boolean;
}

export interface AssertionResult {
  assertion: Assertion;
  passed: boolean;
  expected?: string;
  received?: string;
  label: Label;
  evidence?: Evidence[];
  message?: string;
}

export interface StepResult {
  step_id: string;
  operation: string;
  condition?: string;
  always?: boolean;
  state: StepState;
  message?: string;
  started_at?: string;
  duration_ms?: number;
  request?: RecordedRequest;
  response?: RecordedResponse;
  assertions?: AssertionResult[];
  extracted?: Record<string, unknown>;
}

export interface Run {
  id: string;
  scenario_id: string;
  scenario_hash: string;
  environment: string;
  base_url: string;
  state: RunState;
  started_at: string;
  finished_at?: string;
  steps?: StepResult[];
}

export interface RunView {
  status: "pending" | "running" | "finished" | "rejected" | "expired";
  approval_id?: string;
  run?: Run;
}

export interface RunPlan {
  scenario_id: string;
  scenario_name: string;
  scenario_hash: string;
  environment: string;
  base_url: string;
  allow_unattended: boolean;
  requests: RecordedRequest[];
  unproven?: AssertionLabel[];
}

export interface ApprovalView {
  id: string;
  state: RunView["status"];
  code: string;
  requested_by: string;
  created_at: string;
  expires_at: string;
  plan: RunPlan;
}
