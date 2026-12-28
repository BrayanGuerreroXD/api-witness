/*
 * The types of the interface, derived from the generated bindings (DK-1). Go
 * enums arrive over the wire as their strings, so each is widened to those.
 */
import type * as app from "../../bindings/github.com/brayanguerrero/apiwitness/internal/app/models";
import type * as knowledge from "../../bindings/github.com/brayanguerrero/apiwitness/internal/knowledge/models";

/**
 * A generated type as it arrives: enums are plain string unions. A condition
 * stays open, because it also names exceptions, such as `exception:Duplicate`.
 */
export type Wire<T> = T extends string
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
