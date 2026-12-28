/* Settings of the fake. */
import type { SettingsClient } from "./client";
import { ApiError } from "./errors";
import type { FakeState } from "./fake-state";

const reference = /^(env|keyring):\S+$/;

export function createFakeSettings(state: FakeState): SettingsClient {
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
    setSecret: async (name) => {
      state.secrets.add(name);
    },
    listAgents: async () => {
      throw new ApiError("not_implemented", "ListAgents is not implemented yet");
    },
  };
}
