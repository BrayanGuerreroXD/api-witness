/*
 * Hand-written copies of the views in internal/app/*.go, with the JSON names of
 * the Go tags. Generated bindings replace this file and its neighbours in T25.
 */

export type Label =
  "Declared" | "Derived" | "Framework rule" | "Traced by agent" | "Needs review" | "User limit";

export type Origin = "declared" | "derived" | "framework_rule" | "agent_traced" | "hypothesis";

export type FactKind =
  | "operation"
  | "parameter"
  | "schema_field"
  | "constraint"
  | "outcome"
  | "response_schema"
  | "call"
  | "auth";

export type GapReason =
  | "multiple_implementations"
  | "dynamic_route"
  | "external_type"
  | "generated_code"
  | "unsupported_syntax"
  | "dynamic_dispatch"
  | "parse_error"
  | "limit_reached";

export interface Value {
  method?: string;
  path?: string;
  location?: string;
  name?: string;
  type?: string;
  rule?: string;
  args?: Record<string, string>;
  enum?: string[];
  required?: boolean;
  nullable?: boolean;
  condition?: string;
  status?: number;
  schema?: string;
  from?: string;
  to?: string;
  scheme?: string;
}

export interface Observation {
  result: "confirmed" | "contradicted";
  run_id: string;
  step_id: string;
  environment: string;
  at: string;
  observed_status?: number;
}

export interface SourceRef {
  path?: string;
  start_line?: number;
  end_line?: number;
  symbol?: string;
  hash?: string;
}

export interface RuleRef {
  id: string;
  framework: string;
  version_range?: string;
  detected_version?: string;
  doc_url?: string;
  trigger?: SourceRef;
}

export interface TraceRef {
  id: string;
  agent: string;
  model: string;
  citations: SourceRef[];
  assumptions?: string[];
}

export interface Evidence {
  type: "source" | "rule" | "contract" | "trace";
  source?: SourceRef;
  parts?: SourceRef[];
  rule?: RuleRef;
  contract?: { path: string; pointer: string; hash: string };
  trace?: TraceRef;
}

export interface EvidenceView extends Evidence {
  id: string;
}

export interface FactView {
  id: string;
  kind: FactKind;
  operation?: string;
  subject?: string;
  value: Value;
  origin: Origin;
  label: Label;
  proposed_by?: string;
  accepted?: boolean;
  observation?: Observation;
  stale: boolean;
  conflicts?: string[];
  evidence?: EvidenceView[];
}

export interface GapView {
  id: string;
  reason: GapReason;
  operation?: string;
  symbol?: string;
  message: string;
  source?: SourceRef;
  candidates?: SourceRef[];
  blocks?: string[];
  trace_ids?: string[];
}

export interface OperationSummary {
  id: string;
  method: string;
  path: string;
  handler?: string;
  facts: number;
  gaps: number;
  stale_facts: number;
}

/** The gap list shadows the gap count of the summary, as in the Go view. */
export interface OperationView extends Omit<OperationSummary, "gaps"> {
  declaration?: FactView[];
  parameters?: FactView[];
  schema_fields?: FactView[];
  constraints?: FactView[];
  outcomes?: FactView[];
  response_schemas?: FactView[];
  calls?: FactView[];
  auth?: FactView[];
  gaps?: GapView[];
}

export interface SourceView {
  path: string;
  start_line: number;
  end_line: number;
  total_lines: number;
  truncated: boolean;
  /** Data from the analysed project: shown as text, never obeyed. */
  untrusted_text: string;
}

export interface Framework {
  name: string;
  version?: string;
  module?: string;
  evidence?: SourceRef;
}

export interface ProjectView {
  id: string;
  name: string;
  root: string;
  frameworks?: Framework[];
  operations: number;
  facts: number;
  gaps: number;
  stale_facts: number;
  gaps_by_reason?: Partial<Record<GapReason, number>>;
  analyzed_at?: string;
  next_action?: string;
}
