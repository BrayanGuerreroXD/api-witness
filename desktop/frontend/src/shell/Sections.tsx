import { History, ListChecks, Settings } from "lucide-react";
import { EmptyState } from "../components/EmptyState";
import type { Workspace } from "../fixtures";
import { messages } from "../messages";
import { RunsScreen } from "../screens/RunsScreen";
import { ScenariosScreen } from "../screens/ScenariosScreen";
import type { Section } from "./Navigation";

const icons = { scenarios: ListChecks, runs: History, settings: Settings };

interface Props {
  section: keyof typeof icons;
  /** Prototype data; the app window has none. */
  workspace?: Workspace;
  act: (action: string) => void;
  go: (section: Section) => void;
}

/** The screens the core does not serve yet. */
export function LaterSections({ section, workspace, act, go }: Props) {
  if (workspace && section === "scenarios") {
    return <ScenariosScreen workspace={workspace} act={act} openApi={() => go("api")} />;
  }
  if (workspace && section === "runs") {
    return <RunsScreen workspace={workspace} act={act} openScenarios={() => go("scenarios")} />;
  }
  if (workspace) {
    const action = { label: messages.empty.settingsAction, run: () => go("scenarios") };
    return (
      <EmptyState
        icon={Settings}
        title={messages.empty.settingsTitle}
        text={messages.empty.settingsText}
        action={action}
      />
    );
  }
  const m = messages.later;
  return (
    <EmptyState
      icon={icons[section]}
      title={m.title}
      text={m[section]}
      action={{ label: m.action, run: () => go("overview") }}
    />
  );
}
