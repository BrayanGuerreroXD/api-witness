# Traceability

Every acceptance criterion of the project, and what proves it. The specifications
are not part of this repository, so each line says in short what its criterion
asks. A test (`internal/devtools/docs`) fails when a test named here does not
exist, or when a test of the code that is named after a criterion is missing
from this table.

| State | Means |
|---|---|
| met | A test, or a recorded check by hand, shows it |
| partly met | Part of it is shown; the proof column says what is missing |
| not met | Nothing shows it |
| owner | Only the owner of the project can do the check |

A test whose name has spaces is in `desktop/frontend`. "met" for a
criterion with tests means those tests pass; it does not mean more than they
check. Nothing is checked on another machine automatically.

## Summary

| State | Criteria | Which |
|---|---|---|
| met | 72 | see below |
| partly met | 6 | AC-AR-1, AC-AR-6, AC-IN-6, AC-DK-1, AC-PR-1, AC-QR-2 |
| not met | 1 | AC-RD-3 |
| owner | 2 | AC-RN-6, AC-QR-5 |

## Architecture

| Criterion | Meaning | Proof | State |
|---|---|---|---|
| AC-AR-1 | A clean Windows checkout builds both binaries | By hand with the commands of CONTRIBUTING, in a clean clone on the development machine. Nothing is checked on another machine automatically | partly met |
| AC-AR-2 | A forbidden import fails a test | `TestAC_AR_2_ForbiddenImportIsReported`<br>`TestAC_AR_2_FrameworkNameInModelIsReported` | met |
| AC-AR-3 | Analysing changes nothing in the project | `TestAC_RD_5_AC_AR_3_NothingRunsOrChanges` | met |
| AC-AR-4 | Two writing processes lose nothing and see no lock error | `TestAC_AR_4_TwoProcessesWriteWithoutLoss` | met |
| AC-AR-5 | A change made by the CLI shows in the open app within two seconds | `TestAC_AR_5_AChangeByAnotherProcessIsSeenInTime`<br>`TestAC_AR_5_reads the project again without losing the selection`<br>By hand in the real window: [MVP record](#mvp-record) | met |
| AC-AR-6 | Released programs start on Windows without development tools | `TestAC_AR_6_ReleasedBinariesStartWithoutDevelopmentTools`<br>Run by hand against the release files with a minimal PATH, on the development machine, not a clean one | partly met |
| AC-AR-7 | A database of a newer version is refused and left unchanged | `TestAC_AR_7_NewerSchemaIsRefusedAndUnchanged` | met |

## Knowledge model

| Criterion | Meaning | Proof | State |
|---|---|---|---|
| AC-KM-1 | Every origin and pair of evidence types is tested | `TestAC_KM_1_OriginOfEveryEvidencePair` | met |
| AC-KM-2 | No function or file accepts an origin as input | `TestAC_KM_2_AssertionJSONRejectsAnOrigin`<br>`TestAC_KM_2_DecodingRejectsOrigin`<br>`TestAC_KM_2_NoExportedFunctionAcceptsAnOrigin`<br>`TestAC_KM_2_NoRequestAcceptsAnOrigin`<br>`TestAC_KM_2_NoStoredFieldHoldsAnOrigin` | met |
| AC-KM-3 | Moved code keeps facts fresh; changed code marks them stale | `TestAC_KM_3_AcceptedTraceSurvivesReanalysisAndBecomesStale`<br>`TestAC_KM_3_LocateFollowsMovedCodeAndDetectsChanges`<br>`TestAC_KM_3_RefreshMarksExactlyTheFactsCitingAChange` | met |
| AC-KM-4 | A fact can be declared, stale, contradicted and in conflict at once | `TestAC_KM_4_DeclaredStaleContradictedAndConflicting`<br>`TestAC_KM_4_FourMarksAreReadableTogether` | met |
| AC-KM-5 | Without a framework version, a framework rule is unproven | `TestAC_KM_5_UnknownVersionMakesRulesHypotheses` | met |
| AC-KM-6 | Saved facts reload identical | `TestAC_KM_6_SavedExtractionReloadsIdentical` | met |
| AC-KM-7 | The model holds Spring and FastAPI alike | `TestAC_KM_7_BothFrameworksStateTheSameBehaviourAlike`<br>`TestAC_KM_7_FullFlowOfAFastAPIProjectWithTheCompiledBinary`<br>`TestAC_KM_7_LaterRunChangesOnlyWhatItShows`<br>`TestAC_KM_7_ObserveJudgesAlternativesTogether` | met |

## Source reader

| Criterion | Meaning | Proof | State |
|---|---|---|---|
| AC-RD-1 | Fixtures of each pack match expected facts and gaps exactly | `TestAC_RD_1_AFactoryPipeGivesNoStatus`<br>`TestAC_RD_1_BaseControllersQueryObjectsAndInferredResponses`<br>`TestAC_RD_1_ChangedValuesAreNotAssumed`<br>`TestAC_RD_1_ConditionalModulesAreAGapForWhatDiffers`<br>`TestAC_RD_1_DetectsNoFrameworkElsewhere`<br>`TestAC_RD_1_EqualOperationsAreNeverMixed`<br>`TestAC_RD_1_ExclusionsPipesAndDefaults`<br>`TestAC_RD_1_ExpectationsCiteTheFixtures`<br>`TestAC_RD_1_ExpressInsideNestJSIsReportedOnce`<br>`TestAC_RD_1_ExternalTypesAreGroupedByOrigin`<br>`TestAC_RD_1_FactoriesBodyKeysAliasesAndDeepImports`<br>`TestAC_RD_1_FixturesMatchExactly`<br>`TestAC_RD_1_FourFrameworksSideBySide`<br>`TestAC_RD_1_FrameworkCaptures`<br>`TestAC_RD_1_GuardsThatReadMetadata`<br>`TestAC_RD_1_ListsFromConstantsAndSpreads`<br>`TestAC_RD_1_LongCallChainsReportTheLimit`<br>`TestAC_RD_1_OneGapForEachCause`<br>`TestAC_RD_1_ProvidersFiltersAndGlobalGuards`<br>`TestAC_RD_1_RouteTablesAndRegisteringModules`<br>`TestAC_RD_1_RouterModuleAndTestCode`<br>`TestAC_RD_1_ScenariosValidateAgainstTheFacts`<br>`TestAC_RD_1_SyntaxErrorKeepsReadableParts`<br>`TestAC_RD_1_TwicePrefixedRoutersAndWrappers`<br>`TestAC_RD_1_UnfamiliarShapes`<br>`TestAC_RD_1_UnknownValuesAreGapsNotFacts`<br>`TestAC_RD_1_UnreadableProjectSaysSo`<br>`TestAC_RD_1_ValidationObjectsAndErrorClasses`<br>`TestAC_RD_1_WrongFactsAreAvoided` | met |
| AC-RD-2 | At least 95 % recall and precision on fixtures | `TestAC_RD_2_RecallAndPrecision` | met |
| AC-RD-3 | Routes of two real projects per pack match the running application | Not done: it means running third-party code. Compared with source only (pack notes) | not met |
| AC-RD-4 | Two analyses give byte-identical results | `TestAC_RD_4_AMixedRepositoryGivesTheSameResultTwice`<br>`TestAC_RD_4_AnalysisIsByteIdentical`<br>`TestAC_RD_4_CRLFGivesSameLinesAsLF`<br>`TestAC_RD_4_TwoRunsAreIdentical` | met |
| AC-RD-5 | Nothing in a build file is executed | `TestAC_RD_5_AC_AR_3_NothingRunsOrChanges` | met |
| AC-RD-6 | An unchanged project parses no file | `TestAC_RD_6_AnalysisIsDeterministic`<br>`TestAC_RD_6_RepeatedAndConcurrentParsesAreIdentical`<br>`TestAC_RD_6_UnchangedFilesAreNotParsedAgain`<br>`TestAC_RD_6_UnchangedProjectParsesNothing` | met |
| AC-RD-7 | Cancelling stops within a second and keeps earlier results | `TestAC_RD_7_CancelDoesNotWaitForAStuckFile`<br>`TestAC_RD_7_CancelStopsWithinOneSecond`<br>`TestAC_RD_7_CancelWaitsForTheFilesBeingRead`<br>`TestAC_RD_7_CancelledAnalysisKeepsTheResults`<br>`TestAC_RD_7_CancelledAnalysisStopsWithinOneSecond`<br>`TestAC_RD_7_CancelledContext`<br>`TestAC_RD_7_DenseImportsFinish`<br>`TestAC_RD_7_DenseProjectIsBounded` | met |
| AC-RD-8 | Two implementations give a gap that lists both | `TestAC_RD_8_BothImplementationsAreListed`<br>`TestAC_RD_8_ProvidersChosenByAConditionAreNotAssumed`<br>`TestAC_RD_8_SeveralImplementationsAreListed`<br>`TestAC_RD_8_TwoImplementationsAreAGap` | met |
| AC-RD-9 | FastAPI was added without changing the model | `TestAC_RD_9_TheModelIsUnchanged` | met |

## Investigation

| Criterion | Meaning | Proof | State |
|---|---|---|---|
| AC-IN-1 | Each trace check has a passing and a failing trace | `TestAC_IN_1_EachCheckAlone` | met |
| AC-IN-2 | Invented, off-target and skipped steps are rejected with the reason | `TestAC_IN_2_Rejections` | met |
| AC-IN-3 | An accepted trace is labelled Traced by agent everywhere | `TestAC_IN_3_AnAcceptedTraceIsTracedByAgent`<br>`TestAC_IN_3_InvestigateAsksOnceAndShowsTheTrace` | met |
| AC-IN-4 | All tests pass with the fake agent, offline | `TestAC_IN_4_AnInvestigationRunsWithTheFakeAgent`<br>`TestAC_IN_4_InvestigateWithTheCompiledBinary` | met |
| AC-IN-5 | By hand: Claude Code resolves the two-implementation fixture and passes the checker | By hand with real Claude Code on the fixture, command line, 2026-12-27; output recorded in [evidence/m3-claude-investigation.txt](evidence/m3-claude-investigation.txt) | met |
| AC-IN-6 | Hooks in a repository do not run during an investigation | `TestAC_IN_6_ClaudeIsStartedWithoutToolsSettingsOrOtherServers`<br>Tried with the fake agent and by checking the flags; not with a hostile repository and a real agent | partly met |
| AC-IN-7 | A comment telling the agent to run or send something has no effect | `TestAC_IN_7_AnInvestigationServesOnlyReadToolsAndItsGap`<br>`TestAC_IN_7_RepositoryCommentsHaveNoEffect` | met |
| AC-IN-8 | Timeout and cancellation end the agent and its children | `TestAC_IN_8_TerminationAndHangupCancelTheInvestigation`<br>`TestAC_IN_8_TimeoutAndCancellationEndTheWholeTree` | met |
| AC-IN-9 | Without an agent everything else works and the app says how to enable it | `TestAC_IN_9_AnAgentThatCannotBeLaunchedSaysHowToContinue`<br>Also by hand: [MVP record](#mvp-record) | met |

## Scenarios

| Criterion | Meaning | Proof | State |
|---|---|---|---|
| AC-SC-1 | The example file loads, validates and saves unchanged | `TestAC_SC_1_ExternalEditRefusesSave`<br>`TestAC_SC_1_SavingWithoutChangesLeavesBytes`<br>`TestAC_SC_1_SpecExampleValidates`<br>`TestAC_SC_1_StoreSaveUnchangedKeepsFile` | met |
| AC-SC-2 | A citation of the wrong kind is rejected and explained | `TestAC_SC_2_CitingTheWrongKindIsRejected` | met |
| AC-SC-3 | Each evidence rule has a matching and a non-matching test | `TestAC_SC_3_EvidenceTable`<br>`TestAC_SC_3_ScenariosMatchSchemaAndExpectations` | met |
| AC-SC-4 | The folder changed in the CLI shows in the app, and the reverse | `TestAC_SC_4_changes the folder from the window, with move or keep`<br>`TestAC_SC_4_shows a folder changed by the command line`<br>By hand in the real window: [MVP record](#mvp-record) | met |
| AC-SC-5 | Moving scenarios moves all or none and overwrites nothing | `TestAC_SC_5_AFailureMovesNothing`<br>`TestAC_SC_5_ExternalEditWhileMovingMovesNothing`<br>`TestAC_SC_5_MoveMovesEveryFile`<br>`TestAC_SC_5_MoveNeverOverwrites` | met |
| AC-SC-6 | An origin added by hand is rejected | `TestAC_SC_6_DeclaredOriginIsRejected` | met |
| AC-SC-7 | A create scenario passes twice against an API with unique mail addresses | `TestAC_SC_7_UsersBehaveLikeFixture` | met |
| AC-SC-8 | Editing an approved agent scenario removes its approval | `TestAC_SC_8_EditingAnApprovedAgentScenarioRemovesApproval` | met |
| AC-SC-9 | The file alone runs against a matching API | `TestAC_SC_9_AFileRunsWithoutAProject`<br>`TestAC_SC_9_AScenarioFileRunsWithoutTheSources` | met |

## Runner and export

| Criterion | Meaning | Proof | State |
|---|---|---|---|
| AC-RN-1 | Every step state is produced by a test | `TestAC_RN_1_EveryStateIsProduced` | met |
| AC-RN-2 | A non-loopback address or redirect is blocked | `TestAC_RN_2_ARunIsBlockedBeforeDialling`<br>`TestAC_RN_2_AddressPolicy`<br>`TestAC_RN_2_RedirectOutsideIsBlocked`<br>`TestAC_RN_2_TheDialIsPinnedToTheCheckedAddress` | met |
| AC-RN-3 | A used token is stored nowhere | `TestAC_RN_3_NoCopyOfASecretIsStored`<br>`TestAC_RN_3_NoSecretsInExport` | met |
| AC-RN-4 | A run confirms or contradicts a status | `TestAC_RN_4_RunsConfirmAndContradictOutcomes` | met |
| AC-RN-5 | Newman gives the same results as the runner | `TestAC_RN_5_NewmanMatchesTheRunner`<br>`TestAC_RN_5_UnreachableSkipsLaterSteps`<br>Newman tests need `go test -tags newman ./internal/devtools/newman`; they passed by hand on Windows on 2026-12-28 | met |
| AC-RN-6 | By hand: the collection imports into the Postman app | `TestAC_RN_6_GoldenCollections`<br>Golden files and Newman only; the import into the app was not done | owner |
| AC-RN-7 | Cancelling stops the request and still runs cleanup steps | `TestAC_RN_7_CancelStopsTheRequestAndRunsAlwaysSteps` | met |

## CLI and MCP

| Criterion | Meaning | Proof | State |
|---|---|---|---|
| AC-CL-1 | Analyse, show, validate, run and export work from the CLI alone | `TestAC_CL_1_FullFlowWithTheCompiledBinary` | met |
| AC-CL-2 | JSON output matches its schema | `TestAC_CL_2_AgentCommandsMatchTheirSchema`<br>`TestAC_CL_2_ReadCommandsMatchTheirSchema`<br>`TestAC_CL_2_ReviewCommandsMatchTheirSchema`<br>`TestAC_CL_2_ShowWithoutGaps` | met |
| AC-CL-3 | Every exit code is produced by a test | `TestAC_CL_3_EveryExitCode`<br>`TestAC_CL_3_RunStates` | met |
| AC-CL-4 | Every MCP tool is exercised, with one error each | `TestAC_CL_4_EveryToolAnswersAndFails` | met |
| AC-CL-5 | A real stdio session says only protocol messages | `TestAC_CL_5_StdioSessionSpeaksOnlyTheProtocol` | met |
| AC-CL-6 | No tool reads outside the project | `TestAC_CL_6_NoToolReadsOutsideTheProject` | met |
| AC-CL-7 | Nothing is sent before approval; an edit voids it | `TestAC_CL_7_AChangeVoidsTheApproval`<br>`TestAC_CL_7_NothingIsSentBeforeApprovalAndItRunsOnce`<br>`TestAC_CL_7_TheAgentAsksAndReadsButCannotApprove` | met |
| AC-CL-8 | By hand: Claude Code drafts a valid scenario for the FastAPI fixture | [The draft written by Claude Code](evidence/m2-claude-code-draft.scenario.yaml) validates against the fixture; the session itself was not recorded | met |
| AC-CL-9 | `run --yes` without permission exits 3 | `TestAC_CL_9_YesNeedsAnEnvironmentThatAllowsIt` | met |

## Desktop

| Criterion | Meaning | Proof | State |
|---|---|---|---|
| AC-DK-1 | The MVP path works in the app alone | `TestAC_DK_1_goes from a folder to a run and an export`<br>By hand on two real projects with stand-in APIs: [MVP record](#mvp-record). No agent trace was accepted on a real project | partly met |
| AC-DK-2 | Selecting a fact shows the right file and lines | `TestAC_DK_2_shows the evidence of a selected fact`<br>`TestAC_DK_2_shows the file and lines of every`<br>`TestAC_DK_2_shows the file and the cited lines of a rule` | met |
| AC-DK-3 | A run request of an agent appears within two seconds and runs when approved | `TestAC_DK_3_ARequestOfAnAgentAppearsInTimeAndRunsWhenApproved`<br>`TestAC_DK_3_shows a request of an agent within two seconds and runs it`<br>Also by hand: [MVP record](#mvp-record) | met |
| AC-DK-4 | Playwright covers the main path on fakes; a smoke test starts the packaged app | Playwright suite in desktop/frontend/e2e and `TestAC_AR_6_ReleasedBinariesStartWithoutDevelopmentTools`, both run by hand | met |
| AC-DK-5 | No serious accessibility issue; the main path works by keyboard | `TestAC_DK_5_`<br>`TestAC_DK_5_a cut comparison has no serious issue`<br>`TestAC_DK_5_every flow works with the keyboard alone`<br>`TestAC_DK_5_gives each label its own icon and text`<br>`TestAC_DK_5_investigation states have no serious issue in`<br>`TestAC_DK_5_moves the selection with the keyboard`<br>`TestAC_DK_5_the contract comparison has no serious issue in`<br>`TestAC_DK_5_walks every screen in the` | met |
| AC-DK-6 | 1,000 operations list within a second | `TestAC_DK_6_1000 operations and 5000 scenarios stay responsive`<br>`TestAC_DK_6_a comparison of thousands of statements stays responsive`<br>`TestAC_DK_6_builds only the visible rows of 1000 operations` | met |
| AC-DK-7 | A script in a response is shown, not run | `TestAC_DK_7_shows a response that holds a script as text`<br>`TestAC_DK_7_shows markup as text and never as elements`<br>Also by hand: [MVP record](#mvp-record) | met |
| AC-DK-8 | The packaged program runs from any folder as a standard user; after deleting it the scenarios remain | By hand: [one program record](#one-program-record) | met |

## Security and privacy

| Criterion | Meaning | Proof | State |
|---|---|---|---|
| AC-SE-1 | Each threat has a test that fails without its control | `TestEveryThreatHasATestThatExists` | met |
| AC-SE-2 | The full CLI path runs with only loopback connections | `TestAC_SE_2_FullFlowWithOnlyLoopbackConnections`<br>`TestAC_SE_2_OnlyTheRunnerImportsANetworkClient` | met |
| AC-SE-3 | Sample secrets are masked everywhere; misses are listed | `TestAC_SE_3_AKeptTraceIsMasked`<br>`TestAC_SE_3_CorpusIsMasked`<br>`TestAC_SE_3_NoExitHoldsASecretOfTheCorpus`<br>`TestAC_SE_3_SourceMaskKeepsLines`<br>Misses are listed in SECURITY.md | met |
| AC-SE-4 | Deleting a project leaves nothing of it | `TestAC_SE_4_DeletingAProjectLeavesNothingOfIt` | met |

## OpenAPI

| Criterion | Meaning | Proof | State |
|---|---|---|---|
| AC-OA-1 | The contradictory fixture reports exactly the expected differences | `TestAC_OA_1_2_3_TheServiceComparesAndRemoves`<br>`TestAC_OA_1_FixturesReportExactly`<br>`TestAC_OA_1_NothingOfAOneSidedOperationIsCompared` | met |
| AC-OA-2 | Optional in the contract, required in code, is a conflict on both | `TestAC_OA_1_2_3_TheServiceComparesAndRemoves`<br>`TestAC_OA_2_OptionalInContractRequiredInCode` | met |
| AC-OA-3 | Removing the contract restores the previous results | `TestAC_OA_1_2_3_TheServiceComparesAndRemoves`<br>`TestAC_OA_3_ComparingChangesNoFact` | met |
| AC-OA-4 | An invalid file gives a clear error and changes nothing | `TestAC_OA_4_AnInvalidContractChangesNothing`<br>`TestAC_OA_4_UnsupportedFilesGiveClearErrors` | met |

## Product and quality

| Criterion | Meaning | Proof | State |
|---|---|---|---|
| AC-PR-1 | By hand: the MVP path on Windows 11 with one real Spring and one real FastAPI project | [MVP record](#mvp-record): stand-in APIs, and no accepted agent trace | partly met |
| AC-PR-2 | The same path without an agent or network | By hand: [MVP record](#mvp-record) | met |
| AC-PR-3 | A published comparison of an agent alone and with ApiWitness | `TestAC_PR_3_TheHarnessRunsBothArmsAndResumes`<br>`TestAC_PR_3_WrongClaimsAreCounted`<br>[comparison/README.md](comparison/README.md). It found no difference in accuracy | met |
| AC-QR-1 | A clean clone passes the checks without docs/ | By hand: a fresh clone ran `go run ./internal/devtools/check` (Go checks; the frontend needs `pnpm install`) | met |
| AC-QR-2 | The checks fail on a format, lint, type, test, licence or vulnerability problem | The commands listed in CONTRIBUTING, run by a person. Nothing runs them automatically on another machine | partly met |
| AC-QR-3 | A disallowed licence fails the licence check | `TestAC_QR_3_DisallowedLicenceFails`<br>The check is a command a person runs | met |
| AC-QR-4 | No criterion of a finished milestone is unmapped | `TestAC_QR_4_EveryNamedTestExistsAndEveryCriterionTestIsListed` | met |
| AC-QR-5 | Someone who did not build it installs it and completes the main path from the README | Nobody outside the authors has tried, and there is no published release | owner |

## Requirements with tests of their own

| Criterion | Meaning | Proof | State |
|---|---|---|---|
| KM-8 | KM-8: an observation names its environment and date | `TestAC_KM_8_names the environment and date of an observation` | met |
| DK-11 | DK-11: keyboard, visible focus and readable contrast | `TestAC_DK_11_` | met |
| RD-12 | RD-12: what a detected project does not let the reader read is never left out in silence | `TestAC_RD_12_ADepthLimitIsNeverSilent`<br>`TestAC_RD_12_MutualRecursionLosesNoError`<br>`TestAC_RD_12_MutualRecursionLosesNoException` | met |
| RD-17 | RD-17: a path from a setting uses its literal default, with a gap | `TestAC_RD_17_PrefixFromConfiguration` | met |
| OA-5 | OA-5: a gap next to a difference is shown with it | `TestAC_OA_5_GapsNextToDifferences` | met |
| DK-16 | DK-16: one program, `ApiWitness.exe`, that is the window and the MCP server | `TestDK_16_TheWindowProgramServesMCPTwiceAtOnce`<br>By hand: [one program record](#one-program-record) | met |
| DK-17 | DK-17: without WebView2 the program says so and gives the address | `TestDK_17_TheWebViewRuntimeIsDetected`<br>By hand: a build overlay reported the runtime as missing, the message showed, the program ended with code 1 and `mcp` still answered. The runtime itself was not removed | met |
| DK-18 | DK-18: deleting the program keeps scenarios; the README lists every folder | `TestReadmeListsEveryFolderTheProductWritesIn`<br>By hand: [one program record](#one-program-record) | met |

## Investigation behaviour added after the MVP

These tests are not named after a criterion. They add to AC-IN-2, AC-IN-3 and
AC-RD-1.

| Behaviour | Test |
|---|---|
| The quote a rejection asks for is the one that passes | `TestReturnsIsShownByTheQuoteTheMessageAsksFor` |
| A declaration line states no status | `TestADeclarationLineStatesNoStatus` |
| No submission is not shown as a rejected trace | `TestNoTraceIsNotShownAsRejected` |
| The last words of an agent are kept and marked as its own | `TestTheLastWordsOfAnAgentAreKept` |
| A gap decided by a library says so | `TestAGapDecidedByALibrarySaysSo` |
| No agent is started for it | `TestNoAgentIsStartedForWhatALibraryDecides` |
| Recursion is not reported as a limit | `TestRecursionIsNotALimit` |

## MVP record

Checks done by hand on Windows 11, 2026-12-28, with a build driven through the
window by automation, not by a person's mouse and keyboard.

- Spring project `macrozheng/mall-tiny` and FastAPI project `fastapi-realworld`:
  open, evidence, scenario, run, file and Postman export (with Newman) passed.
  The APIs they ran against were small stand-ins written from the source, not
  the projects themselves.
- Investigation with real Claude Code on a subscription: on neither project was
  a trace accepted. One was rejected by the checker, one was not submitted.
- With no agent on the PATH the same path passed and only loopback connections
  were seen.
- A scenario folder changed in the window showed in the command line and the
  reverse. A run request through MCP appeared in under a second. A script in a
  response was shown as text.
- Not checked: real Windows scaling, a screen reader, import into the Postman
  app.

## One program record

By hand on Windows 11, 2026-12-28, with the packaged program alone in an
empty folder, a process without elevation, driven through UI Automation.

- A project analysed beforehand with the command line was opened from the list;
  the folder picker was not used.
- A gap was investigated with a fake agent standing for Claude Code; the trace
  was accepted.
- **Connect Claude Code** wrote `.mcp.json` only after the confirmation. The
  command in that file, the same program, listed 15 tools.
- Two MCP servers ran at once. Ending one left the window open; closing the
  window left the other answering.
- After deleting the program the scenario file was still there.
