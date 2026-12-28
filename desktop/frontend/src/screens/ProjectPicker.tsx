import { FolderOpen } from "lucide-react";
import { useEffect, useState } from "react";
import type { ApiClient } from "../api/client";
import { type ApiError, toApiError } from "../api/errors";
import type { ProjectSummary } from "../api/types";
import { Breakable } from "../components/Breakable";
import { ErrorState, Loading } from "../components/States";
import { messages } from "../messages";
import { byRecency, keepOnly } from "../state/recent";
import { useResource } from "../state/useResource";
import { useVisibleInterval } from "../state/useVisibleInterval";

const m = messages.picker;

interface Props {
  client: ApiClient;
  /** True while an analysis runs. */
  busy: boolean;
  onOpen: (project: ProjectSummary) => void;
  onAnalyze: (path: string) => void;
}

/** Recent projects, and a folder to open for the first time. */
export function ProjectPicker({ client, busy, onOpen, onAnalyze }: Props) {
  const [tick, setTick] = useState(0);
  const projects = useResource("projects", () => client.listProjects(), tick);
  const [failed, setFailed] = useState<ApiError>();
  // Projects added by the command line or an agent appear by themselves.
  useVisibleInterval(async () => setTick((n) => n + 1));

  const open = () => {
    setFailed(undefined);
    client.chooseFolder().then(
      (path) => path && onAnalyze(path),
      (error) => setFailed(toApiError(error)),
    );
  };
  useEffect(() => {
    if (projects.data) keepOnly(projects.data);
  }, [projects.data]);
  const list = byRecency(projects.data ?? []);

  return (
    <div
      // biome-ignore lint/a11y/noNoninteractiveTabindex: the scrolling area must take the keyboard.
      tabIndex={0}
      className="flex h-full flex-col items-center gap-3 overflow-auto p-6"
    >
      <FolderOpen aria-hidden="true" size={28} className="text-muted" />
      <h1 className="font-semibold text-lg">{m.title}</h1>
      <p className="max-w-md text-center text-muted">{m.text}</p>
      <button type="button" className="btn" disabled={busy} onClick={open}>
        {m.open}
      </button>
      {failed && <ErrorState error={failed} inline />}
      <section aria-label={m.recent} className="w-full max-w-xl">
        <h2 className="heading pb-1">{m.recent}</h2>
        {projects.error && <ErrorState error={projects.error} retry={projects.reload} inline />}
        {projects.loading && <Loading />}
        {projects.data?.length === 0 && <p className="text-muted">{m.none}</p>}
        <ul className="flex flex-col gap-1">
          {list.map((project) => (
            <li key={project.id}>
              <button
                type="button"
                onClick={() => onOpen(project)}
                className="flex w-full flex-col items-start rounded border border-line bg-raised px-3 py-2 text-left hover:bg-hover"
              >
                <span className="font-semibold">{project.name}</span>
                <span className="break-all font-mono text-muted text-sm">
                  <Breakable text={project.root} />
                </span>
              </button>
            </li>
          ))}
        </ul>
      </section>
    </div>
  );
}
