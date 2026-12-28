/* The contract of the fake: made-up differences from the fixture. */
import type { ContractClient, ContractReport } from "./contract";
import { ApiError } from "./errors";
import type { FactView } from "./types";

const source = (id: string, required: boolean): FactView => ({
  id,
  kind: "schema_field",
  subject: "CreateUserRequest.email",
  value: { name: "email", type: "string", required },
  origin: "declared",
  label: "Declared",
  stale: false,
  accepted: false,
  evidence: [
    {
      id: `${id}#1`,
      type: "source",
      source: {
        path: "src/main/java/com/example/users/web/dto/CreateUserRequest.java",
        start_line: 16,
        end_line: 16,
        symbol: "CreateUserRequest.email",
        hash: "sha256:fake",
      },
    },
  ],
});

const declared = (id: string, fact: Partial<FactView>, pointer: string): FactView => ({
  id,
  kind: "schema_field",
  value: {},
  origin: "declared",
  label: "Declared",
  stale: false,
  accepted: false,
  ...fact,
  evidence: [
    {
      id: `${id}#1`,
      type: "contract",
      contract: { path: "openapi.yaml", pointer, hash: "sha256:fake" },
    },
  ],
});

export const fakeReport: ContractReport = {
  path: "openapi.yaml",
  version: "3.0.3",
  operations: 6,
  imported: true,
  matched: 41,
  compared: { both: 5, only_in_code: 0, only_in_contract: 1 },
  notes: [{ file: "openapi.yaml", message: "The reference is remote and is not fetched." }],
  only_in_code: [{ fact: source("schema_field:CreateUserRequest.address", false) }],
  only_in_contract: [
    {
      fact: declared(
        "operation:GET /api/roles@contract",
        { kind: "operation", value: { method: "GET", path: "/api/roles" } },
        "/paths/~1roles/get",
      ),
    },
  ],
  different: [
    {
      code: source("schema_field:CreateUserRequest.email", true),
      contract: declared(
        "schema_field:CreateUserRequest.email@contract",
        {
          subject: "CreateUserRequest.email",
          value: { name: "email", type: "string", required: false },
        },
        "/components/schemas/NewUser/properties/email",
      ),
      fields: ["required"],
    },
  ],
};

export function createFakeContracts(): ContractClient {
  const imported = new Map<string, string>();
  return {
    chooseContract: async () => "openapi.yaml",
    importContract: async (project, path) => {
      if (!/\.(ya?ml|json)$/.test(path)) {
        throw new ApiError("invalid_input", "not an OpenAPI 3.0 or 3.1 document");
      }
      imported.set(project, path);
    },
    compareContract: async (project, prefixes) => {
      const path = imported.get(project);
      if (!path) throw new ApiError("not_found", "no contract was imported");
      // A contract named "unprefixed" shares nothing until a base path is given.
      if (path.startsWith("unprefixed") && !prefixes?.base_path) {
        const none = { both: 0, only_in_code: 5, only_in_contract: 6 };
        return { ...fakeReport, path, compared: none, base_path_hint: { add: "/api", shared: 5 } };
      }
      return { ...fakeReport, path, ...prefixes };
    },
    removeContract: async (project) => {
      imported.delete(project);
    },
  };
}

/** A report of the size a large project gives: thousands of statements. */
export function largeReport(): ContractReport {
  const [difference] = fakeReport.different ?? [];
  const [entry] = fakeReport.only_in_code ?? [];
  if (!difference || !entry) return fakeReport;
  const many = <T>(n: number, make: (i: number) => T) =>
    Array.from({ length: n }, (_, i) => make(i));
  const renamed = (side: string) =>
    many(side === "code" ? 1265 : 1345, (i) => ({
      fact: { ...entry.fact, id: `${side}-${i}`, subject: `Schema${i}.field` },
    }));
  return {
    ...fakeReport,
    compared: { both: 201, only_in_code: 85, only_in_contract: 6 },
    matched: 3622,
    different: many(124, (i) => ({
      ...difference,
      code: { ...difference.code, id: `different-${i}`, subject: `Schema${i}.field` },
    })),
    only_in_code: renamed("code"),
    only_in_contract: renamed("contract"),
  };
}
