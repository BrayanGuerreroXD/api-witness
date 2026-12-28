/*
 * The types of the interface, derived from the generated bindings (DK-1). Go
 * enums arrive over the wire as their strings, so each is widened to those.
 * Only Assertion is written by hand: it encodes itself in Go, so the generator
 * cannot describe it.
 */
import type * as app from "../../bindings/github.com/brayanguerrero/apiwitness/internal/app/models";
import type * as knowledge from "../../bindings/github.com/brayanguerrero/apiwitness/internal/knowledge/models";
import type * as runner from "../../bindings/github.com/brayanguerrero/apiwitness/internal/runner/models";
import type * as scenario from "../../bindings/github.com/brayanguerrero/apiwitness/internal/scenario/models";

/**
 * A generated type as it arrives: enums are plain string unions. A condition
 * stays open, because it also names exceptions, such as `exception:Duplicate`.
 */
export type Wire<T> = unknown extends T
  ? T
  : T extends string
    ? T extends knowledge.Condition
      ? string
      : Exclude<`${T}`, "">
    : T extends readonly (infer U)[]
      ? Wire<U>[]
      : T extends object
        ? { [K in keyof T]: Wire<T[K]> }
        : T;

export type Label = Wire<knowledge.Label>;
export type Origin = Wire<knowledge.Origin>;
export type FactKind = Wire<knowledge.FactKind>;
export type GapReason = Wire<knowledge.GapReason>;
export type Value = Wire<knowledge.Value>;
export type SourceRef = Wire<knowledge.SourceRef>;
export type Framework = Wire<knowledge.Framework>;
export type EvidenceView = Wire<app.EvidenceView>;
/** Evidence without the identifier a view adds, as run results carry it. */
export type Evidence = Omit<EvidenceView, "id">;
export type FactView = Wire<app.FactView>;
export type GapView = Wire<app.GapView>;
export type OperationSummary = Wire<app.OperationSummary>;
export type OperationView = Wire<app.OperationView>;
export type SourceView = Wire<app.SourceView>;
export type ProjectSummary = Wire<app.ProjectSummary>;
export type ProjectView = Wire<app.ProjectView>;
export type ChangeSet = Wire<app.ChangeSet>;
export type Progress = Wire<app.Progress>;

export interface Assertion {
  status?: number | null;
  body?: string;
  exists?: boolean | null;
  type?: string;
  in?: unknown[] | null;
  equals?: unknown;
  header?: string;
  max_ms?: number | null;
  evidence?: string;
}

export type ScenarioCall = Wire<scenario.Request>;
export type Step = Omit<Wire<scenario.Step>, "assert"> & { assert?: Assertion[] | null };
export type Scenario = Omit<Wire<scenario.Scenario>, "steps"> & { steps: Step[] };
export type Issue = Wire<app.Issue>;
export type AssertionLabel = Wire<app.AssertionLabel>;
export type ValidationReport = Wire<app.ValidationReport>;
export type ScenarioSummary = Wire<app.ScenarioSummary>;
export type ScenarioView = Omit<Wire<app.ScenarioView>, "scenario"> & { scenario: Scenario };
export type ScenarioFolder = Wire<app.ScenarioFolder>;
/** A scenario given as a structure or as file text; exactly one. */
export type ScenarioContent = { scenario: Scenario } | { yaml: string };

export type StepState = Wire<runner.StepState>;
export type RunState = Wire<runner.RunState>;
export type RecordedRequest = Wire<runner.RecordedRequest>;
export type RecordedResponse = Wire<runner.RecordedResponse>;
export type AssertionResult = Omit<Wire<runner.AssertionResult>, "assertion"> & {
  assertion: Assertion;
};
export type StepResult = Omit<Wire<runner.StepResult>, "assertions"> & {
  assertions?: AssertionResult[] | null;
};
export type Run = Omit<Wire<runner.Run>, "steps"> & { steps?: StepResult[] | null };
export type RunView = Omit<Wire<app.RunView>, "run"> & { run?: Run | null };
export type RunSummary = Wire<app.RunSummary>;
export type RunPlan = Wire<app.RunPlan>;
export type ApprovalView = Wire<app.ApprovalView>;
export type ExportResult = Wire<app.ExportResult>;

export type SettingsView = Wire<app.SettingsView>;
export type EnvironmentView = Wire<app.EnvironmentView>;
export type AuthView = Wire<app.AuthView>;
export type AgentStatus = Wire<app.AgentStatus>;
/** The settings to change; absent fields stay. */
export type SettingsPatch = Partial<Omit<Wire<app.UpdateSettingsRequest>, "project_id">>;

export type ConsentView = Wire<app.ConsentView>;
export type InvestigationView = Wire<app.InvestigationView>;
export type CheckFailure = Wire<app.CheckFailure>;

/** An accepted trace, as submitted (schemas/trace.v1.json). */
export interface TraceDocument {
  gap_id: string;
  conclusion: {
    kind: string;
    operation?: string;
    condition?: string;
    status?: number;
    schema?: string;
    from?: string;
    to?: string;
  };
  steps: {
    from: string;
    to: string;
    relation: string;
    cite: { path: string; lines: number[]; quote: string };
  }[];
  assumptions?: string[] | null;
}
export type TraceView = Omit<Wire<app.TraceView>, "trace"> & { trace: TraceDocument };
