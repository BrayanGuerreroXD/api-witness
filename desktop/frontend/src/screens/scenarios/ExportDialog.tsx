import { useState } from "react";
import type { ApiClient } from "../../api/client";
import { type ApiError, toApiError } from "../../api/errors";
import type { ExportResult } from "../../api/types";
import { Dialog } from "../../components/Dialog";
import { Check, Field, Select } from "../../components/Field";
import { ErrorState } from "../../components/States";
import { messages } from "../../messages";
import { useResource } from "../../state/useResource";

const m = messages.run;

interface Props {
  client: ApiClient;
  projectId: string;
  scenarioId: string;
  onClose: () => void;
}

/** Writes a Postman collection and says what it could not represent. */
export function ExportDialog({ client, projectId, scenarioId, onClose }: Props) {
  const settings = useResource(projectId, () => client.getSettings(projectId));
  const [environment, setEnvironment] = useState("");
  const [overwrite, setOverwrite] = useState(false);
  const [result, setResult] = useState<ExportResult>();
  const [error, setError] = useState<ApiError>();

  const write = () => {
    setError(undefined);
    setResult(undefined);
    client
      .exportPostman(projectId, scenarioId, environment, overwrite)
      .then(setResult, (failure) => setError(toApiError(failure)));
  };

  return (
    <Dialog title={m.exportTitle} onClose={onClose}>
      <Field label={m.environment}>
        <Select value={environment} onChange={(e) => setEnvironment(e.target.value)}>
          <option value="">{m.noEnvironment}</option>
          {settings.data?.environments?.map((e) => (
            <option key={e.name} value={e.name}>
              {e.name}
            </option>
          ))}
        </Select>
      </Field>
      <Check
        label={m.overwrite}
        checked={overwrite}
        onChange={(e) => setOverwrite(e.target.checked)}
      />
      <button type="button" className="btn btn-primary self-start" onClick={write}>
        {m.write}
      </button>
      {error && <ErrorState error={error} inline />}
      {result && (
        <>
          <section aria-label={m.written}>
            <h3 className="heading">{m.written}</h3>
            <ul className="break-all font-mono text-sm">
              {result.files?.map((file) => (
                <li key={file}>{file}</li>
              ))}
            </ul>
          </section>
          {result.unsupported?.length ? (
            <section aria-label={m.notExported}>
              <h3 className="heading">{m.notExported}</h3>
              <ul className="text-sm">
                {result.unsupported.map((note) => (
                  <li key={`${note.step_id}-${note.feature}-${note.message}`}>
                    {note.step_id ? `${note.step_id}: ` : ""}
                    {note.message}
                  </li>
                ))}
              </ul>
            </section>
          ) : null}
        </>
      )}
    </Dialog>
  );
}
