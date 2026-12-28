# Threats and the tests that hold their controls

One row for each threat of the security spec. Every test listed fails when its
control is removed. `TestEveryThreatHasATestThatExists` checks this file.

| Threat | Control | Tests |
|---|---|---|
| The analysed repository runs code during analysis | Files are only parsed | `internal/security/parsing_test.go: TestTheCodeThatReadsAProjectCanRunNothing` |
| Paths or links escape the project | Confinement after resolving links | `internal/project/confine_test.go: TestFolderReplacedByAJunctionIsRefused`, `internal/project/confine_test.go: TestResolveRejects`, `internal/mcpserver/path_test.go: TestAC_CL_6_NoToolReadsOutsideTheProject` |
| Repository text gives instructions to the agent | Read tools only, marked as untrusted; no shell | `internal/mcpserver/investigation_test.go: TestAC_IN_7_AnInvestigationServesOnlyReadToolsAndItsGap`, `internal/mcpserver/tools_test.go: TestSourceTextStaysInUntrustedTextAndCutsAreStated`, `internal/investigate/agents/agents_test.go: TestAC_IN_6_ClaudeIsStartedWithoutToolsSettingsOrOtherServers`, `internal/investigate/agents/agents_test.go: TestAnAgentThatOffersMoreIsStopped` |
| Repository configuration runs hooks in the agent | Agent starts in an empty folder | `internal/app/core/investigate_test.go: TestAC_IN_4_AnInvestigationRunsWithTheFakeAgent` |
| An agent presents an invention as fact | Typed evidence, trace checker, computed labels | `internal/investigate/check_test.go: TestAC_IN_2_Rejections`, `internal/investigate/fooling_test.go: TestStatusMustBeGivenAsAStatus`, `internal/scenario/validate_test.go: TestAC_SC_2_CitingTheWrongKindIsRejected` |
| An agent sends requests without consent | Pending requests and approvals | `internal/app/core/approvals_test.go: TestAC_CL_7_NothingIsSentBeforeApprovalAndItRunsOnce`, `internal/app/core/approvals_test.go: TestAC_CL_7_AChangeVoidsTheApproval`, `internal/mcpserver/runs_test.go: TestAC_CL_7_TheAgentAsksAndReadsButCannotApprove`, `internal/mcpserver/stdio_test.go: TestCL_15_TheBinaryRefusesAPipedApproval` |
| Requests reach a system other than the intended one | Address checked at connection time; redirects off | `internal/runner/policy_test.go: TestAC_RN_2_AddressPolicy`, `internal/runner/policy_test.go: TestAC_RN_2_TheDialIsPinnedToTheCheckedAddress`, `internal/runner/policy_test.go: TestAC_RN_2_RedirectOutsideIsBlocked`, `internal/runner/policy_test.go: TestRedirectsStayOnTheHostOfTheEnvironment` |
| Secrets end up in history, logs, or exports | References instead of values; masking before storage | `internal/security/corpus_test.go: TestAC_SE_3_NoExitHoldsASecretOfTheCorpus`, `internal/runner/leak_test.go: TestAC_RN_3_NoCopyOfASecretIsStored`, `internal/app/core/mask_test.go: TestAC_SE_3_AKeptTraceIsMasked` |
| Source or responses run script in the window | Shown as text; strict content policy | `desktop/frontend/src/security.test.tsx: DK-14: source and responses are text, never markup` |

## Other controls

| Control | Tests |
|---|---|
| Deleting a project leaves nothing of it | `internal/security/delete_test.go: TestAC_SE_4_DeletingAProjectLeavesNothingOfIt` |
| Deleted history leaves no copy | `internal/security/history_test.go: TestDeletedHistoryIsGoneFromTheFiles`, `internal/store/backups_test.go: TestAMigrationLeavesOneBackup` |
| Uninstalling with data removes every file | `internal/security/uninstall_test.go: TestTheUninstallerKnowsEveryNameInTheCode`, `internal/security/uninstall_test.go: TestTheUninstallerDeletesWhatTheProductWrote` |
| Hostile files cost bounded memory and time | `internal/security/hostile_test.go: TestHostileRepositoryIsAnalysedInBoundedTime`, `internal/security/hostile_test.go: TestHostileDocumentsAreRefused`, `internal/yamlguard/guard_test.go: TestCheck`, `internal/security/bomb_test.go: TestAliasBombsDoNotExpand`, `internal/contract/load_test.go: TestAC_OA_4_UnsupportedFilesGiveClearErrors` |
| Hidden and reordering characters are shown | `internal/cli/output_test.go: TestEscapeSequencesAreNeutralised`, `desktop/frontend/src/security.test.tsx: Trojan Source` |
| A contract reaches no file outside its folder, no remote address and no secret file | `internal/contract/load_test.go: TestRemoteAndOutsideReferencesAreReportedNotFollowed`, `internal/app/core/contracts_test.go: TestAC_OA_4_AnInvalidContractChangesNothing`, `internal/mcpserver/contract_test.go: TestCompareContractReadsOnlyTheProject` |
| Only the runner uses the network | `cmd/apiwitness/network_test.go: TestAC_SE_2_OnlyTheRunnerImportsANetworkClient` |

## Known limits of masking (AC-SE-3)

Masking reads lines and names, not programs. It misses:

- a secret under a name that says nothing, such as `String k = "..."`, unless it
  has a known token format;
- a name and its value written on different lines;
- a value that was hashed, compressed, split, reversed or encoded twice;
- a secret typed as a literal into a scenario file: it is exported as written.
