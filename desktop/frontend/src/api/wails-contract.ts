/* The bindings of OpenAPI contracts. */
import type { ContractClient, ContractReport } from "./contract";
import { call, services } from "./wails-call";

export function createContractClient(): ContractClient {
  return {
    chooseContract: () => call(async () => (await services()).Contracts.ChooseContract()),
    importContract: async (id, path) => {
      await call(async () => (await services()).Contracts.ImportContract({ project_id: id, path }));
    },
    compareContract: (id, prefixes) =>
      call(async () =>
        (await services()).Contracts.CompareContract({ project_id: id, ...prefixes }),
      ) as Promise<unknown> as Promise<ContractReport>,
    removeContract: (id) =>
      call(async () => (await services()).Contracts.RemoveContract({ project_id: id })),
  };
}
