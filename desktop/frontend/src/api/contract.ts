/* What the interface asks about OpenAPI contracts. */
import type * as app from "../../bindings/github.com/brayanguerrero/apiwitness/internal/app/models";
import type { Wire } from "./types";

export type ContractReport = Wire<app.ContractReport>;
export type ContractEntry = Wire<app.ContractEntry>;
export type ContractDifference = Wire<app.ContractDifference>;

export interface ContractClient {
  /** "" when the person closed the picker. */
  chooseContract(): Promise<string>;
  importContract(projectId: string, path: string): Promise<void>;
  /** The imported contract against the code; `not_found` when there is none. */
  compareContract(projectId: string): Promise<ContractReport>;
  removeContract(projectId: string): Promise<void>;
}
