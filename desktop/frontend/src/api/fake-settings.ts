/* Settings of the fake. */
import type { SettingsClient } from "./client";
import { ApiError } from "./errors";
import type { FakeState } from "./fake-state";

const reference = /^(env|keyring):\S+$/;

const program = "C:\\Tools\\ApiWitness.exe";
const files: Record<string, string> = { claude: ".mcp.json", opencode: "opencode.json" };

export function createFakeSettings(state: FakeState): Omit<SettingsClient, "listAgents"> {
  const settings = () => structuredClone(state.settings);
  const environments = () => state.settings.environments ?? [];
  return {
    getSettings: async () => settings(),
    updateSettings: async (_project, patch) => {
      Object.assign(state.settings, patch);
      state.touch("settings");
      return settings();
    },
    saveEnvironment: async (_project, environment) => {
      const { token, password, value } = environment.auth;
      if ([token, password, value].some((v) => v && !reference.test(v))) {
        throw new ApiError("invalid_input", "a literal secret is refused", "give env:NAME");
      }
      state.settings.environments = [
        ...environments().filter((e) => e.name !== environment.name),
        structuredClone(environment),
      ];
      state.touch("settings");
      return environment;
    },
    removeEnvironment: async (_project, name) => {
      state.settings.environments = environments().filter((e) => e.name !== name);
      state.touch("settings");
    },
    agentConfig: async (_project, agent, write) => {
      if (write) {
        state.connected.set(agent, { program, missing: false });
      }
      const file = files[agent];
      const stored = state.connected.get(agent);
      return {
        content: JSON.stringify({ apiwitness: { command: program, args: ["mcp"] } }, null, 2),
        path: file && `C:\\demo\\users-mvc\\${file}`,
        written: Boolean(write),
        stored: stored?.program,
        stored_missing: stored?.missing,
      };
    },
    setSecret: async (name) => {
      state.secrets.add(name);
    },
  };
}
