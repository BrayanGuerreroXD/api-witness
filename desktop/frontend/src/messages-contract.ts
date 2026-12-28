/* The texts of the OpenAPI comparison. */
export const contractMessages = {
  open: "Compare with OpenAPI",
  title: "OpenAPI comparison",
  back: "Back to the operations",
  intro: "Compare a contract with what the code says. The contract never overrides the code.",
  path: "OpenAPI file",
  pathHint: "A path inside the project, or choose a file.",
  choose: "Choose file",
  compare: "Compare",
  comparing: "Comparing",
  remove: "Remove contract",
  file: (path: string, version: string, operations: number) =>
    `${path} · OpenAPI ${version} · ${operations} ${operations === 1 ? "operation" : "operations"}`,
  operations: (both: number, code: number, contract: number) =>
    `Operations: ${both} in both, ${code} only in code, ${contract} only in the contract.`,
  facts: (different: number, matching: number) =>
    `Facts of the shared operations: ${different} different, ${matching} matching.`,
  basePath: "Base path",
  basePathHint: "Optional. Put before the paths of the contract, such as /api/v1. It is not saved.",
  offer: (both: number, shared: number) =>
    `${both} operations match; ${shared} would with another base path. Nothing was changed.`,
  addPrefix: (prefix: string) => `Compare adding ${prefix}`,
  stripPrefix: (prefix: string) => `Compare removing ${prefix}`,
  notRead: "Not read",
  different: "Different",
  onlyCode: "Only in code",
  onlyContract: "Only in the contract",
  section: (title: string, n: number) => `${title} (${n})`,
  nothing: "Nothing.",
  more: (hidden: number) => `Show more (${hidden} hidden)`,
  codeSide: "Code",
  contractSide: "Contract",
  differs: (fields: string) => `Differs in ${fields}`,
  mayHide: "Gaps that may hide some of this",
};
