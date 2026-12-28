import { useState } from "react";
import type { ApiClient } from "../../api/client";
import { type ApiError, toApiError } from "../../api/errors";
import { ErrorState, Loading } from "../../components/States";
import { messages } from "../../messages";
import { useResource } from "../../state/useResource";
import { ConnectSection } from "./ConnectSection";
import { EnvironmentsSection } from "./EnvironmentsSection";
import { FolderSection } from "./FolderSection";
import { AgentsSection, GeneralSection, HistorySection } from "./GeneralSections";

interface Props {
  client: ApiClient;
  projectId: string;
  revision: number;
  /** Something here changed; other screens read again. */
  onChanged: () => void;
}

export function SettingsScreen({ client, projectId, revision, onChanged }: Props) {
  const settings = useResource(projectId, () => client.getSettings(projectId), revision);
  const [error, setError] = useState<ApiError>();
  const view = settings.data;

  const run = (work: Promise<unknown>) => {
    setError(undefined);
    work.then(
      () => {
        settings.reload();
        onChanged();
      },
      (failure) => setError(toApiError(failure)),
    );
  };

  if (!view) {
    if (settings.error) return <ErrorState error={settings.error} retry={settings.reload} />;
    return <Loading />;
  }
  return (
    <div
      // biome-ignore lint/a11y/noNoninteractiveTabindex: the scrolling area must take the keyboard.
      tabIndex={0}
      className="relative h-full overflow-auto"
    >
      <h1 className="sr-only">{messages.sections.settings}</h1>
      {(error ?? settings.error) && (
        <div className="sticky top-0">
          <ErrorState error={(error ?? settings.error) as ApiError} inline />
        </div>
      )}
      <div className="flex max-w-3xl flex-col gap-6 p-4">
        <FolderSection
          client={client}
          projectId={projectId}
          folder={view.scenario_folder}
          run={run}
        />
        <EnvironmentsSection
          client={client}
          projectId={projectId}
          environments={view.environments ?? []}
          run={run}
        />
        <GeneralSection
          key={JSON.stringify([view.exclude, view.editor, view.theme, view.exports_dir])}
          client={client}
          projectId={projectId}
          settings={view}
          run={run}
        />
        <HistorySection
          key={`${view.history_max_runs}-${view.history_max_days}`}
          client={client}
          projectId={projectId}
          settings={view}
          run={run}
        />
        <AgentsSection client={client} projectId={projectId} settings={view} run={run} />
        <ConnectSection client={client} projectId={projectId} />
      </div>
    </div>
  );
}
