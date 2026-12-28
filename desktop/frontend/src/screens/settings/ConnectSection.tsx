import { useState } from "react";
import type { ApiClient } from "../../api/client";
import { type ApiError, toApiError } from "../../api/errors";
import type { AgentConfigView } from "../../api/types";
import { Dialog } from "../../components/Dialog";
import { ErrorState, Loading } from "../../components/States";
import { messages } from "../../messages";
import { useResource } from "../../state/useResource";

const m = messages.connect;

const agents = [
  { id: "claude", name: "Claude Code" },
  { id: "opencode", name: "OpenCode" },
  { id: "codex", name: "Codex" },
] as const;

interface Props {
  client: ApiClient;
  projectId: string;
}

/** Connects a coding agent to the MCP server of this project. */
export function ConnectSection({ client, projectId }: Props) {
  return (
    <section aria-label={m.title} className="flex flex-col gap-2">
      <h2 className="heading">{m.title}</h2>
      <p className="text-muted text-sm">{m.hint}</p>
      {agents.map((a) => (
        <AgentConnection
          key={`${projectId} ${a.id}`}
          client={client}
          projectId={projectId}
          agent={a.id}
          name={a.name}
        />
      ))}
    </section>
  );
}

/** What the project file of one agent holds, and the offer to write it. */
function AgentConnection({
  client,
  projectId,
  agent,
  name,
}: Props & { agent: string; name: string }) {
  const config = useResource(`${projectId} ${agent}`, () => client.agentConfig(projectId, agent));
  const [asking, setAsking] = useState(false);
  const [written, setWritten] = useState(false);
  const [copied, setCopied] = useState(false);
  const [failed, setFailed] = useState<ApiError>();
  const view = config.data;

  const write = async () => {
    setAsking(false);
    setFailed(undefined);
    try {
      await client.agentConfig(projectId, agent, true);
      setWritten(true);
      config.reload();
    } catch (failure) {
      setFailed(toApiError(failure));
    }
  };
  const copy = (content: string) =>
    navigator.clipboard.writeText(content).then(
      () => setCopied(true),
      (failure) => setFailed(toApiError(failure)),
    );

  return (
    <section aria-label={name} className="flex flex-col items-start gap-1">
      <h3 className="font-semibold">{name}</h3>
      {config.loading && <Loading />}
      {config.error && <ErrorState error={config.error} retry={config.reload} inline />}
      {view && (
        <>
          <p className="wrap-anywhere text-sm">{view.path ? m.file(view.path) : m.copyOnly}</p>
          <Stored view={view} />
          <details>
            <summary>{m.show(name)}</summary>
            <Content text={view.content} />
          </details>
          {view.path ? (
            <button type="button" className="btn" onClick={() => setAsking(true)}>
              {view.stored ? m.writeAgain(name) : m.write(name)}
            </button>
          ) : (
            <button type="button" className="btn" onClick={() => copy(view.content)}>
              {m.copy(name)}
            </button>
          )}
          {written && <p role="status">{m.written}</p>}
          {copied && <p role="status">{m.copied}</p>}
        </>
      )}
      {failed && <ErrorState error={failed} inline />}
      {asking && view?.path && (
        <Dialog title={m.confirmTitle(name)} onClose={() => setAsking(false)}>
          <p className="wrap-anywhere">{m.confirm(view.path)}</p>
          <Content text={view.content} />
          <button type="button" className="btn btn-primary" onClick={write}>
            {m.writeFile}
          </button>
        </Dialog>
      )}
    </section>
  );
}

/** Says which program the file starts now, loudly when it is gone. */
function Stored({ view }: { view: AgentConfigView }) {
  if (!view.stored) return null;
  if (view.stored_missing) {
    return (
      <p role="alert" className="wrap-anywhere text-warning">
        {m.missing(view.stored)}
      </p>
    );
  }
  return <p className="wrap-anywhere text-muted text-sm">{m.stored(view.stored)}</p>;
}

function Content({ text }: { text: string }) {
  return (
    <pre className="max-w-full overflow-auto rounded border border-line bg-raised p-2 text-sm">
      {text}
    </pre>
  );
}
