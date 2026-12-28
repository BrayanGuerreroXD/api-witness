import type { SystemInfo } from "../../bindings/github.com/brayanguerrero/apiwitness/desktop/services/models";

export type { SystemInfo };

/** Everything the interface asks of the Go side. */
export interface ApiClient {
  info(): Promise<SystemInfo>;
}
