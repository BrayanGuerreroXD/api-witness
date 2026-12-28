/** Every text the interface shows, in one catalogue so it can be translated. */
export const messages = {
  appName: "ApiWitness",
  noProject: "No project",
  analyze: "Analyze",
  approvals: "Approvals",
  navigation: "Sections",
  sections: {
    overview: "Overview",
    api: "API",
    scenarios: "Scenarios",
    runs: "Runs",
    settings: "Settings",
  },
  versionLoading: "Loading version",
  versionUnavailable: "Version unavailable",
  version: (version: string) => `Version ${version}`,
};
