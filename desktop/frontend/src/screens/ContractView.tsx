import { type FormEvent, useId, useState } from "react";
import type { ApiClient } from "../api/client";
import type { BasePathHint, Prefixes } from "../api/contract";
import { type ApiError, toApiError } from "../api/errors";
import { Field, TextInput } from "../components/Field";
import { ErrorState, Loading } from "../components/States";
import { contractMessages as m } from "../messages-contract";
import { useResource } from "../state/useResource";
import { Report } from "./ContractReportView";

interface Props {
  client: ApiClient;
  projectId: string;
  revision: number;
  onOpenSource: (path: string, line: number) => void;
  onBack: () => void;
}

/** The comparison of a contract with the code: three groups, both locations. */
export function ContractView({ client, projectId, revision, onOpenSource, onBack }: Props) {
  const [path, setPath] = useState("");
  const [base, setBase] = useState("");
  const [prefixes, setPrefixes] = useState<Prefixes>({});
  const baseHint = useId();
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<ApiError>();
  const hint = useId();
  const report = useResource(
    `${projectId}\n${prefixes.base_path ?? ""}\n${prefixes.strip_base_path ?? ""}`,
    async () => {
      try {
        return await client.compareContract(projectId, prefixes);
      } catch (error) {
        const failed = toApiError(error);
        // Nothing was imported yet: that is where this screen starts.
        if (failed.code === "not_found" && failed.message.startsWith("no contract")) return null;
        throw failed;
      }
    },
    revision,
  );

  const run = async (work: () => Promise<unknown>) => {
    setBusy(true);
    setFailure(undefined);
    try {
      await work();
    } catch (error) {
      setFailure(toApiError(error));
    }
    setBusy(false);
    report.reload();
  };
  const compare = (event: FormEvent) => {
    event.preventDefault();
    const chosen = path.trim();
    run(async () => {
      if (chosen) await client.importContract(projectId, chosen);
      setPrefixes({ base_path: base.trim() || undefined });
    });
  };
  const choose = () =>
    run(async () => {
      const chosen = await client.chooseContract();
      if (!chosen) return;
      setPath(chosen);
      await client.importContract(projectId, chosen);
    });

  const data = report.error ? undefined : report.data;
  const apply = (hint: BasePathHint) => {
    setBase(hint.add ?? "");
    setPrefixes(hint.add ? { base_path: hint.add } : { strip_base_path: hint.strip });
  };
  return (
    <div
      // biome-ignore lint/a11y/noNoninteractiveTabindex: the scrolling area must take the keyboard.
      tabIndex={0}
      className="relative flex h-full min-h-0 flex-col gap-3 overflow-auto p-3"
    >
      <div className="flex flex-wrap items-center gap-2">
        <h1 className="font-semibold text-lg">{m.title}</h1>
        <button type="button" className="btn ml-auto" onClick={onBack}>
          {m.back}
        </button>
      </div>
      <p className="text-muted">{m.intro}</p>
      <form className="flex flex-wrap items-end gap-2" onSubmit={compare}>
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <Field label={m.path}>
            <TextInput
              aria-describedby={hint}
              value={path}
              onChange={(event) => setPath(event.target.value)}
            />
          </Field>
          <span id={hint} className="text-muted text-xs">
            {m.pathHint}
          </span>
        </div>
        <div className="flex min-w-0 flex-col gap-1">
          <Field label={m.basePath}>
            <TextInput
              aria-describedby={baseHint}
              value={base}
              onChange={(event) => setBase(event.target.value)}
            />
          </Field>
          <span id={baseHint} className="text-muted text-xs">
            {m.basePathHint}
          </span>
        </div>
        <button type="button" className="btn" disabled={busy} onClick={choose}>
          {m.choose}
        </button>
        <button
          type="submit"
          className="btn btn-primary"
          disabled={busy || (!path.trim() && !report.data)}
        >
          {m.compare}
        </button>
        {(data || report.error) && (
          <button
            type="button"
            className="btn"
            disabled={busy}
            onClick={() => run(() => client.removeContract(projectId))}
          >
            {m.remove}
          </button>
        )}
      </form>
      {failure && <ErrorState error={failure} inline />}
      {report.error && <ErrorState error={report.error} retry={report.reload} inline />}
      {(busy || report.loading) && <Loading text={m.comparing} />}
      {data && <Report report={data} onOpenSource={onOpenSource} onApply={apply} />}
    </div>
  );
}
